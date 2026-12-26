package event

import (
	"altune/api/search/internal/core"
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
		return nil, core.ErrActivityCollaboratorRequired
	}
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

func (s *Recorder) Record(ctx context.Context, userId ids.UserId, input Input) error {
	if input.Type == core.InteractionTypeUnknown {
		return errUnknownType
	}
	if err := event.Check(input.Type, input.EventId, input.Payload); err != nil {
		return fmt.Errorf("%w", err)
	}
	stored := core.InteractionEvent{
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
	payload, err := core.NewEventPayload(
		core.Field("reason", reason),
		core.Field("app_version", appVersion),
	)
	if err != nil {
		return fmt.Errorf("record anonymous auth failure: %w", err)
	}
	stored := core.InteractionEvent{
		OccurredAt: s.now().UTC(),
		UserId:     ids.AnonymousUserId(),
		Type:       core.InteractionTypeAuthFailed,
		Payload:    payload,
	}
	if err := s.store.Append(ctx, stored); err != nil {
		return fmt.Errorf("record anonymous auth failure: %w", err)
	}
	s.activity.EmitActivity(core.InteractionTypeAuthFailed.String())
	return nil
}
