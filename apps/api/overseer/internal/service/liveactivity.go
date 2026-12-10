package service

import (
	"altune/api/overseer/internal/domain"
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
	Events() <-chan domain.Event
	Status() domain.Status
	Health() (domain.Status, error)
	Drain() []domain.Event
	Dropped() int
}

type LiveActivityBucket struct {
	domain.Inert
	events domain.Store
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
	return &LiveActivityBucket{events: domain.NewRingStore(eventCapacity), src: src}
}

func (b *LiveActivityBucket) Meta() domain.Meta {
	return domain.Meta{ID: "liveactivity", Title: "Live activity"}
}

func (b *LiveActivityBucket) Start(ctx context.Context) {
	b.start.start(ctx, "liveactivity: source pump panicked", func() { _ = b.src.Run(ctx) })
}

func (b *LiveActivityBucket) Collect(ctx context.Context) ([]domain.Signal, error) {
	signals := b.drain()
	if len(signals) == 0 && b.src.Status() == domain.StatusDown {
		return nil, errLiveActivitySourceDown
	}
	return signals, nil
}

func (b *LiveActivityBucket) drain() []domain.Signal {
	var signals []domain.Signal
	for _, ev := range b.src.Drain() {
		signals = append(signals, liveActivityToSignal(ev))
	}
	return signals
}

func (b *LiveActivityBucket) Store(ctx context.Context, signals []domain.Signal) {
	for _, s := range signals {
		b.events.Add(s)
	}
}

type LiveActivityData struct {
	Events            []domain.Signal
	InFlight          int
	InFlightAvailable bool
	Dropped           int
}

func (b *LiveActivityBucket) Snapshot() domain.Snapshot {
	events := b.events.Snapshot()
	updated := time.Time{}
	if n := len(events); n > 0 {
		updated = events[n-1].At
	}
	status, failure := domain.StreamStatus(b.src)
	return domain.Snapshot{
		ID:        b.Meta().ID,
		Title:     b.Meta().Title,
		State:     domain.State(status.PanelState()),
		Reason:    status.PanelReason(failure),
		Severity:  domain.SeverityOK,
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

func liveActivityToSignal(ev domain.Event) domain.Signal {
	return domain.Signal{At: ev.Timestamp, Kind: ev.Type, Text: eventText(ev), CorrID: ev.CorrID}
}

func eventText(ev domain.Event) string {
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
