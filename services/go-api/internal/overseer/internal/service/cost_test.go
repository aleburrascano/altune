package service_test

import (
	"altune/go-api/internal/overseer/internal/domain"
	"altune/go-api/internal/overseer/internal/service"
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/timingtest"
	"context"
	"errors"
	"fmt"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type costFakeReader struct {
	mu    sync.Mutex
	spend domain.Spend
	err   error
	calls atomic.Int64
}

func (f *costFakeReader) CurrentPeriodSpend(context.Context) (domain.Spend, error) {
	f.calls.Add(1)
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.spend, f.err
}

func (f *costFakeReader) set(spend domain.Spend, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.spend, f.err = spend, err
}

type fakeUsageReader struct {
	mu    sync.Mutex
	usage domain.ProviderUsage
	err   error
}

func (f *fakeUsageReader) AdminProviderUsage(context.Context) (domain.ProviderUsage, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.usage, f.err
}

func (f *fakeUsageReader) set(usage domain.ProviderUsage, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.usage, f.err = usage, err
}

func costSrcDown() error {
	return &domain.SpendSourceDownError{Err: errors.New("dial refused")}
}

func usageSrcDown() error {
	return &domain.SourceDownError{Op: "GET /observe/metrics/live", Err: errors.New("dial refused")}
}

func sampleSpend() domain.Spend {
	return domain.Spend{
		Amount:      41.50,
		Currency:    "USD",
		PeriodStart: time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC),
		PeriodEnd:   time.Date(2026, 9, 16, 0, 0, 0, 0, time.UTC),
		Lines: []domain.SpendLine{
			{Service: "STORAGE", Amount: 25},
			{Service: "COMPUTE", Amount: 16.50},
		},
	}
}

func sampleUsage() domain.ProviderUsage {
	return domain.ProviderUsage{
		"deezer":  {OK: 120, Quota: 4, Error: 2},
		"spotify": {OK: 30, Quota: 0, Error: 1},
		"other":   {OK: 0, Quota: 0, Error: 0},
	}
}

func liveBucket() (*service.CostBucket, *costFakeReader, *fakeUsageReader) {
	spend := &costFakeReader{}
	spend.set(sampleSpend(), nil)
	usage := &fakeUsageReader{}
	usage.set(sampleUsage(), nil)
	return costNewBucket(spend, usage), spend, usage
}

type usageReader interface {
	AdminProviderUsage(ctx context.Context) (domain.ProviderUsage, error)
}

func connected(reader service.SpendReader) func() (service.SpendReader, error) {
	return func() (service.SpendReader, error) { return reader, nil }
}

type tickerProbe struct {
	mu        sync.Mutex
	intervals []time.Duration
	stops     atomic.Int32
}

func (p *tickerProbe) newTicker(d time.Duration) (<-chan time.Time, func()) {
	p.mu.Lock()
	p.intervals = append(p.intervals, d)
	p.mu.Unlock()
	ticks, stop := clock.NewTicker(d)
	return ticks, func() {
		stop()
		p.stops.Add(1)
	}
}

func (p *tickerProbe) requested() []time.Duration {
	p.mu.Lock()
	defer p.mu.Unlock()
	return slices.Clone(p.intervals)
}

func yield() {
	for range 200 {
		runtime.Gosched()
	}
}

func costNewBucket(spend *costFakeReader, usage usageReader) *service.CostBucket {
	return service.NewCostBucket(service.CostDeps{Now: clock.Now, NewTicker: clock.NewTicker, ConnectSpend: connected(spend), Usage: usage, SpendInterval: time.Millisecond})
}

func refreshSpend(t *testing.T, b *service.CostBucket, spend *costFakeReader) {
	t.Helper()
	b.Start(t.Context())
	from := spend.calls.Load()
	costWaitFor(t, func() bool { return spend.calls.Load() >= from+2 }, 2*time.Second, "the spend scheduler stopped reading spend")
}

func unconfigured(t *testing.T) *service.CostBucket {
	t.Helper()
	b := service.NewCostBucket(service.CostDeps{Now: clock.Now, NewTicker: clock.NewTicker, SpendInterval: time.Millisecond})
	b.Start(t.Context())
	costWaitFor(t, func() bool { return costSnapData(t, b.Snapshot()).SpendStale }, 2*time.Second, "spend never marked stale with no OCI connection")
	return b
}

