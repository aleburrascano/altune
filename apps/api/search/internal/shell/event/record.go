package event

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/correlation"
	"altune/api/shared/ids"
	"context"
	"time"
)

type Recorder struct {
	store    ports.EventStore
	activity ports.ActivityFeed
	now      clock.Func
}

func NewRecorder(store ports.EventStore, activity ports.ActivityFeed, now clock.Func) (*Recorder, error) {
	return &Recorder{store: store, activity: activity, now: now}, nil
}

type NoopActivityFeed struct{}

func (NoopActivityFeed) EmitActivity(string) {}

type Input struct {
	Type             core.InteractionType
	SearchId         core.SearchID
	EventId          core.EventID
	CorrelationId    correlation.ID
	ClientOccurredAt time.Time
	Platform         string
	AppVersion       string
	Payload          core.EventPayload
}

func (s *Recorder) Record(context.Context, ids.UserId, Input) error {
	return nil
}

func (s *Recorder) RecordAnonymousAuthFailure(context.Context, string, string) error {
	return nil
}
