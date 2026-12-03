package service_test

import (
	"altune/go-api/internal/overseer/internal/domain"
	"altune/go-api/internal/overseer/internal/service"
	"altune/go-api/internal/shared/clock"
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type usageFakeSource struct {
	events chan domain.Event
	status atomic.Int32
}

func usageNewFakeSource(buf int) *usageFakeSource {
	f := &usageFakeSource{events: make(chan domain.Event, buf)}
	f.status.Store(int32(domain.StatusUp))
	return f
}

func (f *usageFakeSource) Run(ctx context.Context) error { <-ctx.Done(); return ctx.Err() }
func (f *usageFakeSource) Events() <-chan domain.Event   { return f.events }
func (f *usageFakeSource) Status() domain.Status         { return domain.Status(f.status.Load()) }
func (f *usageFakeSource) setStatus(s domain.Status)     { f.status.Store(int32(s)) }
func (f *usageFakeSource) push(ev domain.Event)          { f.events <- ev }

type eventSource interface {
	Run(ctx context.Context) error
	Events() <-chan domain.Event
	Status() domain.Status
	Health() (domain.Status, error)
	Drain() []domain.Event
	Dropped() int
}

func usageNewBucket(src eventSource) *service.UsageBucket {
	return service.NewUsageBucket(service.UsageDeps{Now: clock.Now, Source: src})
}

func usageCollectStore(t *testing.T, b *service.UsageBucket) {
	t.Helper()
	signals, err := b.Collect(context.Background())
	if err != nil {
		t.Fatalf("Collect: %v", err)
	}
	b.Store(context.Background(), signals)
}

func usageSnapData(t *testing.T, snap domain.Snapshot) service.UsageData {
	t.Helper()
	var d service.UsageData
	if err := assignData(snap.Data, &d); err != nil {
		t.Fatalf("unmarshal data: %v (%s)", err, snap.Data)
	}
	return d
}

func find(list []service.Count, label string) int {
	for _, c := range list {
		if c.Label == label {
			return c.Count
		}
	}
	return -1
}

func TestCollectStoreSnapshotRollups(t *testing.T) {
	src := usageNewFakeSource(16)
	b := usageNewBucket(src)

	if got := len(usageSnapData(t, b.Snapshot()).Searches); got != 0 {
		t.Errorf("empty searches = %d, want 0", got)
	}

	when := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	src.push(domain.Event{Type: "search_performed", Timestamp: when, Subject: "jazz"})
	src.push(domain.Event{Type: "search_performed", Timestamp: when, Subject: "jazz"})
	src.push(domain.Event{Type: "search_performed", Timestamp: when, Subject: "<script>funk"})
	src.push(domain.Event{Type: "play", Timestamp: when, Subject: "song a"})
	src.push(domain.Event{Type: "play", Timestamp: when, Subject: "song b"})
	src.push(domain.Event{Type: "skip", Timestamp: when, Subject: "song c"})
	usageCollectStore(t, b)

	snap := b.Snapshot()
	if snap.State != domain.StateLive {
		t.Errorf("state = %q, want live", snap.State)
	}
	d := usageSnapData(t, snap)
	if got := find(d.Searches, "jazz"); got != 2 {
		t.Errorf("jazz count = %d, want 2", got)
	}
	if got := find(d.Plays, "play"); got != 2 {
		t.Errorf("play count = %d, want 2", got)
	}
	if got := find(d.Plays, "skip"); got != 1 {
		t.Errorf("skip count = %d, want 1", got)
	}
	if got := find(d.Searches, "<script>funk"); got != 1 {
		t.Errorf("raw query count = %d, want 1 (carried unescaped)", got)
	}
	if got := find(d.Timeline, "03:04"); got != 6 {
		t.Errorf("timeline 03:04 = %d, want 6", got)
	}
	if b.Meta().ID != "usage" {
		t.Errorf("Meta.ID = %q, want usage", b.Meta().ID)
	}
}

func TestUsageHeadlineSurvivesTheSourceGoingDown(t *testing.T) {
	src := usageNewFakeSource(8)
	b := usageNewBucket(src)
	src.push(domain.Event{Type: "search_performed", Subject: "jazz"})
	src.push(domain.Event{Type: "play", Subject: "song a"})
	usageCollectStore(t, b)
	if got := b.Snapshot().Headline; got != "1 searches · 1 plays" {
		t.Fatalf("live headline = %q, want the rollup totals", got)
	}

	src.setStatus(domain.StatusDown)
	snap := b.Snapshot()

	if snap.State != domain.StateSourceDown {
		t.Fatalf("state = %q, want source_down", snap.State)
	}
	if snap.Severity != domain.SeverityOK {
		t.Errorf("severity = %q, want ok — a dropped stream is freshness, not health", snap.Severity)
	}
	if snap.Headline != "1 searches · 1 plays" {
		t.Errorf("headline = %q, want the last-known rollup totals", snap.Headline)
	}
}

func TestUsageDegradesToSourceDownWhenSourceDown(t *testing.T) {
	src := usageNewFakeSource(8)
	b := usageNewBucket(src)
	src.push(domain.Event{Type: "search_performed", Subject: "last known query"})
	usageCollectStore(t, b)

	if snap := b.Snapshot(); snap.State != domain.StateLive {
		t.Fatalf("pre-drop state = %q, want live", snap.State)
	}

	src.setStatus(domain.StatusDown)

	snap := b.Snapshot()
	if snap.State != domain.StateSourceDown {
		t.Errorf("post-drop state = %q, want source_down", snap.State)
	}
	if got := find(usageSnapData(t, snap).Searches, "last known query"); got != 1 {
		t.Errorf("post-drop lost last-known rollups: count=%d", got)
	}
}

func TestDroppedKeysSurfacesCardinalityEviction(t *testing.T) {
	const overflow = 20
	src := usageNewFakeSource(8 * searchKeyCap)
	b := usageNewBucket(src)
	for i := 0; i < searchKeyCap+overflow; i++ {
		src.push(domain.Event{Type: "search_performed", Subject: fmt.Sprintf("q-%d", i)})
	}
	drainAll(t, b)

	if got := usageSnapData(t, b.Snapshot()).DroppedKeys; got != overflow {
		t.Fatalf("dropped keys = %d, want %d (distinct queries beyond cap)", got, overflow)
	}
}

func TestUsageCollectReportsSourceDownWithNoFreshEvents(t *testing.T) {
	src := usageNewFakeSource(1)
	b := usageNewBucket(src)

	src.setStatus(domain.StatusDown)
	if _, err := b.Collect(context.Background()); err == nil {
		t.Error("Collect returned nil while source down with no events, want an error")
	}

	src.setStatus(domain.StatusUp)
	if _, err := b.Collect(context.Background()); err != nil {
		t.Errorf("Collect while up = %v, want nil", err)
	}
}

func TestUsageConcurrentCollectAndSnapshot(t *testing.T) {
	src := usageNewFakeSource(512)
	b := usageNewBucket(src)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	kinds := []string{"search_performed", "play", "skip", "completed", "misc"}
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			select {
			case src.events <- domain.Event{Type: kinds[i%len(kinds)], Subject: "q", Timestamp: time.Unix(int64(i), 0)}:
			default:
			}
			signals, _ := b.Collect(ctx)
			b.Store(context.Background(), signals)
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			_ = b.Snapshot()
		}
	}()
	wg.Wait()
}

