package shell

import (
	"altune/api/overseer/internal/core"
	"altune/api/shared/clock"
	"context"
	"fmt"
	"time"
)

const capacity = 60

const (
	heartbeatBucketID = "heartbeat"
	seriesTickGap     = "tick_gap_ms"
)

type HeartbeatBucket struct {
	core.Inert
	store    *core.RingStore
	now      clock.Func
	series   core.Series
	lastTick time.Time
	haveLast bool
}

type HeartbeatDeps struct {
	Now clock.Func
}

func NewHeartbeatBucket(deps HeartbeatDeps) *HeartbeatBucket {
	return &HeartbeatBucket{store: core.NewRingStore(capacity), now: deps.Now, series: core.DiscardSeries{}}
}

func (b *HeartbeatBucket) Meta() core.Meta {
	return core.Meta{ID: heartbeatBucketID, Title: "Heartbeat"}
}

func (b *HeartbeatBucket) UseSeries(s core.Series) {
	b.series = s
}

func (b *HeartbeatBucket) KeySeries() string {
	return seriesTickGap
}

func (b *HeartbeatBucket) Rings() map[string]*core.RingStore {
	return map[string]*core.RingStore{"ticks": b.store}
}

func (b *HeartbeatBucket) Collect(ctx context.Context) ([]core.Signal, error) {
	now := b.now()
	b.recordGap(ctx, now)
	return []core.Signal{{
		At:   now,
		Kind: "tick",
		Text: "alive at " + now.UTC().Format(time.RFC3339),
	}}, nil
}

func (b *HeartbeatBucket) recordGap(ctx context.Context, now time.Time) {
	if b.haveLast {
		gap := now.Sub(b.lastTick)
		b.series.Record(ctx, heartbeatBucketID, seriesTickGap, core.Point{At: now.UTC(), Value: float64(gap.Microseconds()) / 1000})
	}
	b.lastTick = now
	b.haveLast = true
}

func (b *HeartbeatBucket) Store(ctx context.Context, signals []core.Signal) {
	for _, s := range signals {
		b.store.Add(s)
	}
}

type HeartbeatData struct {
	Ticks []core.Signal
}

func (b *HeartbeatBucket) Snapshot() core.Snapshot {
	ticks := b.store.Snapshot()
	updated := time.Time{}
	if n := len(ticks); n > 0 {
		updated = ticks[n-1].At
	}
	return core.Snapshot{
		ID:        b.Meta().ID,
		Title:     b.Meta().Title,
		State:     core.StateLive,
		Severity:  core.SeverityOK,
		Headline:  ticksHeadline(len(ticks)),
		UpdatedAt: updated,
		Data:      HeartbeatData{Ticks: ticks},
	}
}

func ticksHeadline(ticks int) string {
	if ticks == 0 {
		return "no ticks yet"
	}
	return fmt.Sprintf("%d ticks", ticks)
}

func (HeartbeatData) IsBucketData() {}
