package service

import (
	"altune/api/overseer/internal/domain"
	"altune/api/shared/clock"
	"context"
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"
)

const backendPerfHistoryCapacity = 120

const (
	backendPerfBucketID = "backendperf"
	seriesThroughput    = "throughput_rps"
	seriesErrorRate     = "error_rate"
	seriesP50MS         = "p50_ms"
	seriesP95MS         = "p95_ms"
	seriesP99MS         = "p99_ms"
	perRouteSeriesStem  = "p95_ms:"
	maxPerRouteSeries   = 20
)

const (
	warnP99Ms     = 100.0
	criticalP99Ms = 500.0
)

const (
	warnErrorRate     = 0.01
	criticalErrorRate = 0.05
)

const minErrorSamples = 10

var errBackendPerfUnconfigured = errors.New("backendperf: go-api not configured")

type metricsReader interface {
	AdminMetricsLive(ctx context.Context) (domain.LiveMetrics, error)
}

type BackendPerfBucket struct {
	now clock.Func
	domain.Inert
	reader  metricsReader
	history domain.Store
	series  domain.Series
	slos    searchSLOs

	mu      sync.RWMutex
	last    domain.LatencyMetrics
	have    bool
	stale   bool
	reason  string
	updated time.Time

	prev     domain.LatencyMetrics
	prevAt   time.Time
	havePrev bool
}

type BackendPerfDeps struct {
	Reader metricsReader
	Now    clock.Func
}

func NewBackendPerfBucket(deps BackendPerfDeps) *BackendPerfBucket {
	reader := deps.Reader
	if reader == nil {
		reader = backendPerfNullReader{}
	}
	return &BackendPerfBucket{
		reader:  reader,
		history: domain.NewRingStore(backendPerfHistoryCapacity),
		series:  domain.DiscardSeries{},
		slos:    newSearchSLOs(),
		now:     deps.Now,
	}
}

func (b *BackendPerfBucket) Meta() domain.Meta {
	return domain.Meta{ID: backendPerfBucketID, Title: "Back-end performance"}
}

func (b *BackendPerfBucket) UseSeries(s domain.Series) {
	b.series = s
}

func (b *BackendPerfBucket) KeySeries() string {
	return seriesP95MS
}

func (b *BackendPerfBucket) Collect(ctx context.Context) ([]domain.Signal, error) {
	live, err := b.reader.AdminMetricsLive(ctx)
	if err != nil {
		b.markStale(err)
		return nil, fmt.Errorf("backendperf: live metrics unreachable: %w", err)
	}
	w := b.advanceWindow(live.Latency, b.now())
	stats := routeStats(w.latency)
	b.recordSeries(ctx, w, stats)
	if w.measured {
		b.slos.record(w.at, w.latency.Routes[searchRoute])
	}
	b.recordFresh(w.latency)
	return []domain.Signal{throughputSignal(w)}, nil
}

func (b *BackendPerfBucket) recordSeries(ctx context.Context, w window, stats []RouteStat) {
	agg := aggregateRoutes(w.latency.Routes)
	at := w.at
	b.series.Record(ctx, backendPerfBucketID, seriesThroughput, domain.Point{At: at, Value: w.perSecond})
	b.series.Record(ctx, backendPerfBucketID, seriesErrorRate, domain.Point{At: at, Value: errorRate(agg.Status)})
	b.series.Record(ctx, backendPerfBucketID, seriesP50MS, domain.Point{At: at, Value: estimatePercentile(agg.Buckets, quantileP50).Ms})
	b.series.Record(ctx, backendPerfBucketID, seriesP95MS, domain.Point{At: at, Value: estimatePercentile(agg.Buckets, quantileP95).Ms})
	b.series.Record(ctx, backendPerfBucketID, seriesP99MS, domain.Point{At: at, Value: estimatePercentile(agg.Buckets, quantileP99).Ms})
	for _, s := range topRoutesByTraffic(stats, maxPerRouteSeries) {
		b.series.Record(ctx, backendPerfBucketID, perRouteSeriesStem+s.Route, domain.Point{At: at, Value: s.P95.Ms})
	}
}