type usagePumpSource struct {
	events  chan domain.Event
	stopped chan struct{}
}

func usageNewPumpSource() *usagePumpSource {
	return &usagePumpSource{events: make(chan domain.Event, 64), stopped: make(chan struct{})}
}

func (p *usagePumpSource) Run(ctx context.Context) error {
	defer close(p.stopped)
	ticker := time.NewTicker(time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			select {
			case p.events <- domain.Event{Type: "play", Subject: "song"}:
			default:
			}
		}
	}
}

func (p *usagePumpSource) Events() <-chan domain.Event { return p.events }
func (p *usagePumpSource) Status() domain.Status       { return domain.StatusUp }

func TestUsageStartKeepsPumpFeedingPastFirstTick(t *testing.T) {
	src := usageNewPumpSource()
	b := usageNewBucket(src)
	appCtx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	b.Start(appCtx)

	firstCtx, firstCancel := context.WithCancel(context.Background())
	first, _ := b.Collect(firstCtx)
	b.Store(context.Background(), first)
	firstCancel()

	seen := len(first)
	deadline := time.After(2 * time.Second)
	for seen < len(first)+256 {
		select {
		case <-deadline:
			t.Fatalf("pump delivered %d events then froze after the first tick's ctx was cancelled — the #1812 regression", seen)
		default:
		}
		s, _ := b.Collect(context.Background())
		b.Store(context.Background(), s)
		seen += len(s)
	}

	cancel()
	select {
	case <-src.stopped:
	case <-time.After(2 * time.Second):
		t.Fatal("pump goroutine did not exit after app ctx cancel — leaked past shutdown")
	}
}

