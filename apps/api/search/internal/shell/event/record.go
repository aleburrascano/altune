package event

import (
	"altune/api/search/internal/core/event"
	"altune/api/search/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/correlation"
	"altune/api/shared/ids"
	"context"
	"errors"
	"fmt"
	"time"
)

var errUnknownType = errors.New("record event: unknown event type")

type Recorder struct {
	store    ports.EventStore
	activity ports.ActivityFeed
	now      clock.Func
}

func NewRecorder(store ports.EventStore, activity ports.ActivityFeed, now clock.Func) (*Recorder, error) {
	if store == nil || activity == nil || now == nil {
		return nil, ErrActivityCollaboratorRequired
	}
	return &Recorder{store: store, activity: activity, now: now}, nil
}

type NoopActivityFeed struct{}

func (NoopActivityFeed) EmitActivity(string) {}

type Input struct {
	Type             event.InteractionType
	SearchId         event.SearchID
	EventId          event.EventID
	CorrelationId    correlation.ID
	ClientOccurredAt time.Time
	Platform         string
	AppVersion       string
	Payload          event.EventPayload
}

func (s *Recorder) Record(ctx context.Context, userId ids.UserId, input Input) error {
	if input.Type == event.InteractionTypeUnknown {
		return errUnknownType
	}
	if err := event.Check(input.Type, input.EventId, input.Payload); err != nil {
		return fmt.Errorf("%w", err)
	}
	stored := event.InteractionEvent{
		OccurredAt:       s.now().UTC(),
		UserId:           userId,
		Type:             input.Type,
		SearchId:         input.SearchId,
		EventId:          input.EventId,
		CorrelationId:    input.CorrelationId,
		ClientOccurredAt: input.ClientOccurredAt,
		Platform:         input.Platform,
		AppVersion:       input.AppVersion,
		Payload:          input.Payload,
	}
	if err := s.store.Append(ctx, stored); err != nil {
		return fmt.Errorf("record event: %w", err)
	}
	s.activity.EmitActivity(input.Type.String())
	return nil
}

func (s *Recorder) RecordAnonymousAuthFailure(ctx context.Context, reason, appVersion string) error {
	payload, err := event.NewEventPayload(
		event.Field("reason", reason),
		event.Field("app_version", appVersion),
	)
	if err != nil {
		return fmt.Errorf("record anonymous auth failure: %w", err)
	}
	stored := event.InteractionEvent{
		OccurredAt: s.now().UTC(),
		UserId:     ids.AnonymousUserId(),
		Type:       event.InteractionTypeAuthFailed,
		Payload:    payload,
	}
	if err := s.store.Append(ctx, stored); err != nil {
		return fmt.Errorf("record anonymous auth failure: %w", err)
	}
	s.activity.EmitActivity(event.InteractionTypeAuthFailed.String())
	return nil
}

var ErrActivityCollaboratorRequired = errors.New("record event service needs its event store, activity feed and clock, pass the noop feed to switch the feed off")
