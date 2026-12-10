package service

import (
	"altune/api/overseer/internal/domain"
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
	domain.Inert
	store    *domain.RingStore
	now      clock.Func
	series   domain.Series
	lastTick time.Time
	haveLast bool
}

type HeartbeatDeps struct {
	Now clock.Func
}

func NewHeartbeatBucket(deps HeartbeatDeps) *HeartbeatBucket {
	return &HeartbeatBucket{store: domain.NewRingStore(capacity), now: deps.Now, series: domain.DiscardSeries{}}
}

func (b *HeartbeatBucket) Meta() domain.Meta {
	return domain.Meta{ID: heartbeatBucketID, Title: "Heartbeat"}
}

func (b *HeartbeatBucket) UseSeries(s domain.Series) {
	b.series = s
}

func (b *HeartbeatBucket) KeySeries() string {
	return seriesTickGap
}

func (b *HeartbeatBucket) Rings() map[string]*domain.RingStore {
	return map[string]*domain.RingStore{"ticks": b.store}
}

func (b *HeartbeatBucket) Collect(ctx context.Context) ([]domain.Signal, error) {
	now := b.now()
	b.recordGap(ctx, now)
	return []domain.Signal{{
		At:   now,
		Kind: "tick",
		Text: "alive at " + now.UTC().Format(time.RFC3339),
	}}, nil
}

func (b *HeartbeatBucket) recordGap(ctx context.Context, now time.Time) {
	if b.haveLast {
		gap := now.Sub(b.lastTick)
		b.series.Record(ctx, heartbeatBucketID, seriesTickGap, domain.Point{At: now.UTC(), Value: float64(gap.Microseconds()) / 1000})
	}
	b.lastTick = now
	b.haveLast = true
}

func (b *HeartbeatBucket) Store(ctx context.Context, signals []domain.Signal) {
	for _, s := range signals {
		b.store.Add(s)
	}
}

type HeartbeatData struct {
	Ticks []domain.Signal
}

func (b *HeartbeatBucket) Snapshot() domain.Snapshot {
	ticks := b.store.Snapshot()
	updated := time.Time{}
	if n := len(ticks); n > 0 {
		updated = ticks[n-1].At
	}
	return domain.Snapshot{
		ID:        b.Meta().ID,
		Title:     b.Meta().Title,
		State:     domain.StateLive,
		Severity:  domain.SeverityOK,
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
