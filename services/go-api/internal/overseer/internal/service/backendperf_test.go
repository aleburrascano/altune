package service_test

import (
	"altune/go-api/internal/overseer/internal/domain"
	"altune/go-api/internal/overseer/internal/service"
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/errtest"
	"altune/go-api/internal/shared/timingtest"
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

type backendPerfFakeReader struct {
	mu   sync.Mutex
	live domain.LiveMetrics
	err  error
}

type metricsReader interface {
	AdminMetricsLive(ctx context.Context) (domain.LiveMetrics, error)
}

func backendPerfNewBucket(reader metricsReader) *service.BackendPerfBucket {
	return service.NewBackendPerfBucket(service.BackendPerfDeps{Now: clock.Now, Reader: reader})
}

const (
	backendPerfHistoryCapacity = 120
	minErrorSamples            = 10
	warnP99Ms                  = 100.0
)

func (f *backendPerfFakeReader) AdminMetricsLive(context.Context) (domain.LiveMetrics, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.live, f.err
}

func (f *backendPerfFakeReader) set(live domain.LiveMetrics, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.live, f.err = live, err
}

func backendPerfSrcDown() error {
	return &domain.SourceDownError{Op: "GET /observe/metrics/live", Err: errors.New("dial refused")}
}

func liveWith(routes map[string]domain.RouteLatency) domain.LiveMetrics {
	return domain.LiveMetrics{Latency: domain.LatencyMetrics{Routes: routes}}
}

func backendPerfCollectStore(t *testing.T, b *service.BackendPerfBucket) error {
	t.Helper()
	signals, err := b.Collect(t.Context())
	b.Store(t.Context(), signals)
	return errtest.Surface(err)
}

func backendPerfSnapData(t *testing.T, snap domain.Snapshot) service.BackendPerfData {
	t.Helper()
	var d service.BackendPerfData
	if err := assignData(snap.Data, &d); err != nil {
		t.Fatalf("unmarshal data: %v (%s)", err, snap.Data)
	}
	return d
}

func TestBackendPerfCollectStoreSnapshot(t *testing.T) {
	reader := &backendPerfFakeReader{}
	reader.set(liveWith(map[string]domain.RouteLatency{
		"/v1/tracks/{trackId}": {Count: 100, SumMs: 750, Buckets: hist(map[string]uint64{"10": 100})},
	}), nil)
	b := backendPerfNewBucket(reader)

	empty := b.Snapshot()
	if empty.State != domain.StateStale {
		t.Errorf("empty state = %q, want stale (no data yet)", empty.State)
	}
	if got := len(backendPerfSnapData(t, empty).Routes); got != 0 {
		t.Errorf("empty routes = %d, want 0", got)
	}

	if err := backendPerfCollectStore(t, b); err != nil {
		t.Fatalf("Collect while live = %v, want nil", err)
	}
	snap := b.Snapshot()
	if snap.State != domain.StateLive {
		t.Errorf("state = %q, want live", snap.State)
	}
	d := backendPerfSnapData(t, snap)
	if len(d.Routes) != 1 || d.Routes[0].Route != "/v1/tracks/{trackId}" {
		t.Fatalf("routes = %+v, want the one route", d.Routes)
	}
	if d.Routes[0].P99.Ms <= 0 {
		t.Errorf("p99 = %v, want a positive estimate", d.Routes[0].P99)
	}
	if len(d.Throughput) == 0 {
		t.Errorf("throughput trend empty, want a sample")
	}
}

func TestSlowestRouteFirst(t *testing.T) {
	reader := &backendPerfFakeReader{}
	reader.set(liveWith(map[string]domain.RouteLatency{
		"/fast": {Count: 100, Buckets: hist(map[string]uint64{"10": 100})},
		"/slow": {Count: 100, Buckets: hist(map[string]uint64{"1000": 100})},
	}), nil)
	b := backendPerfNewBucket(reader)

	if err := backendPerfCollectStore(t, b); err != nil {
		t.Fatalf("Collect: %v", err)
	}
	d := backendPerfSnapData(t, b.Snapshot())
	if len(d.Routes) < 2 || d.Routes[0].Route != "/slow" {
		t.Errorf("slowest route not first: %+v", d.Routes)
	}
}

func TestDegradesToSourceDown(t *testing.T) {
	reader := &backendPerfFakeReader{}
	reader.set(liveWith(map[string]domain.RouteLatency{
		"/v1/tracks/{trackId}": {Count: 100, Buckets: hist(map[string]uint64{"10": 100})},
	}), nil)
	b := backendPerfNewBucket(reader)

	if err := backendPerfCollectStore(t, b); err != nil {
		t.Fatalf("initial Collect: %v", err)
	}
	if snap := b.Snapshot(); snap.State != domain.StateLive {
		t.Fatalf("pre-degrade state = %q, want live", snap.State)
	}

	reader.set(domain.LiveMetrics{}, backendPerfSrcDown())
	err := backendPerfCollectStore(t, b)
	if err == nil {
		t.Fatal("Collect with source down returned nil error")
	}
	if !domain.IsSourceDown(err) {
		t.Errorf("degraded collect error is not source-down: %v", err)
	}
	snap := b.Snapshot()
	if snap.State != domain.StateSourceDown {
		t.Errorf("post-degrade state = %q, want source_down", snap.State)
	}
	if d := backendPerfSnapData(t, snap); len(d.Routes) != 1 || d.Routes[0].Route != "/v1/tracks/{trackId}" {
		t.Errorf("stale snapshot dropped the last-known route: %+v", d.Routes)
	}
}

func TestSnapshotCarriesRawRoute(t *testing.T) {
	reader := &backendPerfFakeReader{}
	reader.set(liveWith(map[string]domain.RouteLatency{
		`/x/<script>alert(1)</script>`: {Count: 10, Buckets: hist(map[string]uint64{"10": 10})},
	}), nil)
	b := backendPerfNewBucket(reader)

	if err := backendPerfCollectStore(t, b); err != nil {
		t.Fatalf("Collect: %v", err)
	}
	d := backendPerfSnapData(t, b.Snapshot())
	if len(d.Routes) != 1 || !strings.Contains(d.Routes[0].Route, "<script>alert(1)</script>") {
		t.Errorf("route not carried verbatim for the frontend to escape: %+v", d.Routes)
	}
}

func TestBackendPerfStaysBoundedUnderLoad(t *testing.T) {
	reader := &backendPerfFakeReader{}
	reader.set(liveWith(map[string]domain.RouteLatency{
		"/a": {Count: 1, Buckets: hist(map[string]uint64{"10": 1})},
	}), nil)
	b := backendPerfNewBucket(reader)

	for i := 0; i < backendPerfHistoryCapacity*3; i++ {
		if err := backendPerfCollectStore(t, b); err != nil {
			t.Fatalf("Collect #%d: %v", i, err)
		}
	}
	if got := len(backendPerfSnapData(t, b.Snapshot()).Throughput); got != backendPerfHistoryCapacity {
		t.Errorf("throughput history holds %d windows, want capped at %d", got, backendPerfHistoryCapacity)
	}
}

func TestBackendPerfConcurrentCollectAndSnapshot(t *testing.T) {
	reader := &backendPerfFakeReader{}
	reader.set(liveWith(map[string]domain.RouteLatency{
		"/a": {Count: 5, Buckets: hist(map[string]uint64{"10": 5})},
	}), nil)
	b := backendPerfNewBucket(reader)

	wg := timingtest.NewGroup(t)
	wg.Go(t.Context(), func() {
		for range 500 {
			_ = backendPerfCollectStore(t, b)
		}
	})

	wg.Go(t.Context(), func() {
		for range 500 {
			_ = b.Snapshot()
		}
	})

	wg.Wait()
}

func TestSeverityCriticalWhenSlowestRouteIsHot(t *testing.T) {
	reader := &backendPerfFakeReader{}
	reader.set(liveWith(map[string]domain.RouteLatency{
		"/v1/discovery/search": {Count: 100, Buckets: hist(map[string]uint64{"1000": 100})},
	}), nil)
	b := backendPerfNewBucket(reader)
	if err := backendPerfCollectStore(t, b); err != nil {
		t.Fatalf("Collect: %v", err)
	}

	snap := b.Snapshot()

	if snap.Severity != domain.SeverityCritical {
		t.Errorf("severity = %q, want critical", snap.Severity)
	}
	if snap.State != domain.StateLive {
		t.Errorf("state = %q, want live — a slow route is not a stale source", snap.State)
	}
	if snap.Headline != "slowest p99 995 ms — /v1/discovery/search" {
		t.Errorf("headline = %q, want the worst p99 and its route", snap.Headline)
	}
}

func TestSeverityWarnsInTheAmberBand(t *testing.T) {
	reader := &backendPerfFakeReader{}
	reader.set(liveWith(map[string]domain.RouteLatency{
		"/v1/library": {Count: 100, Buckets: hist(map[string]uint64{"250": 100})},
	}), nil)
	b := backendPerfNewBucket(reader)
	if err := backendPerfCollectStore(t, b); err != nil {
		t.Fatalf("Collect: %v", err)
	}

	snap := b.Snapshot()

	if snap.Severity != domain.SeverityWarn {
		t.Errorf("severity = %q, want warn", snap.Severity)
	}
	if !strings.Contains(snap.Headline, "/v1/library") {
		t.Errorf("headline = %q, want the slowest route named", snap.Headline)
	}
}

func TestSeverityOKWhenEveryRouteIsFast(t *testing.T) {
	reader := &backendPerfFakeReader{}
	reader.set(liveWith(map[string]domain.RouteLatency{
		"/v1/library": {Count: 100, Buckets: hist(map[string]uint64{"10": 100})},
	}), nil)
	b := backendPerfNewBucket(reader)
	if err := backendPerfCollectStore(t, b); err != nil {
		t.Fatalf("Collect: %v", err)
	}

	snap := b.Snapshot()

	if snap.Severity != domain.SeverityOK {
		t.Errorf("severity = %q, want ok", snap.Severity)
	}
	if snap.Headline != "slowest p99 10 ms — /v1/library" {
		t.Errorf("headline = %q, want the worst p99 and its route", snap.Headline)
	}
}

func TestRouteWithFailingResponsesShowsErrorRate(t *testing.T) {
	reader := &backendPerfFakeReader{}
	reader.set(liveWith(map[string]domain.RouteLatency{
		"/v1/discovery/search": {
			Count:   100,
			Buckets: hist(map[string]uint64{"10": 100}),
			Status:  domain.StatusClasses{Count2xx: 95, Count5xx: 5},
		},
	}), nil)
	b := backendPerfNewBucket(reader)

	if err := backendPerfCollectStore(t, b); err != nil {
		t.Fatalf("Collect: %v", err)
	}

	d := backendPerfSnapData(t, b.Snapshot())
	if len(d.Routes) != 1 || d.Routes[0].ErrorRate != 0.05 {
		t.Errorf("error_rate = %+v, want 0.05 (5 of 100 responses were 5xx)", d.Routes)
	}
}

func TestHighErrorRateRaisesSeverity(t *testing.T) {
	reader := &backendPerfFakeReader{}
	reader.set(liveWith(map[string]domain.RouteLatency{
		"/v1/discovery/search": {
			Count:   100,
			Buckets: hist(map[string]uint64{"10": 100}),
			Status:  domain.StatusClasses{Count5xx: 100},
		},
	}), nil)
	b := backendPerfNewBucket(reader)
	if err := backendPerfCollectStore(t, b); err != nil {
		t.Fatalf("Collect: %v", err)
	}

	snap := b.Snapshot()

	if snap.Severity != domain.SeverityCritical {
		t.Errorf("severity = %q, want critical — a fast route serving only 5xx is a failure", snap.Severity)
	}
	if snap.Headline != "error rate 100.0% — /v1/discovery/search" {
		t.Errorf("headline = %q, want the error rate and its route", snap.Headline)
	}
}

func TestSingleErrorOnIdleRouteDoesNotGradeCritical(t *testing.T) {
	reader := &backendPerfFakeReader{}
	reader.set(liveWith(map[string]domain.RouteLatency{
		"/v1/discovery/search": {
			Count:   1,
			Buckets: hist(map[string]uint64{"10": 1}),
			Status:  domain.StatusClasses{Count5xx: 1},
		},
	}), nil)
	b := backendPerfNewBucket(reader)
	if err := backendPerfCollectStore(t, b); err != nil {
		t.Fatalf("Collect: %v", err)
	}

	snap := b.Snapshot()

	if snap.Severity != domain.SeverityOK {
		t.Errorf("severity = %q, want ok — one 5xx in a one-request window is not evidence", snap.Severity)
	}
	d := backendPerfSnapData(t, snap)
	if len(d.Routes) != 1 || d.Routes[0].ErrorRate != 1 || d.Routes[0].ErrorSamples != 1 {
		t.Errorf("routes = %+v, want the raw 100%% rate over 1 sample still reported", d.Routes)
	}
}

func TestErrorRateGradesCriticalAtTheSampleFloor(t *testing.T) {
	reader := &backendPerfFakeReader{}
	reader.set(liveWith(map[string]domain.RouteLatency{
		"/v1/discovery/search": {
			Count:   minErrorSamples,
			Buckets: hist(map[string]uint64{"10": minErrorSamples}),
			Status:  domain.StatusClasses{Count5xx: minErrorSamples},
		},
	}), nil)
	b := backendPerfNewBucket(reader)
	if err := backendPerfCollectStore(t, b); err != nil {
		t.Fatalf("Collect: %v", err)
	}

	snap := b.Snapshot()

	if snap.Severity != domain.SeverityCritical {
		t.Errorf("severity = %q, want critical — %d classified responses is a meaningful sample", snap.Severity, minErrorSamples)
	}
	if snap.Headline != "error rate 100.0% — /v1/discovery/search" {
		t.Errorf("headline = %q, want the error rate and its route", snap.Headline)
	}
}

func TestIdleRouteDoesNotHideAFailingBusyRoute(t *testing.T) {
	reader := &backendPerfFakeReader{}
	reader.set(liveWith(map[string]domain.RouteLatency{
		"/health": {
			Count:   1,
			Buckets: hist(map[string]uint64{"10": 1}),
			Status:  domain.StatusClasses{Count5xx: 1},
		},
		"/v1/discovery/search": {
			Count:   200,
			Buckets: hist(map[string]uint64{"10": 200}),
			Status:  domain.StatusClasses{Count2xx: 160, Count5xx: 40},
		},
	}), nil)
	b := backendPerfNewBucket(reader)
	if err := backendPerfCollectStore(t, b); err != nil {
		t.Fatalf("Collect: %v", err)
	}

	snap := b.Snapshot()

	if snap.Severity != domain.SeverityCritical {
		t.Errorf("severity = %q, want critical — 40 of 200 responses were 5xx", snap.Severity)
	}
	if snap.Headline != "error rate 20.0% — /v1/discovery/search" {
		t.Errorf("headline = %q, want the busy failing route, not the idle 100%% one", snap.Headline)
	}
}

func TestWindowsErrorRateAcrossSuccessiveReads(t *testing.T) {
	reader := &backendPerfFakeReader{}
	reader.set(liveWith(map[string]domain.RouteLatency{
		"/v1/discovery/search": {
			Count:   1000,
			Buckets: hist(map[string]uint64{"10": 1000}),
			Status:  domain.StatusClasses{Count5xx: 1000},
		},
	}), nil)
	b := backendPerfNewBucket(reader)

	if err := backendPerfCollectStore(t, b); err != nil {
		t.Fatalf("first Collect: %v", err)
	}
	if snap := b.Snapshot(); snap.Severity != domain.SeverityCritical {
		t.Fatalf("first-read severity = %q, want critical (all 5xx so far)", snap.Severity)
	}

	reader.set(liveWith(map[string]domain.RouteLatency{
		"/v1/discovery/search": {
			Count:   2000,
			Buckets: hist(map[string]uint64{"10": 2000}),
			Status:  domain.StatusClasses{Count2xx: 1000, Count5xx: 1000},
		},
	}), nil)
	if err := backendPerfCollectStore(t, b); err != nil {
		t.Fatalf("second Collect: %v", err)
	}

	snap := b.Snapshot()
	if snap.Severity != domain.SeverityOK {
		t.Errorf("windowed severity = %q, want ok — the recent window is 1000 healthy responses", snap.Severity)
	}
	d := backendPerfSnapData(t, snap)
	if len(d.Routes) != 1 || d.Routes[0].ErrorRate != 0 {
		t.Errorf("windowed error_rate = %+v, want 0 (the delta added no 5xx), not the diluted lifetime 0.5", d.Routes)
	}
}

func TestBackendPerfUnconfiguredDegradesNotCrashes(t *testing.T) {
	b := service.NewBackendPerfBucket(service.BackendPerfDeps{Now: clock.Now})

	if _, err := b.Collect(t.Context()); !domain.IsSourceDown(err) {
		t.Fatalf("unconfigured Collect error = %v, want source-down", err)
	}
	if snap := b.Snapshot(); snap.State != domain.StateSourceDown {
		t.Errorf("unconfigured state = %q, want source_down", snap.State)
	}
}

func TestWindowsLatencyAcrossSuccessiveReads(t *testing.T) {
	reader := &backendPerfFakeReader{}
	reader.set(liveWith(map[string]domain.RouteLatency{
		"/v1/discovery/search": {Count: 1000, Buckets: hist(map[string]uint64{"1000": 1000})},
	}), nil)
	b := backendPerfNewBucket(reader)

	if err := backendPerfCollectStore(t, b); err != nil {
		t.Fatalf("first Collect: %v", err)
	}
	if snap := b.Snapshot(); snap.Severity != domain.SeverityCritical {
		t.Fatalf("first-read severity = %q, want critical (all slow so far)", snap.Severity)
	}

	reader.set(liveWith(map[string]domain.RouteLatency{
		"/v1/discovery/search": {Count: 1100, Buckets: hist(map[string]uint64{"1000": 1000, "10": 100})},
	}), nil)
	if err := backendPerfCollectStore(t, b); err != nil {
		t.Fatalf("second Collect: %v", err)
	}

	snap := b.Snapshot()
	if snap.Severity != domain.SeverityOK {
		t.Errorf("windowed severity = %q, want ok — the recent window is 100 fast requests", snap.Severity)
	}
	d := backendPerfSnapData(t, snap)
	if len(d.Routes) != 1 {
		t.Fatalf("routes = %+v, want the one route in the window", d.Routes)
	}
	if d.Routes[0].Count != 100 {
		t.Errorf("windowed count = %d, want 100 (the delta), not the 1100 lifetime total", d.Routes[0].Count)
	}
	if d.Routes[0].P99.Ms >= warnP99Ms {
		t.Errorf("windowed p99 = %v ms, want a fast estimate below the warn band", d.Routes[0].P99.Ms)
	}
}

func TestWindowsTrafficAsDeltaNotLifetime(t *testing.T) {
	reader := &backendPerfFakeReader{}
	reader.set(liveWith(map[string]domain.RouteLatency{
		"/a": {Count: 1000, Buckets: hist(map[string]uint64{"10": 1000})},
	}), nil)
	b := backendPerfNewBucket(reader)

	if err := backendPerfCollectStore(t, b); err != nil {
		t.Fatalf("first Collect: %v", err)
	}
	reader.set(liveWith(map[string]domain.RouteLatency{
		"/a": {Count: 1150, Buckets: hist(map[string]uint64{"10": 1150})},
	}), nil)
	if err := backendPerfCollectStore(t, b); err != nil {
		t.Fatalf("second Collect: %v", err)
	}

	trend := backendPerfSnapData(t, b.Snapshot()).Throughput
	latest := trend[len(trend)-1]
	if !strings.Contains(latest.Text, "req/s") {
		t.Errorf("throughput text = %q, want a per-second rate", latest.Text)
	}
	if !strings.Contains(latest.Text, "(150 in window") {
		t.Errorf("throughput text = %q, want the 150-request delta, not the 1150 lifetime total", latest.Text)
	}
}

func TestWindowSurvivesCounterReset(t *testing.T) {
	reader := &backendPerfFakeReader{}
	reader.set(liveWith(map[string]domain.RouteLatency{
		"/a": {Count: 1000, Buckets: hist(map[string]uint64{"10": 1000})},
	}), nil)
	b := backendPerfNewBucket(reader)

	if err := backendPerfCollectStore(t, b); err != nil {
		t.Fatalf("first Collect: %v", err)
	}
	reader.set(liveWith(map[string]domain.RouteLatency{
		"/a": {Count: 7, Buckets: hist(map[string]uint64{"10": 7})},
	}), nil)
	if err := backendPerfCollectStore(t, b); err != nil {
		t.Fatalf("post-reset Collect: %v", err)
	}

	d := backendPerfSnapData(t, b.Snapshot())
	if len(d.Routes) != 1 || d.Routes[0].Count != 7 {
		t.Errorf("post-reset windowed count = %+v, want 7 (fresh), never a wrapped underflow", d.Routes)
	}
}

type backendPerfRecordedPoint struct {
	bucket string
	series string
	point  domain.Point
}

type backendPerfRecordingSeries struct {
	mu     sync.Mutex
	points []backendPerfRecordedPoint
}

func (r *backendPerfRecordingSeries) Record(_ context.Context, bucket, series string, p domain.Point) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.points = append(r.points, backendPerfRecordedPoint{bucket: bucket, series: series, point: p})
}

