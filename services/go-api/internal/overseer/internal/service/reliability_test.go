package service_test

import (
	"altune/go-api/internal/overseer/internal/domain"
	"altune/go-api/internal/overseer/internal/service"
	sharedclock "altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/errtest"
	"altune/go-api/internal/shared/timingtest"
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

const (
	reliabilityHistoryCapacity = 120
	pollCapacity               = 120
	waitLimit                  = 5 * time.Second
	fastInterval               = time.Nanosecond
)

type reliabilityFakeReader struct {
	mu     sync.Mutex
	health domain.OperatorHealth
	err    error
}

func (f *reliabilityFakeReader) AdminHealth(context.Context) (domain.OperatorHealth, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.health, f.err
}

func (f *reliabilityFakeReader) set(h domain.OperatorHealth, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.health, f.err = h, err
}

type fakeChecker struct {
	mu     sync.Mutex
	health domain.Health
	err    error
	calls  int
}

func (f *fakeChecker) Health(context.Context) (domain.Health, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	return f.health, f.err
}

func (f *fakeChecker) set(h domain.Health, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.health, f.err = h, err
}

func (f *fakeChecker) probes() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

type reply struct {
	health domain.Health
	err    error
}

type probes struct {
	t       *testing.T
	waiting chan struct{}
	replies chan reply
}

func newProbes(t *testing.T) *probes {
	return &probes{t: t, waiting: make(chan struct{}), replies: make(chan reply)}
}

func (p *probes) Health(ctx context.Context) (domain.Health, error) {
	select {
	case p.waiting <- struct{}{}:
	case <-ctx.Done():
		return domain.Health{}, ctx.Err()
	}
	select {
	case r := <-p.replies:
		return r.health, r.err
	case <-ctx.Done():
		return domain.Health{}, ctx.Err()
	}
}

func (p *probes) start(b *service.ReliabilityBucket) {
	p.t.Helper()
	ctx, cancel := context.WithCancel(p.t.Context())
	p.t.Cleanup(func() {
		cancel()
		b.Wait()
	})
	b.Start(ctx)
	p.await()
}

func (p *probes) await() {
	t := p.t
	t.Helper()
	select {
	case <-p.waiting:
	case <-timingtest.After(waitLimit):
		t.Fatal("the poller never reached its next go-api probe")
	}
}

func (p *probes) answer(h domain.Health, err error) {
	t := p.t
	t.Helper()
	select {
	case p.replies <- reply{health: h, err: err}:
	case <-timingtest.After(waitLimit):
		t.Fatal("the poller never took the probe answer")
	}
	p.await()
}

func probedBucket(t *testing.T, reader *reliabilityFakeReader) (*service.ReliabilityBucket, *probes) {
	t.Helper()
	p := newProbes(t)
	b := service.NewReliabilityBucket(service.ReliabilityDeps{Now: sharedclock.Now, NewTicker: sharedclock.NewTicker, Reader: reader, Checker: p, Interval: fastInterval})
	p.start(b)
	return b, p
}

func reliabilityNewBucket(reader *reliabilityFakeReader) *service.ReliabilityBucket {
	return service.NewReliabilityBucket(service.ReliabilityDeps{Now: sharedclock.Now, NewTicker: sharedclock.NewTicker, Reader: reader})
}

func reliabilityEventually(t *testing.T, what string, cond func() bool) {
	t.Helper()
	timingtest.Until(t, waitLimit, what, cond)
}

func up() (domain.Health, error) { return domain.Health{Status: "ok"}, nil }

func degraded() (domain.Health, error) { return domain.Health{Status: "degraded"}, nil }

func healthyHealth() domain.OperatorHealth {
	return domain.OperatorHealth{
		DB:    "ok",
		Redis: "ok",
		Auth:  "ok",
		Detail: domain.HealthDetail{
			CheckedAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
		},
	}
}

func reliabilitySrcDown(op string) error {
	return &domain.SourceDownError{Op: op, Err: errors.New("dial refused")}
}

func reliabilityCollectStore(t *testing.T, b *service.ReliabilityBucket) error {
	t.Helper()
	signals, err := b.Collect(t.Context())
	b.Store(t.Context(), signals)
	return errtest.Surface(err)
}

func reliabilitySnapData(t *testing.T, snap domain.Snapshot) service.ReliabilityData {
	t.Helper()
	var d service.ReliabilityData
	if err := assignData(snap.Data, &d); err != nil {
		t.Fatalf("unmarshal data: %v (%s)", err, snap.Data)
	}
	return d
}

func TestMirrorCollectStoreSnapshot(t *testing.T) {
	reader := &reliabilityFakeReader{}
	reader.set(healthyHealth(), nil)

	b, probe := probedBucket(t, reader)

	if d := reliabilitySnapData(t, b.Snapshot()); d.Health != nil {
		t.Errorf("empty snapshot health = %+v, want nil", d.Health)
	}

	if err := reliabilityCollectStore(t, b); err != nil {
		t.Fatalf("Collect while healthy = %v, want nil", err)
	}
	probe.answer(up())

	snap := b.Snapshot()
	if snap.State != domain.StateLive {
		t.Errorf("state = %q, want live", snap.State)
	}
	d := reliabilitySnapData(t, snap)
	if d.Reachability != "up" {
		t.Errorf("reachability = %q, want up", d.Reachability)
	}
	if d.Health == nil || d.Health.DB != "ok" || d.Health.Redis != "ok" || d.Health.Auth != "ok" {
		t.Errorf("health pills = %+v, want all ok", d.Health)
	}
	if len(d.History) != 1 {
		t.Errorf("history = %d, want 1 sample", len(d.History))
	}
	if !snap.UpdatedAt.Equal(healthyHealth().Detail.CheckedAt) {
		t.Errorf("UpdatedAt = %v, want the health check time %v", snap.UpdatedAt, healthyHealth().Detail.CheckedAt)
	}
	if b.Meta().ID != "reliability" {
		t.Errorf("Meta.ID = %q, want reliability", b.Meta().ID)
	}
}

func TestDegradesToStaleOnAdminDown(t *testing.T) {
	reader := &reliabilityFakeReader{}
	reader.set(healthyHealth(), nil)

	b, probe := probedBucket(t, reader)
	if err := reliabilityCollectStore(t, b); err != nil {
		t.Fatalf("first collect = %v, want nil", err)
	}
	probe.answer(up())

	if snap := b.Snapshot(); snap.State != domain.StateLive {
		t.Fatalf("pre-degrade state = %q, want live", snap.State)
	}

	reader.set(domain.OperatorHealth{}, reliabilitySrcDown("GET /observe/health"))
	if err := reliabilityCollectStore(t, b); err == nil {
		t.Fatal("Collect with admin read down returned nil, want an error so the shell keeps last-known")
	}
	probe.answer(up())

	snap := b.Snapshot()
	if snap.State != domain.StateStale {
		t.Errorf("post-degrade state = %q, want stale", snap.State)
	}
	d := reliabilitySnapData(t, snap)
	if !d.AdminStale {
		t.Error("adminStale = false, want true")
	}
	if d.Health == nil || d.Health.DB != "ok" {
		t.Errorf("post-degrade dropped last-known pills: %+v", d.Health)
	}
	if d.Reachability != "up" {
		t.Errorf("own poll degraded with the admin read: reachability = %q, want up", d.Reachability)
	}
}

func TestReliabilitySnapshotCarriesRawText(t *testing.T) {
	reader := &reliabilityFakeReader{}
	evil := "<script>alert('pwn')</script>"
	h := healthyHealth()
	h.DB = "down"
	h.Detail.DBError = evil
	reader.set(h, nil)

	b := reliabilityNewBucket(reader)
	if err := reliabilityCollectStore(t, b); err != nil {
		t.Fatalf("Collect = %v, want nil", err)
	}

	d := reliabilitySnapData(t, b.Snapshot())
	if d.Health == nil || d.Health.Detail.DBError != evil {
		t.Errorf("watched-app text not carried verbatim: %+v", d.Health)
	}
}

func TestReliabilityStaysBoundedUnderLoad(t *testing.T) {
	reader := &reliabilityFakeReader{}
	reader.set(healthyHealth(), nil)
	b := reliabilityNewBucket(reader)

	for i := 0; i < 4*reliabilityHistoryCapacity; i++ {
		if err := reliabilityCollectStore(t, b); err != nil {
			t.Fatalf("collect %d = %v", i, err)
		}
	}
	if got := len(reliabilitySnapData(t, b.Snapshot()).History); got != reliabilityHistoryCapacity {
		t.Errorf("retained %d history samples, want capped at %d", got, reliabilityHistoryCapacity)
	}
}

func TestReliabilityConcurrentCollectAndSnapshot(t *testing.T) {
	reader := &reliabilityFakeReader{}
	checker := &fakeChecker{}
	reader.set(healthyHealth(), nil)
	checker.set(up())
	b := service.NewReliabilityBucket(service.ReliabilityDeps{Now: sharedclock.Now, NewTicker: sharedclock.NewTicker, Reader: reader, Checker: checker, Interval: time.Millisecond})

	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(func() {
		cancel()
		b.Wait()
	})
	b.Start(ctx)

	wg := timingtest.NewGroup(t)
	wg.Go(t.Context(), func() {
		for range 500 {
			signals, _ := b.Collect(ctx)
			b.Store(ctx, signals)
		}
	})

	wg.Go(t.Context(), func() {
		for range 500 {
			_ = b.Snapshot()
		}
	})

	wg.Go(t.Context(), func() {
		for i := range 500 {
			switch i % 2 {
			case 0:
				reader.set(domain.OperatorHealth{}, reliabilitySrcDown("GET /observe/health"))
			default:
				reader.set(healthyHealth(), nil)
			}
		}
	})

	wg.Wait()
}

func TestReliabilityUnconfiguredDegradesNotCrashes(t *testing.T) {
	b := service.NewReliabilityBucket(service.ReliabilityDeps{Now: sharedclock.Now, NewTicker: sharedclock.NewTicker})

	err := reliabilityCollectStore(t, b)
	var down *domain.SourceDownError
	if !errors.As(err, &down) || !strings.Contains(err.Error(), "not configured") {
		t.Fatalf("Collect with no go-api = %v, want the not-configured source-down error", err)
	}

	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(func() {
		cancel()
		b.Wait()
	})
	b.Start(ctx)
	reliabilityEventually(t, "the unconfigured probe to read down", func() bool {
		return reliabilitySnapData(t, b.Snapshot()).Reachability == "down"
	})

	if snap := b.Snapshot(); snap.State != domain.StateSourceDown {
		t.Errorf("unconfigured state = %q, want source_down", snap.State)
	}
}

func TestSeverityCriticalWhenDependencyDown(t *testing.T) {
	reader := &reliabilityFakeReader{}
	down := healthyHealth()
	down.DB = "down"
	reader.set(down, nil)
	b, probe := probedBucket(t, reader)
	if err := reliabilityCollectStore(t, b); err != nil {
		t.Fatalf("Collect = %v, want nil", err)
	}
	probe.answer(up())

	snap := b.Snapshot()

	if snap.Severity != domain.SeverityCritical {
		t.Errorf("severity = %q, want critical", snap.Severity)
	}
	if snap.State != domain.StateLive {
		t.Errorf("state = %q, want live — a down dependency is not a stale source", snap.State)
	}
	if snap.Headline != "dependency down · uptime 100.0%" {
		t.Errorf("headline = %q, want dependency down with the uptime figure", snap.Headline)
	}
}

func TestSeverityOKWhenEveryDependencyHealthy(t *testing.T) {
	reader := &reliabilityFakeReader{}
	reader.set(healthyHealth(), nil)
	b, probe := probedBucket(t, reader)
	if err := reliabilityCollectStore(t, b); err != nil {
		t.Fatalf("Collect = %v, want nil", err)
	}
	probe.answer(up())

	snap := b.Snapshot()

	if snap.Severity != domain.SeverityOK {
		t.Errorf("severity = %q, want ok", snap.Severity)
	}
	if snap.Headline != "uptime 100.0%" {
		t.Errorf("headline = %q, want uptime 100.0%%", snap.Headline)
	}
}

func TestSeverityWarnsAfterAFlap(t *testing.T) {
	b, probe := probedBucket(t, &reliabilityFakeReader{})

	probe.answer(domain.Health{}, reliabilitySrcDown("GET /health"))
	probe.answer(up())

	snap := b.Snapshot()

	if snap.Severity != domain.SeverityWarn {
		t.Errorf("severity = %q, want warn", snap.Severity)
	}
	if snap.Headline != "recently flapped · uptime 50.0%" {
		t.Errorf("headline = %q, want the flap named with its uptime", snap.Headline)
	}
}

func TestSeverityCriticalWhileGoAPIIsUnreachable(t *testing.T) {
	b, probe := probedBucket(t, &reliabilityFakeReader{})

	probe.answer(up())
	probe.answer(domain.Health{}, reliabilitySrcDown("GET /health"))

	snap := b.Snapshot()

	if snap.Severity != domain.SeverityCritical {
		t.Errorf("severity = %q, want critical", snap.Severity)
	}
	if snap.Headline != "go-api unreachable · uptime 50.0%" {
		t.Errorf("headline = %q, want go-api unreachable with its uptime", snap.Headline)
	}
}

func TestNoProbesYetIsSaidInTheHeadline(t *testing.T) {
	snap := reliabilityNewBucket(&reliabilityFakeReader{}).Snapshot()

	if snap.Headline != "no reachability probes yet" {
		t.Errorf("headline = %q, want no reachability probes yet", snap.Headline)
	}
	if snap.Severity != domain.SeverityOK {
		t.Errorf("severity = %q, want ok", snap.Severity)
	}
}

func TestStartKeepsPollerRunningPastFirstTick(t *testing.T) {
	reader := &reliabilityFakeReader{}
	reader.set(healthyHealth(), nil)
	checker := &fakeChecker{}
	checker.set(up())
	b := service.NewReliabilityBucket(service.ReliabilityDeps{Now: sharedclock.Now, NewTicker: sharedclock.NewTicker, Reader: reader, Checker: checker, Interval: time.Millisecond})

	appCtx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)

	b.Start(appCtx)

	firstCtx, firstCancel := context.WithCancel(t.Context())
	_, _ = b.Collect(firstCtx)
	firstCancel()

	if !timingtest.Within(2*time.Second, func() bool { return checker.probes() >= 5 }) {
		t.Fatalf("poller fired %d probes then froze after the first tick's ctx was cancelled — the #1812 regression", checker.probes())
	}

	cancel()
	b.Wait()
	settled := checker.probes()
	if got := checker.probes(); got != settled {
		t.Fatalf("poller kept probing after app ctx cancel: %d -> %d — leaked past shutdown", settled, got)
	}
}