func TestUsageUnconfiguredDegradesNotCrashes(t *testing.T) {
	b := service.NewUsageBucket(service.UsageDeps{Now: clock.Now})

	if snap := b.Snapshot(); snap.State != domain.StateSourceDown {
		t.Errorf("unconfigured state = %q, want source_down", snap.State)
	}
	if _, err := b.Collect(context.Background()); err == nil {
		t.Error("unconfigured Collect returned nil, want the source-down error")
	}
}

func TestFutureTimestampDoesNotFreezeTimeline(t *testing.T) {
	src := usageNewFakeSource(8)
	b := usageNewBucket(src)
	before := clock.Now()

	src.push(domain.Event{Type: "play", Timestamp: before.Add(1000 * time.Hour)})
	usageCollectStore(t, b)
	src.push(domain.Event{Type: "play"})
	usageCollectStore(t, b)
	after := clock.Now()

	now := map[string]bool{before.Format("15:04"): true, after.Format("15:04"): true}
	total := 0
	for _, w := range usageSnapData(t, b.Snapshot()).Timeline {
		if !now[w.Label] {
			t.Errorf("timeline window %q is not the current minute; a future timestamp was not clamped to now", w.Label)
		}
		total += w.Count
	}
	if total != 2 {
		t.Errorf("timeline counted %d events, want 2", total)
	}
}

func TestUsageReconnectingSourceReportsConnectingReason(t *testing.T) {
	cases := []struct {
		status     domain.Status
		wantState  domain.State
		wantReason string
	}{
		{domain.StatusConnecting, domain.StateStale, "connecting"},
		{domain.StatusUp, domain.StateLive, ""},
	}
	for _, tc := range cases {
		t.Run(tc.status.String(), func(t *testing.T) {
			src := usageNewFakeSource(1)
			src.setStatus(tc.status)

			snap := usageNewBucket(src).Snapshot()

			if snap.State != tc.wantState || snap.Reason != tc.wantReason {
				t.Errorf("snapshot state %q reason %q, want %q/%q", snap.State, snap.Reason, tc.wantState, tc.wantReason)
			}
		})
	}
}

const (
	requestsPerMin = "requests_per_min"
	activeUsers    = "active_users"
)

type usageRecordedPoint struct {
	bucket string
	series string
	point  domain.Point
}

type usageRecordingSeries struct {
	mu     sync.Mutex
	points []usageRecordedPoint
}

func (r *usageRecordingSeries) Record(_ context.Context, bucket, series string, p domain.Point) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.points = append(r.points, usageRecordedPoint{bucket: bucket, series: series, point: p})
}

func (r *usageRecordingSeries) Query(context.Context, string, string, time.Time, time.Time) ([]domain.Point, error) {
	return nil, nil
}