func (r *backendPerfRecordingSeries) Query(context.Context, string, string, time.Time, time.Time) ([]domain.Point, error) {
	return nil, nil
}

func (r *backendPerfRecordingSeries) named(series string) []domain.Point {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []domain.Point
	for _, p := range r.points {
		if p.bucket == "backendperf" && p.series == series {
			out = append(out, p.point)
		}
	}
	return out
}

func (r *backendPerfRecordingSeries) count() map[string]int {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := map[string]int{}
	for _, p := range r.points {
		out[p.series]++
	}
	return out
}

func backendPerfBucketWithSeries(reader metricsReader) (*service.BackendPerfBucket, *backendPerfRecordingSeries) {
	b := backendPerfNewBucket(reader)
	series := &backendPerfRecordingSeries{}
	b.UseSeries(series)
	return b, series
}

func TestCollectRecordsEachOverallSeriesOnce(t *testing.T) {
	reader := &backendPerfFakeReader{}
	reader.set(liveWith(map[string]domain.RouteLatency{
		"/v1/library": {
			Count:   100,
			Buckets: hist(map[string]uint64{"10": 100}),
			Status:  domain.StatusClasses{Count2xx: 95, Count5xx: 5},
		},
	}), nil)
	b, series := backendPerfBucketWithSeries(reader)

	if err := backendPerfCollectStore(t, b); err != nil {
		t.Fatalf("Collect: %v", err)
	}

	for _, name := range []string{"throughput_rps", "error_rate", "p50_ms", "p95_ms", "p99_ms"} {
		got := series.named(name)
		if len(got) != 1 {
			t.Fatalf("series %q recorded %d points, want 1: %+v", name, len(got), got)
		}
	}
	errorRatePoints := series.named("error_rate")
	if len(errorRatePoints) == 1 && errorRatePoints[0].Value != 0.05 {
		t.Errorf("error_rate = %v, want 0.05", errorRatePoints[0].Value)
	}
	p99Points := series.named("p99_ms")
	if len(p99Points) == 1 && p99Points[0].Value <= 0 {
		t.Errorf("p99_ms = %v, want a positive estimate", p99Points[0].Value)
	}
}