func TestANonPositiveIntervalPollsAtTheDefaultCadence(t *testing.T) {
	for _, interval := range []time.Duration{0, -time.Second} {
		t.Run(interval.String(), func(t *testing.T) {
			checker := &fakeChecker{}
			checker.set(up())
			probe := &tickerProbe{}
			b := service.NewReliabilityBucket(service.ReliabilityDeps{Now: sharedclock.Now, NewTicker: probe.newTicker, Checker: checker, Interval: interval})
			ctx, cancel := context.WithCancel(t.Context())
			t.Cleanup(func() {
				cancel()
				b.Wait()
			})

			b.Start(ctx)
			reliabilityEventually(t, "the first probe", func() bool { return checker.probes() == 1 })
			reliabilityEventually(t, "the poller's ticker", func() bool { return len(probe.requested()) == 1 })
			if got := probe.requested(); got[0] != 30*time.Second {
				t.Fatalf("interval %v: ticker every %v, want the 30s default", interval, got[0])
			}
		})
	}
}

func TestAdminReasonOutranksPollDegraded(t *testing.T) {
	cases := []struct {
		name     string
		adminErr error
		want     string
	}{
		{"token failure stays auth", &domain.TokenError{Op: "acquire read-only token", Err: domain.ErrNoToken}, domain.ReasonAuth},
		{"forbidden stays auth", &domain.APIError{Op: "GET /observe/health", StatusCode: http.StatusForbidden}, domain.ReasonAuth},
		{"rate limit stays throttled", &domain.APIError{Op: "GET /observe/health", StatusCode: http.StatusTooManyRequests}, domain.ReasonThrottled},
		{"unreachable observe yields to degraded", reliabilitySrcDown("GET /observe/health"), domain.ReasonDegraded},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			reader := &reliabilityFakeReader{}
			reader.set(domain.OperatorHealth{}, tc.adminErr)
			b, probe := probedBucket(t, reader)
			_ = reliabilityCollectStore(t, b)
			probe.answer(degraded())

			if got := b.Snapshot().Reason; got != tc.want {
				t.Errorf("Reason = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDependencyDownOutranksPollDegraded(t *testing.T) {
	reader := &reliabilityFakeReader{}
	down := healthyHealth()
	down.DB = "down"
	reader.set(down, nil)
	b, probe := probedBucket(t, reader)
	if err := reliabilityCollectStore(t, b); err != nil {
		t.Fatalf("Collect = %v, want nil", err)
	}
	probe.answer(degraded())

	snap := b.Snapshot()

	if snap.Severity != domain.SeverityCritical {
		t.Errorf("severity = %q, want critical — a down dependency must not be demoted to warn", snap.Severity)
	}
	if snap.Headline != "dependency down · uptime 100.0%" {
		t.Errorf("headline = %q, want dependency down", snap.Headline)
	}
}

func TestDegradedProbeCountsAsReachableForUptime(t *testing.T) {
	b, probe := probedBucket(t, &reliabilityFakeReader{})

	probe.answer(degraded())
	probe.answer(up())

	snap := b.Snapshot()

	if snap.Headline != "uptime 100.0%" {
		t.Errorf("headline = %q, want uptime 100.0%% with no flap", snap.Headline)
	}
	if snap.Severity != domain.SeverityOK {
		t.Errorf("severity = %q, want ok", snap.Severity)
	}
}

func TestDegradedWindowReportsFullUptime(t *testing.T) {
	b, probe := probedBucket(t, &reliabilityFakeReader{})

	probe.answer(degraded())
	probe.answer(degraded())

	if got := b.Snapshot().Headline; got != "go-api degraded · uptime 100.0%" {
		t.Errorf("headline = %q, want go-api degraded at uptime 100.0%%", got)
	}
}

func TestKeySeriesIsLatencyMS(t *testing.T) {
	if got := reliabilityNewBucket(&reliabilityFakeReader{}).KeySeries(); got != "latency_ms" {
		t.Errorf("KeySeries() = %q, want latency_ms", got)
	}
}

func TestAnsweredProbeWritesUnderTheDeclaredKeySeries(t *testing.T) {
	b, probe, series := reliabilityBucketWithSeries(t, nil)

	probe.answer(up())

	name := b.KeySeries()
	if got := series.named(name); len(got) != 1 {
		t.Fatalf("series recorded under KeySeries() (%q) = %+v, want exactly one point", name, got)
	}
}

func TestUnansweredProbeWritesNothingUnderTheDeclaredKeySeries(t *testing.T) {
	b, probe, series := reliabilityBucketWithSeries(t, nil)

	probe.answer(domain.Health{}, reliabilitySrcDown("GET /health"))

	name := b.KeySeries()
	if got := series.named(name); len(got) != 0 {
		t.Fatalf("series recorded under KeySeries() (%q) = %+v, want none: probe was unanswered", name, got)
	}
}

func TestTokenFailureReasonIsAuthNeverDown(t *testing.T) {
	reader := &reliabilityFakeReader{}
	reader.set(domain.OperatorHealth{}, &domain.TokenError{Op: "acquire read-only token", Err: domain.ErrNoToken})

	b := reliabilityNewBucket(reader)
	if err := reliabilityCollectStore(t, b); err == nil {
		t.Fatal("Collect with a failing token source returned nil error")
	}

	snap := b.Snapshot()
	if snap.Reason != "auth" {
		t.Errorf("Reason = %q, want auth", snap.Reason)
	}
	if snap.Reason == "down" {
		t.Fatal("a dead credential classified as down; must be auth")
	}
}

func TestReasonClearsOnRecovery(t *testing.T) {
	reader := &reliabilityFakeReader{}
	reader.set(domain.OperatorHealth{}, &domain.TokenError{Op: "acquire read-only token", Err: domain.ErrNoToken})

	b := reliabilityNewBucket(reader)
	_ = reliabilityCollectStore(t, b)
	if b.Snapshot().Reason != "auth" {
		t.Fatalf("Reason after failure = %q, want auth", b.Snapshot().Reason)
	}

	reader.set(healthyHealth(), nil)
	if err := reliabilityCollectStore(t, b); err != nil {
		t.Fatalf("Collect after recovery = %v, want nil", err)
	}
	if got := b.Snapshot().Reason; got != "" {
		t.Errorf("Reason after recovery = %q, want empty", got)
	}
}

func ringNamed(t *testing.T, b domain.Bucket, name string) *domain.RingStore {
	t.Helper()
	ring := b.Rings()[name]
	if ring == nil {
		t.Fatalf("Rings() has no %q ring", name)
	}
	return ring
}

func TestRestoredHistoryAndPollRingsShowInTheSnapshot(t *testing.T) {
	b := service.NewReliabilityBucket(service.ReliabilityDeps{Now: sharedclock.Now, NewTicker: sharedclock.NewTicker})
	at := time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC)
	history := []domain.Signal{{At: at, Kind: "health", Text: "db=up redis=up auth=up (healthy)"}}
	poll := []domain.Signal{{At: at, Kind: "poll", Text: "up"}, {At: at.Add(time.Minute), Kind: "poll", Text: "down"}}
	historyRing, pollRing := ringNamed(t, b, "history"), ringNamed(t, b, "poll")

	historyRing.Restore(history)
	pollRing.Restore(poll)

	var data service.ReliabilityData
	if err := assignData(b.Snapshot().Data, &data); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(data.History) != 1 || data.History[0].Text != history[0].Text {
		t.Fatalf("snapshot history = %+v, want the restored %+v", data.History, history)
	}
	if len(data.Poll) != 2 || data.Poll[0].Text != "up" || data.Poll[1].Text != "down" {
		t.Fatalf("snapshot poll = %+v, want the restored %+v", data.Poll, poll)
	}
}

type reliabilityRecordedPoint struct {
	bucket string
	series string
	point  domain.Point
}

type reliabilityRecordingSeries struct {
	mu     sync.Mutex
	points []reliabilityRecordedPoint
}

func (r *reliabilityRecordingSeries) Record(_ context.Context, bucket, series string, p domain.Point) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.points = append(r.points, reliabilityRecordedPoint{bucket: bucket, series: series, point: p})
}

func (r *reliabilityRecordingSeries) Query(context.Context, string, string, time.Time, time.Time) ([]domain.Point, error) {
	return nil, nil
}

func (r *reliabilityRecordingSeries) named(series string) []domain.Point {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []domain.Point
	for _, p := range r.points {
		if p.bucket == "reliability" && p.series == series {
			out = append(out, p.point)
		}
	}
	return out
}

type steppingClock struct {
	at   time.Time
	step time.Duration
}

func (c *steppingClock) now() time.Time {
	current := c.at
	c.at = c.at.Add(c.step)
	return current
}

func reliabilityBucketWithSeries(t *testing.T, now func() time.Time) (*service.ReliabilityBucket, *probes, *reliabilityRecordingSeries) {
	t.Helper()
	if now == nil {
		now = sharedclock.Now
	}
	probe := newProbes(t)
	b := service.NewReliabilityBucket(service.ReliabilityDeps{NewTicker: sharedclock.NewTicker, Reader: &reliabilityFakeReader{}, Checker: probe, Interval: fastInterval, Now: now})
	series := &reliabilityRecordingSeries{}
	b.UseSeries(series)
	probe.start(b)
	return b, probe, series
}

func TestReachableProbeRecordsUpAndItsLatency(t *testing.T) {
	clock := &steppingClock{at: time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC), step: 42 * time.Millisecond}
	_, probe, series := reliabilityBucketWithSeries(t, clock.now)

	probe.answer(up())

	up := series.named("up")
	if len(up) != 1 || up[0].Value != 1 {
		t.Fatalf("up series = %+v, want one point of 1", up)
	}
	latency := series.named("latency_ms")
	if len(latency) != 1 || latency[0].Value != 42 {
		t.Fatalf("latency_ms series = %+v, want one point of 42", latency)
	}
	if !latency[0].At.Equal(up[0].At) {
		t.Fatalf("latency at %v and up at %v differ; one probe is one instant", latency[0].At, up[0].At)
	}
	if want := time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC).Add(42 * time.Millisecond); !up[0].At.Equal(want) {
		t.Fatalf("probe recorded at %v, want its finish time %v", up[0].At, want)
	}
}