func topRoutesByTraffic(stats []RouteStat, limit int) []RouteStat {
	top := append([]RouteStat(nil), stats...)
	sort.SliceStable(top, func(i, j int) bool {
		if top[i].Count != top[j].Count {
			return top[i].Count > top[j].Count
		}
		return top[i].Route < top[j].Route
	})
	if len(top) > limit {
		top = top[:limit]
	}
	return top
}

func aggregateRoutes(routes map[string]domain.RouteLatency) domain.RouteLatency {
	var agg domain.RouteLatency
	index := make(map[string]int, len(agg.Buckets))
	for _, rl := range routes {
		agg.Count += rl.Count
		agg.SumMs += rl.SumMs
		agg.Status.Count2xx += rl.Status.Count2xx
		agg.Status.Count4xx += rl.Status.Count4xx
		agg.Status.Count5xx += rl.Status.Count5xx
		for _, bkt := range rl.Buckets {
			if i, ok := index[bkt.LeMs]; ok {
				agg.Buckets[i].Count += bkt.Count
				continue
			}
			index[bkt.LeMs] = len(agg.Buckets)
			agg.Buckets = append(agg.Buckets, bkt)
		}
	}
	return agg
}

type window struct {
	latency   domain.LatencyMetrics
	requests  uint64
	perSecond float64
	at        time.Time
	measured  bool
}

func (b *BackendPerfBucket) advanceWindow(cur domain.LatencyMetrics, at time.Time) window {
	delta := cur
	if b.havePrev {
		delta = windowedLatency(b.prev, cur)
	}
	requests := totalRequests(delta)
	var perSecond float64
	if secs := at.Sub(b.prevAt).Seconds(); b.havePrev && secs > 0 {
		perSecond = float64(requests) / secs
	}
	measured := b.havePrev
	b.prev, b.prevAt, b.havePrev = cur, at, true
	return window{latency: delta, requests: requests, perSecond: perSecond, at: at.UTC(), measured: measured}
}

func windowedLatency(prev, cur domain.LatencyMetrics) domain.LatencyMetrics {
	routes := make(map[string]domain.RouteLatency, len(cur.Routes))
	for route, c := range cur.Routes {
		p, ok := prev.Routes[route]
		if !ok || c.Count < p.Count {
			routes[route] = c
			continue
		}
		routes[route] = deltaRoute(p, c)
	}
	return domain.LatencyMetrics{Routes: routes}
}

func deltaRoute(prev, cur domain.RouteLatency) domain.RouteLatency {
	prevBucket := make(map[string]uint64, len(prev.Buckets))
	for _, b := range prev.Buckets {
		prevBucket[b.LeMs] = b.Count
	}
	buckets := make([]domain.LatencyBucket, len(cur.Buckets))
	for i, b := range cur.Buckets {
		buckets[i] = domain.LatencyBucket{LeMs: b.LeMs, Count: monotonicDelta(prevBucket[b.LeMs], b.Count)}
	}
	return domain.RouteLatency{
		Count:   monotonicDelta(prev.Count, cur.Count),
		SumMs:   monotonicDelta(prev.SumMs, cur.SumMs),
		Buckets: buckets,
		Status:  deltaStatus(prev.Status, cur.Status),
	}
}

func deltaStatus(prev, cur domain.StatusClasses) domain.StatusClasses {
	return domain.StatusClasses{
		Count2xx: monotonicDelta(prev.Count2xx, cur.Count2xx),
		Count4xx: monotonicDelta(prev.Count4xx, cur.Count4xx),
		Count5xx: monotonicDelta(prev.Count5xx, cur.Count5xx),
	}
}

func monotonicDelta(prev, cur uint64) uint64 {
	if cur < prev {
		return cur
	}
	return cur - prev
}

