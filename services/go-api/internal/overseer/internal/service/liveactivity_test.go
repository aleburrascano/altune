package service_test

import (
	"altune/go-api/internal/overseer/internal/domain"
	"altune/go-api/internal/overseer/internal/service"
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type liveActivityFakeSource struct {
	events chan domain.Event
	status atomic.Int32
}

func liveActivityNewFakeSource(buf int) *liveActivityFakeSource {
	f := &liveActivityFakeSource{events: make(chan domain.Event, buf)}
	f.status.Store(int32(domain.StatusUp))
	return f
}

func (f *liveActivityFakeSource) Run(ctx context.Context) error { <-ctx.Done(); return ctx.Err() }
func (f *liveActivityFakeSource) Events() <-chan domain.Event   { return f.events }
func (f *liveActivityFakeSource) Status() domain.Status         { return domain.Status(f.status.Load()) }
func (f *liveActivityFakeSource) setStatus(s domain.Status)     { f.status.Store(int32(s)) }
func (f *liveActivityFakeSource) push(ev domain.Event)          { f.events <- ev }

const eventCapacity = 200

func liveActivityCollectStore(t *testing.T, b *service.LiveActivityBucket) {
	t.Helper()
	signals, err := b.Collect(context.Background())
	if err != nil {
		t.Fatalf("Collect: %v", err)
	}
	b.Store(context.Background(), signals)
}

func liveActivitySnapData(t *testing.T, snap domain.Snapshot) service.LiveActivityData {
	t.Helper()
	var d service.LiveActivityData
	if err := assignData(snap.Data, &d); err != nil {
		t.Fatalf("unmarshal data: %v (%s)", err, snap.Data)
	}
	return d
}

func TestCollectStoreSnapshotLiveFeed(t *testing.T) {
	src := liveActivityNewFakeSource(8)
	b := service.NewLiveActivityBucket(service.LiveActivityDeps{Source: src})

	empty := b.Snapshot()
	if empty.State != domain.StateLive {
		t.Errorf("empty state = %q, want live", empty.State)
	}
	if got := len(liveActivitySnapData(t, empty).Events); got != 0 {
		t.Errorf("empty events = %d, want 0", got)
	}

	when := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	src.push(domain.Event{Type: "track.played", Timestamp: when, User: "u1", Subject: "song a"})
	src.push(domain.Event{Type: "search.performed", Subject: "<script>jazz"})
	liveActivityCollectStore(t, b)

	snap := b.Snapshot()
	if snap.State != domain.StateLive {
		t.Errorf("state = %q, want live", snap.State)
	}
	d := liveActivitySnapData(t, snap)
	if len(d.Events) != 2 {
		t.Fatalf("events = %d, want 2", len(d.Events))
	}
	if d.InFlightAvailable {
		t.Error("inFlightAvailable = true, want false (no go-api in-flight read yet)")
	}
	if d.Events[1].Text != "search.performed <script>jazz" {
		t.Errorf("event text = %q, want raw unescaped subject", d.Events[1].Text)
	}
	if b.Meta().ID != "liveactivity" {
		t.Errorf("Meta.ID = %q, want liveactivity", b.Meta().ID)
	}
}

func TestEventCorrelationIDPropagatesToSignal(t *testing.T) {
	src := liveActivityNewFakeSource(4)
	b := service.NewLiveActivityBucket(service.LiveActivityDeps{Source: src})

	src.push(domain.Event{Type: "track.played", Subject: "song a", CorrID: "a1b2c3d4"})
	liveActivityCollectStore(t, b)

	d := liveActivitySnapData(t, b.Snapshot())
	if len(d.Events) != 1 {
		t.Fatalf("events = %d, want 1", len(d.Events))
	}
	if d.Events[0].CorrID != "a1b2c3d4" {
		t.Fatalf("signal CorrID = %q, want a1b2c3d4", d.Events[0].CorrID)
	}
}

func TestLiveActivityDegradesToSourceDownWhenSourceDown(t *testing.T) {
	src := liveActivityNewFakeSource(8)
	b := service.NewLiveActivityBucket(service.LiveActivityDeps{Source: src})
	src.push(domain.Event{Type: "track.played", Subject: "last known song"})
	liveActivityCollectStore(t, b)

	if snap := b.Snapshot(); snap.State != domain.StateLive {
		t.Fatalf("pre-drop state = %q, want live", snap.State)
	}

	src.setStatus(domain.StatusDown)

	snap := b.Snapshot()
	if snap.State != domain.StateSourceDown {
		t.Errorf("post-drop state = %q, want source_down", snap.State)
	}
	d := liveActivitySnapData(t, snap)
	if len(d.Events) != 1 || d.Events[0].Text != "track.played last known song" {
		t.Errorf("post-drop lost last-known feed: %+v", d.Events)
	}
}

func TestLiveActivityHeadlineSurvivesTheSourceGoingDown(t *testing.T) {
	src := liveActivityNewFakeSource(8)
	b := service.NewLiveActivityBucket(service.LiveActivityDeps{Source: src})
	src.push(domain.Event{Type: "track.played", Subject: "last known song"})
	liveActivityCollectStore(t, b)
	if got := b.Snapshot().Headline; got != "1 events" {
		t.Fatalf("live headline = %q, want the feed depth", got)
	}

	src.setStatus(domain.StatusDown)
	snap := b.Snapshot()

	if snap.State != domain.StateSourceDown {
		t.Fatalf("state = %q, want source_down", snap.State)
	}
	if snap.Severity != domain.SeverityOK {
		t.Errorf("severity = %q, want ok — a dropped stream is freshness, not health", snap.Severity)
	}
	if snap.Headline != "1 events" {
		t.Errorf("headline = %q, want the last-known feed depth", snap.Headline)
	}
}

func TestConnectingIsStale(t *testing.T) {
	src := liveActivityNewFakeSource(1)
	src.setStatus(domain.StatusConnecting)
	b := service.NewLiveActivityBucket(service.LiveActivityDeps{Source: src})
	if snap := b.Snapshot(); snap.State != domain.StateStale {
		t.Errorf("connecting state = %q, want stale", snap.State)
	}
}

func TestLiveActivityCollectReportsSourceDownWithNoFreshEvents(t *testing.T) {
	src := liveActivityNewFakeSource(1)
	b := service.NewLiveActivityBucket(service.LiveActivityDeps{Source: src})

	src.setStatus(domain.StatusDown)
	if _, err := b.Collect(context.Background()); err == nil {
		t.Error("Collect returned nil while source down with no events, want an error")
	}

	src.setStatus(domain.StatusUp)
	if _, err := b.Collect(context.Background()); err != nil {
		t.Errorf("Collect while up = %v, want nil", err)
	}
}

func TestLiveActivityStaysBoundedUnderLoad(t *testing.T) {
	src := liveActivityNewFakeSource(4 * eventCapacity)
	b := service.NewLiveActivityBucket(service.LiveActivityDeps{Source: src})
	for i := 0; i < 4*eventCapacity; i++ {
		src.push(domain.Event{Type: "flood", Subject: "e"})
	}
	for len(liveActivitySnapData(t, b.Snapshot()).Events) < eventCapacity {
		liveActivityCollectStore(t, b)
	}
	liveActivityCollectStore(t, b)

	if got := len(liveActivitySnapData(t, b.Snapshot()).Events); got != eventCapacity {
		t.Errorf("snapshot feed = %d, want capped at %d", got, eventCapacity)
	}
}

func TestLiveActivitySnapshotSurfacesDroppedCount(t *testing.T) {
	const overflow = 30
	src := liveActivityNewFakeSource(eventCapacity + overflow)
	b := service.NewLiveActivityBucket(service.LiveActivityDeps{Source: src})
	for i := 0; i < eventCapacity+overflow; i++ {
		src.push(domain.Event{Type: "flood", Subject: "e"})
	}
	liveActivityCollectStore(t, b)

	if got := liveActivitySnapData(t, b.Snapshot()).Dropped; got != overflow {
		t.Fatalf("snapshot dropped = %d, want %d (events beyond cap)", got, overflow)
	}
}

func TestLiveActivityConcurrentCollectAndSnapshot(t *testing.T) {
	src := liveActivityNewFakeSource(256)
	b := service.NewLiveActivityBucket(service.LiveActivityDeps{Source: src})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 500; i++ {
			select {
			case src.events <- domain.Event{Type: "e", Subject: "x"}:
			default:
			}
			signals, _ := b.Collect(ctx)
			b.Store(ctx, signals)
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 500; i++ {
			_ = b.Snapshot()
		}
	}()
	wg.Wait()
}

type liveActivityPumpSource struct {
	events  chan domain.Event
	stopped chan struct{}
}

func liveActivityNewPumpSource() *liveActivityPumpSource {
	return &liveActivityPumpSource{events: make(chan domain.Event, 64), stopped: make(chan struct{})}
}

func (p *liveActivityPumpSource) Run(ctx context.Context) error {
	defer close(p.stopped)
	ticker := time.NewTicker(time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			select {
			case p.events <- domain.Event{Type: "tick", Subject: "e"}:
			default:
			}
		}
	}
}