func (r *usageRecordingSeries) named(series string) []domain.Point {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []domain.Point
	for _, p := range r.points {
		if p.bucket == "usage" && p.series == series {
			out = append(out, p.point)
		}
	}
	return out
}

func usageBucketWithSeries(src eventSource) (*service.UsageBucket, *usageRecordingSeries) {
	b := usageNewBucket(src)
	series := &usageRecordingSeries{}
	b.UseSeries(series)
	return b, series
}

func TestCollectRecordsRequestsAndUsersOncePerCompletedWindow(t *testing.T) {
	src := usageNewFakeSource(16)
	b, series := usageBucketWithSeries(src)

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	src.push(domain.Event{Type: "search_performed", Timestamp: base, User: "alice", Subject: "jazz"})
	src.push(domain.Event{Type: "play", Timestamp: base.Add(10 * time.Second), User: "bob"})
	src.push(domain.Event{Type: "play", Timestamp: base.Add(20 * time.Second), User: "alice"})
	usageCollectStore(t, b)

	if got := series.named(requestsPerMin); len(got) != 0 {
		t.Fatalf("requests_per_min recorded %d points before the window completed, want 0: %+v", len(got), got)
	}

	src.push(domain.Event{Type: "play", Timestamp: base.Add(90 * time.Second), User: "carol"})
	usageCollectStore(t, b)

	reqPoints := series.named(requestsPerMin)
	if len(reqPoints) != 1 {
		t.Fatalf("requests_per_min recorded %d points, want 1: %+v", len(reqPoints), reqPoints)
	}
	if reqPoints[0].Value != 3 {
		t.Errorf("requests_per_min = %v, want 3", reqPoints[0].Value)
	}
	userPoints := series.named(activeUsers)
	if len(userPoints) != 1 {
		t.Fatalf("active_users recorded %d points, want 1: %+v", len(userPoints), userPoints)
	}
	if userPoints[0].Value != 2 {
		t.Errorf("active_users = %v, want 2 (alice, bob)", userPoints[0].Value)
	}
}

func TestKeySeriesIsRequestsPerMin(t *testing.T) {
	b := usageNewBucket(usageNewFakeSource(1))
	if got := b.KeySeries(); got != requestsPerMin {
		t.Errorf("KeySeries() = %q, want %q", got, requestsPerMin)
	}
}

func TestUsageCollectWithoutSeriesStillCollects(t *testing.T) {
	src := usageNewFakeSource(1)
	b := usageNewBucket(src)
	src.push(domain.Event{Type: "play", Subject: "song"})

	if _, err := b.Collect(context.Background()); err != nil {
		t.Fatalf("Collect with no series wired: %v", err)
	}
}

type usageDroppingSource struct {
	*usageFakeSource
	streamDrops int
}

func (d usageDroppingSource) Dropped() int { return d.streamDrops }

func TestSnapshotDroppedReportsStreamDrops(t *testing.T) {
	const streamDrops = 9
	b := usageNewBucket(usageDroppingSource{usageFakeSource: usageNewFakeSource(1), streamDrops: streamDrops})

	if got := usageSnapData(t, b.Snapshot()).Dropped; got != streamDrops {
		t.Fatalf("snapshot dropped = %d, want %d stream drops", got, streamDrops)
	}
}

func (f *usageFakeSource) Health() (domain.Status, error) { return f.Status(), nil }

func (p *usagePumpSource) Health() (domain.Status, error) { return domain.StatusUp, nil }

func (u *usageFakeSource) Drain() []domain.Event {
	var drained []domain.Event
	for {
		select {
		case item := <-u.events:
			drained = append(drained, item)
		default:
			return drained
		}
	}
}

func (u *usageFakeSource) Dropped() int { return 0 }

func (u *usagePumpSource) Drain() []domain.Event {
	var drained []domain.Event
	for {
		select {
		case item := <-u.events:
			drained = append(drained, item)
		default:
			return drained
		}
	}
}

func (u *usagePumpSource) Dropped() int { return 0 }
