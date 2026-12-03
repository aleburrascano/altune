package service_test

import (
	"altune/go-api/internal/overseer/internal/domain"
	"altune/go-api/internal/overseer/internal/service"
	"altune/go-api/internal/shared/clock"
	"context"
	"sync"
	"testing"
	"time"
)

func newHeartbeat() *service.HeartbeatBucket {
	return service.NewHeartbeatBucket(service.HeartbeatDeps{Now: clock.Now})
}

func snapshotData(t *testing.T, snap domain.Snapshot) service.HeartbeatData {
	t.Helper()
	var d service.HeartbeatData
	if err := assignData(snap.Data, &d); err != nil {
		t.Fatalf("unmarshal data: %v (%s)", err, snap.Data)
	}
	return d
}

func TestHeartbeatCollectStoreSnapshot(t *testing.T) {
	b := newHeartbeat()

	empty := b.Snapshot()
	if empty.State != domain.StateLive {
		t.Errorf("empty state = %q, want live", empty.State)
	}
	if got := len(snapshotData(t, empty).Ticks); got != 0 {
		t.Errorf("empty ticks = %d, want 0", got)
	}

	for i := 0; i < 3; i++ {
		signals, err := b.Collect(context.Background())
		if err != nil {
			t.Fatalf("Collect: %v", err)
		}
		b.Store(context.Background(), signals)
	}

	if got := len(snapshotData(t, b.Snapshot()).Ticks); got != 3 {
		t.Errorf("ticks = %d, want 3", got)
	}
	if b.Meta().ID != "heartbeat" {
		t.Errorf("Meta.ID = %q, want heartbeat", b.Meta().ID)
	}
}

func TestHeartbeatHeadlineTracksTheTicks(t *testing.T) {
	b := newHeartbeat()

	if snap := b.Snapshot(); snap.Severity != domain.SeverityOK || snap.Headline != "no ticks yet" {
		t.Errorf("empty grade = %q/%q, want ok/no ticks yet", snap.Severity, snap.Headline)
	}

	for i := 0; i < 3; i++ {
		signals, err := b.Collect(context.Background())
		if err != nil {
			t.Fatalf("Collect: %v", err)
		}
		b.Store(context.Background(), signals)
	}

	snap := b.Snapshot()
	if snap.Severity != domain.SeverityOK {
		t.Errorf("severity = %q, want ok", snap.Severity)
	}
	if snap.Headline != "3 ticks" {
		t.Errorf("headline = %q, want 3 ticks", snap.Headline)
	}
}

func TestHeartbeatStaysBounded(t *testing.T) {
	b := newHeartbeat()
	for i := 0; i < 500; i++ {
		signals, _ := b.Collect(context.Background())
		b.Store(context.Background(), signals)
	}
	if got := len(snapshotData(t, b.Snapshot()).Ticks); got != 60 {
		t.Errorf("ticks = %d, want cap 60", got)
	}
}

func TestHeartbeatWithNoClockUsesTheWallClock(t *testing.T) {
	before := clock.Now()
	signals, err := service.NewHeartbeatBucket(service.HeartbeatDeps{Now: clock.Now}).Collect(context.Background())
	if err != nil {
		t.Fatalf("Collect: %v", err)
	}

	if len(signals) != 1 || signals[0].At.Before(before) || signals[0].At.After(clock.Now()) {
		t.Fatalf("signals = %+v, want one tick stamped by the wall clock", signals)
	}
}

func TestRestoredTicksShowInTheSnapshotAndDateIt(t *testing.T) {
	b := newHeartbeat()
	last := time.Date(2026, 9, 1, 12, 0, 30, 0, time.UTC)
	restored := []domain.Signal{{At: last.Add(-30 * time.Second), Kind: "tick", Text: "alive"}, {At: last, Kind: "tick", Text: "alive"}}

	ring := b.Rings()["ticks"]
	if ring == nil {
		t.Fatal("Rings() has no ticks ring")
	}

	ring.Restore(restored)

	snap := b.Snapshot()
	if got := snapshotData(t, snap).Ticks; len(got) != 2 || !got[1].At.Equal(last) {
		t.Fatalf("snapshot ticks = %+v, want the restored %+v", got, restored)
	}
	if !snap.UpdatedAt.Equal(last) {
		t.Fatalf("UpdatedAt = %v, want the newest restored tick %v", snap.UpdatedAt, last)
	}
}

type heartbeatRecordedPoint struct {
	bucket string
	series string
	point  domain.Point
}

type heartbeatRecordingSeries struct {
	mu     sync.Mutex
	points []heartbeatRecordedPoint
}

func (r *heartbeatRecordingSeries) Record(_ context.Context, bucket, series string, p domain.Point) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.points = append(r.points, heartbeatRecordedPoint{bucket: bucket, series: series, point: p})
}

func (r *heartbeatRecordingSeries) Query(context.Context, string, string, time.Time, time.Time) ([]domain.Point, error) {
	return nil, nil
}

func (r *heartbeatRecordingSeries) named(series string) []domain.Point {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []domain.Point
	for _, p := range r.points {
		if p.bucket == "heartbeat" && p.series == series {
			out = append(out, p.point)
		}
	}
	return out
}

func fixedClock(ticks []time.Time) func() time.Time {
	i := 0
	return func() time.Time {
		at := ticks[i]
		if i < len(ticks)-1 {
			i++
		}
		return at
	}
}

func TestCollectRecordsTickGapOncePerTickAfterTheFirst(t *testing.T) {
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	b := service.NewHeartbeatBucket(service.HeartbeatDeps{Now: fixedClock([]time.Time{base, base.Add(5 * time.Second), base.Add(9 * time.Second)})})
	series := &heartbeatRecordingSeries{}
	b.UseSeries(series)

	for i := 0; i < 3; i++ {
		signals, err := b.Collect(context.Background())
		if err != nil {
			t.Fatalf("Collect: %v", err)
		}
		b.Store(context.Background(), signals)
	}

	got := series.named("tick_gap_ms")
	if len(got) != 2 {
		t.Fatalf("tick_gap_ms recorded %d points, want 2 (skip the first tick): %+v", len(got), got)
	}
	if got[0].Value != 5000 {
		t.Errorf("first gap = %v, want 5000ms", got[0].Value)
	}
	if got[1].Value != 4000 {
		t.Errorf("second gap = %v, want 4000ms", got[1].Value)
	}
}

func TestKeySeriesIsTickGapMS(t *testing.T) {
	b := newHeartbeat()
	if got := b.KeySeries(); got != "tick_gap_ms" {
		t.Errorf("KeySeries() = %q, want tick_gap_ms", got)
	}
}

func TestHeartbeatCollectWithoutSeriesStillCollects(t *testing.T) {
	b := newHeartbeat()
	if _, err := b.Collect(context.Background()); err != nil {
		t.Fatalf("Collect with no series wired: %v", err)
	}
}