func costWaitFor(t *testing.T, cond func() bool, within time.Duration, msg string) {
	t.Helper()
	timingtest.Until(t, within, msg, cond)
}

func costCollectStore(t *testing.T, b *service.CostBucket) error {
	t.Helper()
	signals, err := b.Collect(context.Background())
	b.Store(context.Background(), signals)
	return err
}

func costSnapData(t *testing.T, snap domain.Snapshot) service.CostData {
	t.Helper()
	var d service.CostData
	if err := assignData(snap.Data, &d); err != nil {
		t.Fatalf("unmarshal data: %v (%s)", err, snap.Data)
	}
	return d
}

func TestCostCollectStoreSnapshot(t *testing.T) {
	b, spend, _ := liveBucket()

	empty := b.Snapshot()
	if empty.State != domain.StateStale {
		t.Errorf("empty state = %q, want stale (nothing mirrored yet)", empty.State)
	}
	ed := costSnapData(t, empty)
	if ed.Spend != nil || ed.Usage != nil {
		t.Errorf("empty snapshot carried data: spend=%+v usage=%+v", ed.Spend, ed.Usage)
	}

	refreshSpend(t, b, spend)
	if err := costCollectStore(t, b); err != nil {
		t.Fatalf("Collect while both live = %v, want nil", err)
	}
	snap := b.Snapshot()
	if snap.State != domain.StateLive {
		t.Errorf("state = %q, want live", snap.State)
	}
	d := costSnapData(t, snap)
	if d.Spend == nil || d.Spend.Amount != 41.50 || d.Spend.Currency != "USD" {
		t.Errorf("spend = %+v, want 41.50 USD", d.Spend)
	}
	if d.Usage == nil || (*d.Usage)["deezer"].OK != 120 {
		t.Errorf("usage = %+v, want deezer ok=120", d.Usage)
	}
}

func TestStartPollsSpendAcrossTicks(t *testing.T) {
	spend := &costFakeReader{}
	spend.set(sampleSpend(), nil)
	b := costNewBucket(spend, &fakeUsageReader{})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	b.Start(ctx)

	costWaitFor(t, func() bool { return spend.calls.Load() >= 2 }, 2*time.Second,
		"spend refreshed fewer than twice through Start — the scheduler froze after one run")
	d := costSnapData(t, b.Snapshot())
	if d.Spend == nil || d.Spend.Amount != 41.50 {
		t.Errorf("scheduled spend did not flow into the snapshot: %+v", d.Spend)
	}
}

func TestStartLaunchesSchedulerOnce(t *testing.T) {
	spend := &costFakeReader{}
	spend.set(sampleSpend(), nil)
	b := costNewBucket(spend, &fakeUsageReader{})

	dead, cancelDead := context.WithCancel(context.Background())
	cancelDead()
	b.Start(dead)
	costWaitFor(t, func() bool { return spend.calls.Load() == 1 }, time.Second,
		"first Start did not run its immediate refresh")

	live, cancelLive := context.WithCancel(context.Background())
	defer cancelLive()
	b.Start(live)

	yield()
	if got := spend.calls.Load(); got != 1 {
		t.Errorf("spend refreshed %d times; a second Start launched another poller (want 1, once)", got)
	}
}

func TestSpendNotFetchedOnEveryCollect(t *testing.T) {
	spend := &costFakeReader{}
	spend.set(sampleSpend(), nil)
	usage := &fakeUsageReader{}
	usage.set(sampleUsage(), nil)
	b := costNewBucket(spend, usage)

	const collects = 50
	for i := 0; i < collects; i++ {
		if _, err := b.Collect(context.Background()); err != nil {
			t.Fatalf("collect %d: %v", i, err)
		}
	}

	if got := spend.calls.Load(); got != 0 {
		t.Errorf("spend fetched %d times across %d collects — Collect must not read spend", got, collects)
	}
}