func (p *liveActivityPumpSource) Events() <-chan domain.Event { return p.events }
func (p *liveActivityPumpSource) Status() domain.Status       { return domain.StatusUp }

type pumpedBucket interface {
	Start(ctx context.Context)
	Collect(ctx context.Context) ([]domain.Signal, error)
	Store(ctx context.Context, signals []domain.Signal)
}

func requirePumpKeepsFeedingPastFirstTick(t *testing.T, b pumpedBucket, stopped <-chan struct{}, capacity int, noun string) {
	t.Helper()
	appCtx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)

	b.Start(appCtx)

	firstCtx, firstCancel := context.WithCancel(t.Context())
	first, _ := b.Collect(firstCtx)
	b.Store(t.Context(), first)
	firstCancel()

	seen := len(first)
	deadline := time.After(2 * time.Second)
	for seen < len(first)+capacity {
		select {
		case <-deadline:
			t.Fatalf("pump delivered %d %s then froze after the first tick's ctx was cancelled — the #1812 regression", seen, noun)
		default:
		}
		s, _ := b.Collect(t.Context())
		b.Store(t.Context(), s)
		seen += len(s)
	}

	cancel()
	select {
	case <-stopped:
	case <-time.After(2 * time.Second):
		t.Fatal("pump goroutine did not exit after app ctx cancel — leaked past shutdown")
	}
}