func TestCollectRecordsOnePerRouteSeriesPerRoute(t *testing.T) {
	reader := &backendPerfFakeReader{}
	reader.set(liveWith(map[string]domain.RouteLatency{
		"/a": {Count: 100, Buckets: hist(map[string]uint64{"10": 100})},
		"/b": {Count: 50, Buckets: hist(map[string]uint64{"25": 50})},
	}), nil)
	b, series := backendPerfBucketWithSeries(reader)

	if err := backendPerfCollectStore(t, b); err != nil {
		t.Fatalf("Collect: %v", err)
	}

	if got := series.named("p95_ms:" + "/a"); len(got) != 1 {
		t.Errorf("p95_ms:/a recorded %d points, want 1: %+v", len(got), got)
	}
	if got := series.named("p95_ms:" + "/b"); len(got) != 1 {
		t.Errorf("p95_ms:/b recorded %d points, want 1: %+v", len(got), got)
	}
}

func TestCollectNeverRecordsMoreThanMaxPerRouteSeries(t *testing.T) {
	routes := make(map[string]domain.RouteLatency, 20+15)
	for i := 0; i < 20+15; i++ {
		routes[fmt.Sprintf("/route-%02d", i)] = domain.RouteLatency{
			Count:   uint64(i + 1),
			Buckets: hist(map[string]uint64{"10": uint64(i + 1)}),
		}
	}
	reader := &backendPerfFakeReader{}
	reader.set(liveWith(routes), nil)
	b, series := backendPerfBucketWithSeries(reader)

	if err := backendPerfCollectStore(t, b); err != nil {
		t.Fatalf("Collect: %v", err)
	}

	perRoute := 0
	for name, n := range series.count() {
		if len(name) > len("p95_ms:") && name[:len("p95_ms:")] == "p95_ms:" {
			perRoute += n
		}
	}
	if perRoute > 20 {
		t.Errorf("per-route series recorded = %d, want at most 20", perRoute)
	}
}