func TestSpendServedWithItsAge(t *testing.T) {
	b, spend, _ := liveBucket()

	before := clock.Now().UTC()
	refreshSpend(t, b, spend)

	d := costSnapData(t, b.Snapshot())
	if d.SpendUpdatedAt.IsZero() {
		t.Fatal("spendUpdatedAt is zero — a served spend figure carries no age")
	}
	if d.SpendUpdatedAt.Before(before) {
		t.Errorf("spendUpdatedAt = %v, want >= the refresh time %v", d.SpendUpdatedAt, before)
	}
}

func TestSpendDegradesIndependently(t *testing.T) {
	b, spend, _ := liveBucket()
	refreshSpend(t, b, spend)
	if err := costCollectStore(t, b); err != nil {
		t.Fatalf("initial Collect: %v", err)
	}

	spend.set(domain.Spend{}, costSrcDown())
	refreshSpend(t, b, spend)
	if err := costCollectStore(t, b); err != nil {
		t.Fatalf("Collect with only OCI down = %v, want nil (independent degrade)", err)
	}
	d := costSnapData(t, b.Snapshot())
	if !d.SpendStale {
		t.Error("spendStale = false, want true")
	}
	if d.UsageStale {
		t.Error("usageStale = true, want false (go-api was up)")
	}
	if d.Spend == nil || d.Spend.Amount != 41.50 {
		t.Errorf("stale spend dropped the last-known figure: %+v", d.Spend)
	}
}

func TestUsageDegradesIndependently(t *testing.T) {
	b, spend, usage := liveBucket()
	refreshSpend(t, b, spend)
	if err := costCollectStore(t, b); err != nil {
		t.Fatalf("initial Collect: %v", err)
	}

	usage.set(nil, usageSrcDown())
	if err := costCollectStore(t, b); err != nil {
		t.Fatalf("Collect with only go-api down = %v, want nil (independent degrade)", err)
	}
	d := costSnapData(t, b.Snapshot())
	if !d.UsageStale {
		t.Error("usageStale = false, want true")
	}
	if d.SpendStale {
		t.Error("spendStale = true, want false (OCI was up)")
	}
	if d.Usage == nil || (*d.Usage)["deezer"].OK != 120 {
		t.Errorf("stale usage dropped last-known counts: %+v", d.Usage)
	}
}

func TestBothDownReturnsError(t *testing.T) {
	b, spend, usage := liveBucket()
	refreshSpend(t, b, spend)
	if err := costCollectStore(t, b); err != nil {
		t.Fatalf("initial Collect: %v", err)
	}

	spend.set(domain.Spend{}, costSrcDown())
	refreshSpend(t, b, spend)
	usage.set(nil, usageSrcDown())
	err := costCollectStore(t, b)
	if err == nil {
		t.Fatal("Collect with both sources down returned nil error")
	}
	if !errors.Is(err, service.ErrCostBothDown) {
		t.Errorf("both-down error = %v, want cost.ErrBothDown", err)
	}
	snap := b.Snapshot()
	if snap.State != domain.StateSourceDown {
		t.Errorf("state = %q, want source_down", snap.State)
	}
	d := costSnapData(t, snap)
	if !d.SpendStale || !d.UsageStale {
		t.Errorf("both halves not stale: spend=%v usage=%v", d.SpendStale, d.UsageStale)
	}
	if d.Spend == nil || d.Usage == nil {
		t.Errorf("full outage dropped last-known values: spend=%+v usage=%+v", d.Spend, d.Usage)
	}
}

func TestSnapshotCarriesRawServiceName(t *testing.T) {
	spend := &costFakeReader{}
	spend.set(domain.Spend{
		Amount:   1,
		Currency: "USD",
		Lines:    []domain.SpendLine{{Service: `<script>alert(1)</script>`, Amount: 1}},
	}, nil)
	b := costNewBucket(spend, &fakeUsageReader{})

	refreshSpend(t, b, spend)
	if err := costCollectStore(t, b); err != nil {
		t.Fatalf("Collect: %v", err)
	}
	d := costSnapData(t, b.Snapshot())
	if d.Spend == nil || len(d.Spend.Lines) != 1 || d.Spend.Lines[0].Service != `<script>alert(1)</script>` {
		t.Errorf("service name not carried verbatim: %+v", d.Spend)
	}
}