func TestLiveActivityStartKeepsPumpFeedingPastFirstTick(t *testing.T) {
	src := liveActivityNewPumpSource()
	b := service.NewLiveActivityBucket(service.LiveActivityDeps{Source: src})
	requirePumpKeepsFeedingPastFirstTick(t, b, src.stopped, eventCapacity, "events")
}

func TestLiveActivityUnconfiguredDegradesNotCrashes(t *testing.T) {
	b := service.NewLiveActivityBucket(service.LiveActivityDeps{})
	if _, err := b.Collect(context.Background()); err == nil {
		t.Error("unconfigured Collect = nil, want the source-down error")
	}
	if snap := b.Snapshot(); snap.State != domain.StateSourceDown {
		t.Errorf("unconfigured state = %q, want source_down", snap.State)
	}
}

func TestLiveActivityReconnectingSourceReportsConnectingReason(t *testing.T) {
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
			src := liveActivityNewFakeSource(1)
			src.setStatus(tc.status)

			snap := service.NewLiveActivityBucket(service.LiveActivityDeps{Source: src}).Snapshot()

			if snap.State != tc.wantState || snap.Reason != tc.wantReason {
				t.Errorf("snapshot state %q reason %q, want %q/%q", snap.State, snap.Reason, tc.wantState, tc.wantReason)
			}
		})
	}
}

type liveActivityDroppingSource struct {
	*liveActivityFakeSource
	streamDrops int
}

func (d liveActivityDroppingSource) Dropped() int { return d.streamDrops }

func TestLiveActivitySnapshotDroppedCountsStreamDropsWithRingEvictions(t *testing.T) {
	const ringOverflow, streamDrops = 5, 7
	src := liveActivityDroppingSource{liveActivityFakeSource: liveActivityNewFakeSource(eventCapacity + ringOverflow), streamDrops: streamDrops}
	b := service.NewLiveActivityBucket(service.LiveActivityDeps{Source: src})
	for range eventCapacity + ringOverflow {
		src.push(domain.Event{Type: "track.played"})
	}
	liveActivityCollectStore(t, b)

	if got := liveActivitySnapData(t, b.Snapshot()).Dropped; got != ringOverflow+streamDrops {
		t.Fatalf("snapshot dropped = %d, want %d ring evictions + %d stream drops", got, ringOverflow, streamDrops)
	}
}

func (f *liveActivityFakeSource) Health() (domain.Status, error) { return f.Status(), nil }

func (p *liveActivityPumpSource) Health() (domain.Status, error) { return domain.StatusUp, nil }

func (l *liveActivityFakeSource) Drain() []domain.Event {
	var drained []domain.Event
	for {
		select {
		case item := <-l.events:
			drained = append(drained, item)
		default:
			return drained
		}
	}
}

func (l *liveActivityFakeSource) Dropped() int { return 0 }

func (l *liveActivityPumpSource) Drain() []domain.Event {
	var drained []domain.Event
	for {
		select {
		case item := <-l.events:
			drained = append(drained, item)
		default:
			return drained
		}
	}
}

func (l *liveActivityPumpSource) Dropped() int { return 0 }