func TestCollectKeepsTheBusiestRoutesWhenCapped(t *testing.T) {
	routes := map[string]domain.RouteLatency{
		"/busy": {Count: 1000, Buckets: hist(map[string]uint64{"10": 1000})},
		"/idle": {Count: 1, Buckets: hist(map[string]uint64{"10": 1})},
	}
	for i := 0; i < 20; i++ {
		routes[fmt.Sprintf("/mid-%02d", i)] = domain.RouteLatency{
			Count:   10,
			Buckets: hist(map[string]uint64{"10": 10}),
		}
	}
	reader := &backendPerfFakeReader{}
	reader.set(liveWith(routes), nil)
	b, series := backendPerfBucketWithSeries(reader)

	if err := backendPerfCollectStore(t, b); err != nil {
		t.Fatalf("Collect: %v", err)
	}

	if got := series.named("p95_ms:" + "/busy"); len(got) != 1 {
		t.Errorf("busiest route dropped from per-route series: %+v", got)
	}
	if got := series.named("p95_ms:" + "/idle"); len(got) != 0 {
		t.Errorf("idle route recorded a per-route series despite the cap: %+v", got)
	}
}

func TestKeySeriesIsP95MS(t *testing.T) {
	b := backendPerfNewBucket(&backendPerfFakeReader{})
	if got := b.KeySeries(); got != "p95_ms" {
		t.Errorf("KeySeries() = %q, want %q", got, "p95_ms")
	}
}

func TestBackendPerfCollectWithoutSeriesStillCollects(t *testing.T) {
	reader := &backendPerfFakeReader{}
	reader.set(liveWith(map[string]domain.RouteLatency{
		"/a": {Count: 1, Buckets: hist(map[string]uint64{"10": 1})},
	}), nil)
	b := backendPerfNewBucket(reader)

	if _, err := b.Collect(t.Context()); err != nil {
		t.Fatalf("Collect with no series wired: %v", err)
	}
}

func assignData[T any](src any, dst *T) error {
	v, ok := src.(T)
	if !ok {
		return fmt.Errorf("snapshot data is %T, want %T", src, *dst)
	}
	*dst = v
	return nil
}