func TestNoOCIIdentifierInSnapshot(t *testing.T) {
	b, spend, _ := liveBucket()
	refreshSpend(t, b, spend)
	if err := costCollectStore(t, b); err != nil {
		t.Fatalf("Collect: %v", err)
	}
	if strings.Contains(fmt.Sprintf("%+v", b.Snapshot().Data), "ocid1.") {
		t.Errorf("snapshot leaked an OCI identifier: %+v", b.Snapshot().Data)
	}
}

func TestCostConcurrentCollectAndSnapshot(t *testing.T) {
	b, _, _ := liveBucket()
	b.Start(t.Context())

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for range 500 {
			_ = costCollectStore(t, b)
		}
	}()
	go func() {
		defer wg.Done()
		for range 500 {
			_ = b.Snapshot()
		}
	}()
	wg.Wait()
}

func TestCostUnconfiguredDegradesNotCrashes(t *testing.T) {
	b := unconfigured(t)

	if _, err := b.Collect(context.Background()); !errors.Is(err, service.ErrCostBothDown) {
		t.Fatalf("unconfigured Collect error = %v, want ErrBothDown", err)
	}
	snap := b.Snapshot()
	if snap.State != domain.StateSourceDown {
		t.Errorf("unconfigured state = %q, want source_down", snap.State)
	}
	d := costSnapData(t, snap)
	if d.Spend != nil || d.Usage != nil {
		t.Errorf("unconfigured snapshot carried data: %+v", d)
	}
}

func TestBothDownKeepsTheUsageCause(t *testing.T) {
	b := unconfigured(t)

	_, err := b.Collect(context.Background())
	if err == nil {
		t.Fatal("Collect returned nil on full outage")
	}
	if !strings.Contains(err.Error(), "cost: go-api not configured") {
		t.Errorf("both-down error dropped the usage cause: %v", err)
	}
	if !domain.IsSourceDown(err) {
		t.Errorf("both-down error = %v, want the usage half classified source-down", err)
	}
}

func TestSpendConnectionIsRetriedAfterAFailure(t *testing.T) {
	var connects atomic.Int64
	b := service.NewCostBucket(service.CostDeps{
		Now:       clock.Now,
		NewTicker: clock.NewTicker,
		ConnectSpend: func() (service.SpendReader, error) {
			connects.Add(1)
			return nil, errors.New("instance principal unavailable")
		},
		Usage:         &fakeUsageReader{},
		SpendInterval: time.Millisecond,
	})
	b.Start(t.Context())

	costWaitFor(t, func() bool { return connects.Load() >= 2 }, 2*time.Second, "a failed spend connection was not retried")
	if d := costSnapData(t, b.Snapshot()); !d.SpendStale || d.Spend != nil {
		t.Errorf("spend with no connection = stale %v, %+v; want stale and no figure", d.SpendStale, d.Spend)
	}
}

func TestSpendConnectsOnceOnSuccess(t *testing.T) {
	reader := &costFakeReader{}
	reader.set(sampleSpend(), nil)
	var connects atomic.Int64
	b := service.NewCostBucket(service.CostDeps{
		Now:       clock.Now,
		NewTicker: clock.NewTicker,
		ConnectSpend: func() (service.SpendReader, error) {
			connects.Add(1)
			return reader, nil
		},
		Usage:         &fakeUsageReader{},
		SpendInterval: time.Millisecond,
	})
	b.Start(t.Context())

	costWaitFor(t, func() bool { return reader.calls.Load() >= 3 }, 2*time.Second, "spend was not read three times")
	if got := connects.Load(); got != 1 {
		t.Errorf("connected %d times, want 1 (kept after success)", got)
	}
}

func TestSpendReadsStopWhenTheContextEnds(t *testing.T) {
	reader := &costFakeReader{}
	reader.set(sampleSpend(), nil)
	probe := &tickerProbe{}
	b := service.NewCostBucket(service.CostDeps{Now: clock.Now, NewTicker: probe.newTicker, ConnectSpend: connected(reader), Usage: &fakeUsageReader{}, SpendInterval: time.Millisecond})
	ctx, cancel := context.WithCancel(context.Background())
	b.Start(ctx)
	costWaitFor(t, func() bool { return reader.calls.Load() > 0 }, 2*time.Second, "the scheduler never ran the immediate refresh")

	cancel()
	costWaitFor(t, func() bool { return probe.stops.Load() == 1 }, 2*time.Second, "the scheduler never stopped its ticker")
	settled := reader.calls.Load()
	yield()
	if got := reader.calls.Load(); got != settled {
		t.Errorf("spend read %d more times after the context ended, want 0", got-settled)
	}
}

