package shell

import (
	"altune/api/overseer/internal/core"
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
	AdminMetricsLive(ctx context.Context) (core.LiveMetrics, error)
}

type BackendPerfBucket struct {
	now clock.Func
	core.Inert
	reader  metricsReader
	history core.Store
	series  core.Series

	mu      sync.RWMutex
	last    core.LatencyMetrics
	have    bool
	stale   bool
	reason  string
	updated time.Time

	prev     core.LatencyMetrics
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
		history: core.NewRingStore(backendPerfHistoryCapacity),
		series:  core.DiscardSeries{},
		now:     deps.Now,
	}
}

func (b *BackendPerfBucket) Meta() core.Meta {
	return core.Meta{ID: backendPerfBucketID, Title: "Back-end performance"}
}

func (b *BackendPerfBucket) UseSeries(s core.Series) {
	b.series = s
}

func (b *BackendPerfBucket) KeySeries() string {
	return seriesP95MS
}

func (b *BackendPerfBucket) Collect(ctx context.Context) ([]core.Signal, error) {
	live, err := b.reader.AdminMetricsLive(ctx)
	if err != nil {
		b.markStale(err)
		return nil, fmt.Errorf("backendperf: live metrics unreachable: %w", err)
	}
	w := b.advanceWindow(live.Latency, b.now())
	stats := routeStats(w.latency)
	b.recordSeries(ctx, w, stats)
	b.recordFresh(w.latency)
	return []core.Signal{throughputSignal(w)}, nil
}

func (b *BackendPerfBucket) recordSeries(ctx context.Context, w window, stats []RouteStat) {
	agg := aggregateRoutes(w.latency.Routes)
	at := w.at
	b.series.Record(ctx, backendPerfBucketID, seriesThroughput, core.Point{At: at, Value: w.perSecond})
	b.series.Record(ctx, backendPerfBucketID, seriesErrorRate, core.Point{At: at, Value: errorRate(agg.Status)})
	b.series.Record(ctx, backendPerfBucketID, seriesP50MS, core.Point{At: at, Value: estimatePercentile(agg.Buckets, quantileP50).Ms})
	b.series.Record(ctx, backendPerfBucketID, seriesP95MS, core.Point{At: at, Value: estimatePercentile(agg.Buckets, quantileP95).Ms})
	b.series.Record(ctx, backendPerfBucketID, seriesP99MS, core.Point{At: at, Value: estimatePercentile(agg.Buckets, quantileP99).Ms})
	for _, s := range topRoutesByTraffic(stats, maxPerRouteSeries) {
		b.series.Record(ctx, backendPerfBucketID, perRouteSeriesStem+s.Route, core.Point{At: at, Value: s.P95.Ms})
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

func aggregateRoutes(routes map[string]core.RouteLatency) core.RouteLatency {
	var agg core.RouteLatency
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
	latency   core.LatencyMetrics
	requests  uint64
	perSecond float64
	at        time.Time
}

func (b *BackendPerfBucket) advanceWindow(cur core.LatencyMetrics, at time.Time) window {
	delta := cur
	if b.havePrev {
		delta = windowedLatency(b.prev, cur)
	}
	requests := totalRequests(delta)
	var perSecond float64
	if secs := at.Sub(b.prevAt).Seconds(); b.havePrev && secs > 0 {
		perSecond = float64(requests) / secs
	}
	b.prev, b.prevAt, b.havePrev = cur, at, true
	return window{latency: delta, requests: requests, perSecond: perSecond, at: at.UTC()}
}

func windowedLatency(prev, cur core.LatencyMetrics) core.LatencyMetrics {
	routes := make(map[string]core.RouteLatency, len(cur.Routes))
	for route, c := range cur.Routes {
		p, ok := prev.Routes[route]
		if !ok || c.Count < p.Count {
			routes[route] = c
			continue
		}
		routes[route] = deltaRoute(p, c)
	}
	return core.LatencyMetrics{Routes: routes}
}

func deltaRoute(prev, cur core.RouteLatency) core.RouteLatency {
	prevBucket := make(map[string]uint64, len(prev.Buckets))
	for _, b := range prev.Buckets {
		prevBucket[b.LeMs] = b.Count
	}
	buckets := make([]core.LatencyBucket, len(cur.Buckets))
	for i, b := range cur.Buckets {
		buckets[i] = core.LatencyBucket{LeMs: b.LeMs, Count: monotonicDelta(prevBucket[b.LeMs], b.Count)}
	}
	return core.RouteLatency{
		Count:   monotonicDelta(prev.Count, cur.Count),
		SumMs:   monotonicDelta(prev.SumMs, cur.SumMs),
		Buckets: buckets,
		Status:  deltaStatus(prev.Status, cur.Status),
	}
}

func deltaStatus(prev, cur core.StatusClasses) core.StatusClasses {
	return core.StatusClasses{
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

func totalRequests(m core.LatencyMetrics) uint64 {
	var total uint64
	for _, rl := range m.Routes {
		total += rl.Count
	}
	return total
}

func (b *BackendPerfBucket) Store(ctx context.Context, signals []core.Signal) {
	for _, s := range signals {
		b.history.Add(s)
	}
}

type BackendPerfData struct {
	Routes     []RouteStat
	Throughput []core.Signal
}

func (b *BackendPerfBucket) Snapshot() core.Snapshot {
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
	return core.Snapshot{
		ID:        b.Meta().ID,
		Title:     b.Meta().Title,
		State:     core.StaleState(stale, have),
		Reason:    reason,
		Severity:  severity,
		Headline:  headline,
		UpdatedAt: updated,
		Data:      BackendPerfData{Routes: stats, Throughput: b.history.Snapshot()},
	}
}

func backendperfHealth(stats []RouteStat) (core.Severity, string) {
	if len(stats) == 0 {
		return core.SeverityOK, "no route latency yet"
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

func latencyHealth(worst RouteStat) (core.Severity, string) {
	headline := fmt.Sprintf("slowest p99 %s — %s", formatMs(worst.P99), worst.Route)
	switch {
	case worst.P99.Ms >= criticalP99Ms:
		return core.SeverityCritical, headline
	case worst.P99.Ms >= warnP99Ms:
		return core.SeverityWarn, headline
	default:
		return core.SeverityOK, headline
	}
}

func errorRateHealth(worst RouteStat) (core.Severity, string) {
	headline := fmt.Sprintf("error rate %s — %s", formatRate(worst.ErrorRate), worst.Route)
	switch {
	case worst.ErrorRate >= criticalErrorRate:
		return core.SeverityCritical, headline
	case worst.ErrorRate >= warnErrorRate:
		return core.SeverityWarn, headline
	default:
		return core.SeverityOK, headline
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

func (b *BackendPerfBucket) recordFresh(m core.LatencyMetrics) {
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
	b.reason = core.Classify(err)
}

func throughputSignal(w window) core.Signal {
	return core.Signal{
		At:   w.at,
		Kind: "throughput",
		Text: fmt.Sprintf("%.1f req/s (%d in window across %d route(s))", w.perSecond, w.requests, len(w.latency.Routes)),
	}
}

type backendPerfNullReader struct{}

func (backendPerfNullReader) AdminMetricsLive(context.Context) (core.LiveMetrics, error) {
	return core.LiveMetrics{}, &core.SourceDownError{Op: "GET /observe/metrics/live", Err: errBackendPerfUnconfigured}
}

func (BackendPerfData) IsBucketData() {}
