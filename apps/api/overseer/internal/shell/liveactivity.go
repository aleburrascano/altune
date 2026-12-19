package shell

import (
	"altune/api/overseer/internal/core"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

const eventCapacity = 200

var errLiveActivitySourceDown = errors.New("liveactivity: go-api event source unreachable")

type liveActivitySource interface {
	Run(ctx context.Context) error
	Events() <-chan core.Event
	Status() core.Status
	Health() (core.Status, error)
	Drain() []core.Event
	Dropped() int
}

type LiveActivityBucket struct {
	core.Inert
	events core.Store
	src    liveActivitySource
	start  starter
}

type LiveActivityDeps struct {
	Source liveActivitySource
}

func NewLiveActivityBucket(deps LiveActivityDeps) *LiveActivityBucket {
	src := deps.Source
	if src == nil {
		src = liveActivityNewNullSource()
	}
	return &LiveActivityBucket{events: core.NewRingStore(eventCapacity), src: src}
}

func (b *LiveActivityBucket) Meta() core.Meta {
	return core.Meta{ID: "liveactivity", Title: "Live activity"}
}

func (b *LiveActivityBucket) Start(ctx context.Context) {
	b.start.start(ctx, "liveactivity: source pump panicked", func() { _ = b.src.Run(ctx) })
}

func (b *LiveActivityBucket) Collect(ctx context.Context) ([]core.Signal, error) {
	signals := b.drain()
	if len(signals) == 0 && b.src.Status() == core.StatusDown {
		return nil, errLiveActivitySourceDown
	}
	return signals, nil
}

func (b *LiveActivityBucket) drain() []core.Signal {
	var signals []core.Signal
	for _, ev := range b.src.Drain() {
		signals = append(signals, liveActivityToSignal(ev))
	}
	return signals
}

func (b *LiveActivityBucket) Store(ctx context.Context, signals []core.Signal) {
	for _, s := range signals {
		b.events.Add(s)
	}
}

type LiveActivityData struct {
	Events            []core.Signal
	InFlight          int
	InFlightAvailable bool
	Dropped           int
}

func (b *LiveActivityBucket) Snapshot() core.Snapshot {
	events := b.events.Snapshot()
	updated := time.Time{}
	if n := len(events); n > 0 {
		updated = events[n-1].At
	}
	status, failure := core.StreamStatus(b.src)
	return core.Snapshot{
		ID:        b.Meta().ID,
		Title:     b.Meta().Title,
		State:     core.State(status.PanelState()),
		Reason:    status.PanelReason(failure),
		Severity:  core.SeverityOK,
		Headline:  eventsHeadline(len(events)),
		UpdatedAt: updated,
		Data:      LiveActivityData{Events: events, InFlight: 0, InFlightAvailable: false, Dropped: TotalDropped(b.src.Dropped(), b.events.Dropped())},
	}
}

func eventsHeadline(events int) string {
	if events == 0 {
		return "no events yet"
	}
	return fmt.Sprintf("%d events", events)
}

func liveActivityToSignal(ev core.Event) core.Signal {
	return core.Signal{At: ev.Timestamp, Kind: ev.Type, Text: eventText(ev), CorrID: ev.CorrID}
}

func eventText(ev core.Event) string {
	parts := []string{ev.Type}
	if ev.User != "" {
		parts = append(parts, "user="+ev.User)
	}
	if ev.Subject != "" {
		parts = append(parts, ev.Subject)
	}
	return strings.Join(parts, " ")
}

type liveActivityNullSource = NullEventSource

func liveActivityNewNullSource() *liveActivityNullSource {
	return NewNullEventSource(errLiveActivitySourceDown)
}

func (LiveActivityData) IsBucketData() {}