type panickingReader struct{ calls atomic.Int64 }

func (p *panickingReader) CurrentPeriodSpend(context.Context) (domain.Spend, error) {
	p.calls.Add(1)
	panic("spend read blew up")
}

func TestSpendRefreshSurvivesAPanickingRead(t *testing.T) {
	reader := &panickingReader{}
	b := service.NewCostBucket(service.CostDeps{Now: clock.Now, NewTicker: clock.NewTicker, ConnectSpend: connected(reader), Usage: &fakeUsageReader{}, SpendInterval: time.Millisecond})
	b.Start(t.Context())

	costWaitFor(t, func() bool { return reader.calls.Load() >= 3 }, 2*time.Second, "the scheduler stopped after a panicking read")
}

func TestANonPositiveSpendIntervalFallsBackToHourly(t *testing.T) {
	for _, interval := range []time.Duration{0, -time.Second} {
		reader := &costFakeReader{}
		reader.set(sampleSpend(), nil)
		probe := &tickerProbe{}
		b := service.NewCostBucket(service.CostDeps{Now: clock.Now, NewTicker: probe.newTicker, ConnectSpend: connected(reader), Usage: &fakeUsageReader{}, SpendInterval: interval})
		b.Start(t.Context())

		costWaitFor(t, func() bool { return reader.calls.Load() == 1 }, 2*time.Second, "the scheduler never ran the immediate refresh")
		costWaitFor(t, func() bool { return len(probe.requested()) == 1 }, 2*time.Second, "the scheduler never created its ticker")
		if got := probe.requested(); got[0] != time.Hour {
			t.Errorf("interval %v: ticker every %v, want the hourly default", interval, got[0])
		}
	}
}

func TestSeverityCriticalWhenAProviderNeverSucceeds(t *testing.T) {
	spend := &costFakeReader{}
	spend.set(sampleSpend(), nil)
	usage := &fakeUsageReader{}
	usage.set(domain.ProviderUsage{
		"deezer":  {OK: 0, Quota: 40, Error: 12},
		"spotify": {OK: 30, Quota: 0, Error: 1},
	}, nil)
	b := costNewBucket(spend, usage)
	refreshSpend(t, b, spend)
	if err := costCollectStore(t, b); err != nil {
		t.Fatalf("Collect: %v", err)
	}

	snap := b.Snapshot()

	if snap.Severity != domain.SeverityCritical {
		t.Errorf("severity = %q, want critical", snap.Severity)
	}
	if snap.State != domain.StateLive {
		t.Errorf("state = %q, want live — a failing provider is not a stale source", snap.State)
	}
	if snap.Headline != "41.50 USD month-to-date · 83 provider calls" {
		t.Errorf("headline = %q, want both halves' money figures", snap.Headline)
	}
}

func TestSeverityWarnsWhenAProviderMostlyFails(t *testing.T) {
	spend := &costFakeReader{}
	spend.set(sampleSpend(), nil)
	usage := &fakeUsageReader{}
	usage.set(domain.ProviderUsage{"deezer": {OK: 10, Quota: 20, Error: 5}}, nil)
	b := costNewBucket(spend, usage)
	refreshSpend(t, b, spend)
	if err := costCollectStore(t, b); err != nil {
		t.Fatalf("Collect: %v", err)
	}

	if got := b.Snapshot().Severity; got != domain.SeverityWarn {
		t.Errorf("severity = %q, want warn", got)
	}
}

func TestSeverityOKWhenProvidersMostlySucceed(t *testing.T) {
	b, spend, _ := liveBucket()
	refreshSpend(t, b, spend)
	if err := costCollectStore(t, b); err != nil {
		t.Fatalf("Collect: %v", err)
	}

	snap := b.Snapshot()

	if snap.Severity != domain.SeverityOK {
		t.Errorf("severity = %q, want ok", snap.Severity)
	}
	if snap.Headline != "41.50 USD month-to-date · 157 provider calls" {
		t.Errorf("headline = %q, want both halves' money figures", snap.Headline)
	}
}