func TestUnreachableProbeRecordsDownWithoutALatency(t *testing.T) {
	_, probe, series := reliabilityBucketWithSeries(t, nil)

	probe.answer(domain.Health{}, reliabilitySrcDown("GET /health"))

	if up := series.named("up"); len(up) != 1 || up[0].Value != 0 {
		t.Fatalf("up series = %+v, want one point of 0", up)
	}
	if latency := series.named("latency_ms"); len(latency) != 0 {
		t.Fatalf("latency_ms series = %+v, want none: a probe with no answer has no latency", latency)
	}
}

func TestAnsweredDegradedProbeRecordsUpAndItsLatency(t *testing.T) {
	_, probe, series := reliabilityBucketWithSeries(t, nil)

	probe.answer(degraded())

	if up := series.named("up"); len(up) != 1 || up[0].Value != 1 {
		t.Fatalf("up series = %+v, want one point of 1 (degraded is reachable)", up)
	}
	if latency := series.named("latency_ms"); len(latency) != 1 {
		t.Fatalf("latency_ms series = %+v, want one point: go-api answered", latency)
	}
}

func TestProbeWithoutSeriesStillPolls(t *testing.T) {
	b, probe := probedBucket(t, &reliabilityFakeReader{})

	probe.answer(up())

	if got := reliabilitySnapData(t, b.Snapshot()).Reachability; got != "up" {
		t.Fatalf("reachability = %q, want up with no history store wired", got)
	}
}

func TestWaitReturnsOnceThePollerHasStopped(t *testing.T) {
	b := service.NewReliabilityBucket(service.ReliabilityDeps{Now: sharedclock.Now, NewTicker: sharedclock.NewTicker, Interval: time.Hour})
	ctx, cancel := context.WithCancel(t.Context())
	b.Start(ctx)
	cancel()

	joined := make(chan struct{})
	go func() {
		b.Wait()
		close(joined)
	}()
	select {
	case <-joined:
	case <-timingtest.After(2 * time.Second):
		t.Fatal("Wait did not return after the poller's ctx was cancelled")
	}
}