func totalRequests(m domain.LatencyMetrics) uint64 {
	var total uint64
	for _, rl := range m.Routes {
		total += rl.Count
	}
	return total
}

func (b *BackendPerfBucket) Store(ctx context.Context, signals []domain.Signal) {
	for _, s := range signals {
		b.history.Add(s)
	}
}

type BackendPerfData struct {
	Routes     []RouteStat
	Throughput []domain.Signal
	SLOs       []domain.SLOStatus
}

func (b *BackendPerfBucket) Snapshot() domain.Snapshot {
	b.mu.RLock()
	last := b.last
	have := b.have
	stale := b.stale
	reason := b.reason
	updated := b.updated
	b.mu.RUnlock()

	var stats []RouteStat
	if have {
		stats = routeStats(last)
	}
	severity, headline := backendperfHealth(stats)
	return domain.Snapshot{
		ID:        b.Meta().ID,
		Title:     b.Meta().Title,
		State:     domain.StaleState(stale, have),
		Reason:    reason,
		Severity:  severity,
		Headline:  headline,
		UpdatedAt: updated,
		Data:      BackendPerfData{Routes: stats, Throughput: b.history.Snapshot(), SLOs: b.slos.statuses(b.now())},
	}
}

func backendperfHealth(stats []RouteStat) (domain.Severity, string) {
	if len(stats) == 0 {
		return domain.SeverityOK, "no route latency yet"
	}
	latSev, latLine := latencyHealth(stats[0])
	worst, gradable := worstGradableErrorRate(stats)
	if !gradable {
		return latSev, latLine
	}
	errSev, errLine := errorRateHealth(worst)
	if errSev.Worse(latSev) {
		return errSev, errLine
	}
	return latSev, latLine
}

func latencyHealth(worst RouteStat) (domain.Severity, string) {
	headline := fmt.Sprintf("slowest p99 %s — %s", formatMs(worst.P99), worst.Route)
	switch {
	case worst.P99.Ms >= criticalP99Ms:
		return domain.SeverityCritical, headline
	case worst.P99.Ms >= warnP99Ms:
		return domain.SeverityWarn, headline
	default:
		return domain.SeverityOK, headline
	}
}

func errorRateHealth(worst RouteStat) (domain.Severity, string) {
	headline := fmt.Sprintf("error rate %s — %s", formatRate(worst.ErrorRate), worst.Route)
	switch {
	case worst.ErrorRate >= criticalErrorRate:
		return domain.SeverityCritical, headline
	case worst.ErrorRate >= warnErrorRate:
		return domain.SeverityWarn, headline
	default:
		return domain.SeverityOK, headline
	}
}

func worstGradableErrorRate(stats []RouteStat) (RouteStat, bool) {
	var worst RouteStat
	found := false
	for _, s := range stats {
		if s.ErrorSamples < minErrorSamples {
			continue
		}
		if !found || s.ErrorRate > worst.ErrorRate {
			worst, found = s, true
		}
	}
	return worst, found
}

func (b *BackendPerfBucket) recordFresh(m domain.LatencyMetrics) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.last = m
	b.have = true
	b.stale = false
	b.reason = ""
	b.updated = b.now.UTC()
}

func (b *BackendPerfBucket) markStale(err error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.stale = true
	b.reason = domain.Classify(err)
}

func throughputSignal(w window) domain.Signal {
	return domain.Signal{
		At:   w.at,
		Kind: "throughput",
		Text: fmt.Sprintf("%.1f req/s (%d in window across %d route(s))", w.perSecond, w.requests, len(w.latency.Routes)),
	}
}

type backendPerfNullReader struct{}

func (backendPerfNullReader) AdminMetricsLive(context.Context) (domain.LiveMetrics, error) {
	return domain.LiveMetrics{}, &domain.SourceDownError{Op: "GET /observe/metrics/live", Err: errBackendPerfUnconfigured}
}

func (BackendPerfData) IsBucketData() {}