type costRecordedPoint struct {
	bucket string
	series string
	point  domain.Point
}

type costRecordingSeries struct {
	mu     sync.Mutex
	points []costRecordedPoint
}

func (r *costRecordingSeries) Record(_ context.Context, bucket, series string, p domain.Point) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.points = append(r.points, costRecordedPoint{bucket: bucket, series: series, point: p})
}

func (r *costRecordingSeries) Query(context.Context, string, string, time.Time, time.Time) ([]domain.Point, error) {
	return nil, nil
}

func (r *costRecordingSeries) named(series string) []domain.Point {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []domain.Point
	for _, p := range r.points {
		if p.bucket == "cost" && p.series == series {
			out = append(out, p.point)
		}
	}
	return out
}

func costBucketWithSeries(spend *costFakeReader, usage usageReader) (*service.CostBucket, *costRecordingSeries) {
	b := costNewBucket(spend, usage)
	series := &costRecordingSeries{}
	b.UseSeries(series)
	return b, series
}

func TestRefreshSpendRecordsOnePointOnANewReading(t *testing.T) {
	reader := &costFakeReader{}
	reader.set(sampleSpend(), nil)
	b, series := costBucketWithSeries(reader, &fakeUsageReader{})

	refreshSpend(t, b, reader)

	monthToDate := series.named("spend_month_to_date")
	if len(monthToDate) != 1 {
		t.Fatalf("spend_month_to_date recorded %d points, want 1: %+v", len(monthToDate), monthToDate)
	}
	if got := monthToDate[0].Value; got != sampleSpend().Amount {
		t.Errorf("spend_month_to_date = %v, want %v", got, sampleSpend().Amount)
	}
	if got := series.named("spend_daily"); len(got) != 1 {
		t.Fatalf("spend_daily recorded %d points, want 1: %+v", len(got), got)
	}
}

func TestRefreshSpendRecordsNothingOnARepeatedIdenticalPoll(t *testing.T) {
	reader := &costFakeReader{}
	reader.set(sampleSpend(), nil)
	b, series := costBucketWithSeries(reader, &fakeUsageReader{})

	refreshSpend(t, b, reader)
	refreshSpend(t, b, reader)
	refreshSpend(t, b, reader)

	if got := series.named("spend_month_to_date"); len(got) != 1 {
		t.Errorf("spend_month_to_date recorded %d points across 3 identical polls, want 1: %+v", len(got), got)
	}
	if got := series.named("spend_daily"); len(got) != 1 {
		t.Errorf("spend_daily recorded %d points across 3 identical polls, want 1: %+v", len(got), got)
	}
}

func TestRefreshSpendRecordsAgainWhenTheReadingChanges(t *testing.T) {
	reader := &costFakeReader{}
	reader.set(sampleSpend(), nil)
	b, series := costBucketWithSeries(reader, &fakeUsageReader{})
	refreshSpend(t, b, reader)

	changed := sampleSpend()
	changed.Amount += 10
	reader.set(changed, nil)
	refreshSpend(t, b, reader)

	monthToDate := series.named("spend_month_to_date")
	if len(monthToDate) != 2 {
		t.Fatalf("spend_month_to_date recorded %d points across a changed reading, want 2: %+v", len(monthToDate), monthToDate)
	}
	if got := monthToDate[1].Value; got != changed.Amount {
		t.Errorf("spend_month_to_date second point = %v, want %v", got, changed.Amount)
	}
	daily := series.named("spend_daily")
	if len(daily) != 2 {
		t.Fatalf("spend_daily recorded %d points across a changed reading, want 2: %+v", len(daily), daily)
	}
	if got := daily[1].Value; got != 10 {
		t.Errorf("spend_daily second point = %v, want the 10 delta since the previous reading", got)
	}
}

