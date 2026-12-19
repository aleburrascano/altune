package shell

import (
	"altune/api/overseer/internal/core"
	"altune/api/shared/clock"
	"context"
	"errors"
	"fmt"
	"time"
)

const (
	usageBucketID        = "usage"
	seriesRequestsPerMin = "requests_per_min"
	seriesActiveUsers    = "active_users"
)

var errUsageSourceDown = errors.New("usage: go-api event source unreachable")

type usageSource interface {
	Run(ctx context.Context) error
	Events() <-chan core.Event
	Status() core.Status
	Health() (core.Status, error)
	Drain() []core.Event
	Dropped() int
}

type UsageBucket struct {
	now clock.Func
	core.Inert
	roll   *aggregator
	src    usageSource
	start  starter
	series core.Series
	window *activityWindow
}

type UsageDeps struct {
	Source usageSource
	Now    clock.Func
}

func NewUsageBucket(deps UsageDeps) *UsageBucket {
	src := deps.Source
	if src == nil {
		src = usageNewNullSource()
	}
	return &UsageBucket{
		roll:   newAggregator(),
		src:    src,
		series: core.DiscardSeries{},
		window: newActivityWindow(timelineWindow),
		now:    deps.Now,
	}
}

func (b *UsageBucket) Meta() core.Meta {
	return core.Meta{ID: usageBucketID, Title: "Usage"}
}

func (b *UsageBucket) UseSeries(s core.Series) {
	b.series = s
}

func (b *UsageBucket) KeySeries() string {
	return seriesRequestsPerMin
}

func (b *UsageBucket) Start(ctx context.Context) {
	b.start.start(ctx, "usage: source pump panicked", func() { _ = b.src.Run(ctx) })
}

func (b *UsageBucket) Collect(ctx context.Context) ([]core.Signal, error) {
	signals := b.drain(ctx)
	if len(signals) == 0 && b.src.Status() == core.StatusDown {
		return nil, errUsageSourceDown
	}
	return signals, nil
}

func (b *UsageBucket) drain(ctx context.Context) []core.Signal {
	var signals []core.Signal
	for _, ev := range b.src.Drain() {
		sig := usageToSignal(ev, b.now)
		signals = append(signals, sig)
		b.recordWindow(ctx, sig.At, ev.User)
	}
	return signals
}

func (b *UsageBucket) recordWindow(ctx context.Context, at time.Time, user string) {
	totals, ok := b.window.add(at, user)
	if !ok {
		return
	}
	b.series.Record(ctx, usageBucketID, seriesRequestsPerMin, core.Point{At: totals.at, Value: float64(totals.requests)})
	b.series.Record(ctx, usageBucketID, seriesActiveUsers, core.Point{At: totals.at, Value: float64(totals.users)})
}

func (b *UsageBucket) Store(ctx context.Context, signals []core.Signal) {
	for _, s := range signals {
		b.roll.ingest(ctx, s)
	}
}

type UsageData struct {
	Searches    []Count
	Plays       []Count
	Timeline    []Count
	DroppedKeys int
	Dropped     int
}

type Count struct {
	Label string
	Count int
}

func (b *UsageBucket) Snapshot() core.Snapshot {
	v := b.roll.snapshot()
	searches, plays := counts(v.searches), counts(v.plays)
	status, failure := core.StreamStatus(b.src)
	return core.Snapshot{
		ID:        b.Meta().ID,
		Title:     b.Meta().Title,
		State:     core.State(status.PanelState()),
		Reason:    status.PanelReason(failure),
		Severity:  core.SeverityOK,
		Headline:  usageHeadline(searches, plays),
		UpdatedAt: b.now.UTC(),
		Data: UsageData{
			Searches:    searches,
			Plays:       plays,
			Timeline:    counts(v.timeline),
			DroppedKeys: v.droppedKeys,
			Dropped:     TotalDropped(b.src.Dropped(), 0),
		},
	}
}

func usageHeadline(searches, plays []Count) string {
	searched, played := totalCount(searches), totalCount(plays)
	if searched+played == 0 {
		return "no usage recorded yet"
	}
	return fmt.Sprintf("%d searches · %d plays", searched, played)
}

func totalCount(rows []Count) int {
	total := 0
	for _, row := range rows {
		total += row.Count
	}
	return total
}

func counts(entries []entry) []Count {
	out := make([]Count, 0, len(entries))
	for _, e := range entries {
		out = append(out, Count{Label: e.Key, Count: e.Count})
	}
	return out
}

func usageToSignal(ev core.Event, clk clock.Func) core.Signal {
	at := ev.Timestamp
	now := clk()
	if at.IsZero() || at.After(now) {
		at = now
	}
	return core.Signal{At: at, Kind: ev.Type, Text: ev.Subject}
}

type usageNullSource = NullEventSource

func usageNewNullSource() *usageNullSource { return NewNullEventSource(errUsageSourceDown) }

func (UsageData) IsBucketData() {}