func TestCollectRecordsProviderCallsPerProvider(t *testing.T) {
	usage := &fakeUsageReader{}
	usage.set(sampleUsage(), nil)
	b, series := costBucketWithSeries(&costFakeReader{}, usage)

	if err := costCollectStore(t, b); err != nil {
		t.Fatalf("Collect: %v", err)
	}

	if got := series.named("provider_calls:" + "deezer"); len(got) != 1 || got[0].Value != 126 {
		t.Errorf("provider_calls:deezer = %+v, want one point of 126", got)
	}
	if got := series.named("provider_calls:" + "spotify"); len(got) != 1 || got[0].Value != 31 {
		t.Errorf("provider_calls:spotify = %+v, want one point of 31", got)
	}
}

func TestKeySeriesIsSpendMonthToDate(t *testing.T) {
	b := costNewBucket(&costFakeReader{}, &fakeUsageReader{})
	if got := b.KeySeries(); got != "spend_month_to_date" {
		t.Errorf("KeySeries() = %q, want %q", got, "spend_month_to_date")
	}
}

func TestCollectAndRefreshSpendWithoutSeriesStillWork(t *testing.T) {
	spend := &costFakeReader{}
	spend.set(sampleSpend(), nil)
	usage := &fakeUsageReader{}
	usage.set(sampleUsage(), nil)
	b := costNewBucket(spend, usage)

	refreshSpend(t, b, spend)
	if _, err := b.Collect(context.Background()); err != nil {
		t.Fatalf("Collect with no series wired: %v", err)
	}
}

func TestSpendDailyResetsAcrossANewBillingPeriod(t *testing.T) {
	reader := &costFakeReader{}
	first := sampleSpend()
	reader.set(first, nil)
	b, series := costBucketWithSeries(reader, &fakeUsageReader{})
	refreshSpend(t, b, reader)

	next := domain.Spend{
		Amount:      5,
		Currency:    first.Currency,
		PeriodStart: first.PeriodStart.AddDate(0, 1, 0),
		PeriodEnd:   first.PeriodEnd.AddDate(0, 1, 0),
	}
	reader.set(next, nil)
	refreshSpend(t, b, reader)

	daily := series.named("spend_daily")
	if len(daily) != 2 {
		t.Fatalf("spend_daily recorded %d points across a period rollover, want 2: %+v", len(daily), daily)
	}
	if daily[1].Value != next.Amount {
		t.Errorf("spend_daily after rollover = %v, want the fresh period's whole amount %v", daily[1].Value, next.Amount)
	}
}

func dailyAfter(t *testing.T, first, second domain.Spend) float64 {
	t.Helper()
	reader := &costFakeReader{}
	reader.set(first, nil)
	b, series := costBucketWithSeries(reader, &fakeUsageReader{})
	refreshSpend(t, b, reader)
	reader.set(second, nil)
	refreshSpend(t, b, reader)

	daily := series.named("spend_daily")
	if len(daily) != 2 {
		t.Fatalf("spend_daily recorded %d points across two readings, want 2: %+v", len(daily), daily)
	}
	return daily[1].Value
}

func TestSpendDailyDeltaSamePeriodDecreaseIsZero(t *testing.T) {
	periodStart := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)

	got := dailyAfter(t, domain.Spend{Amount: 120, PeriodStart: periodStart}, domain.Spend{Amount: 90, PeriodStart: periodStart})

	if got != 0 {
		t.Fatalf("spend_daily = %v, want 0 for a same-period decrease", got)
	}
}

func TestSpendDailyDeltaRollingIntoNewPeriodKeepsFullAmount(t *testing.T) {
	baseline := domain.Spend{Amount: 300, PeriodStart: time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)}
	reading := domain.Spend{Amount: 40, PeriodStart: time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)}

	got := dailyAfter(t, baseline, reading)

	if got != reading.Amount {
		t.Fatalf("spend_daily = %v, want %v for a period rollover", got, reading.Amount)
	}
}

func TestTheFirstReadingCountsInFull(t *testing.T) {
	reader := &costFakeReader{}
	reader.set(domain.Spend{Amount: 75, PeriodStart: time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)}, nil)
	b, series := costBucketWithSeries(reader, &fakeUsageReader{})
	refreshSpend(t, b, reader)

	if daily := series.named("spend_daily"); len(daily) != 1 || daily[0].Value != 75 {
		t.Fatalf("spend_daily after the first reading = %+v, want one point of 75", daily)
	}
}
