package shell

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/correlation"
	"altune/api/shared/eventfields"
	"altune/api/shared/ids"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"
	"unicode/utf8"
)

type RecordEventService struct {
	eventStore ports.EventStore
	activity   ports.ActivityFeed
	now        clock.Func
}

func NewRecordEventService(eventStore ports.EventStore, activity ports.ActivityFeed, now clock.Func) (*RecordEventService, error) {
	if eventStore == nil || activity == nil || now == nil {
		return nil, core.ErrActivityCollaboratorRequired
	}
	return &RecordEventService{eventStore: eventStore, activity: activity, now: now}, nil
}

type NoopActivityFeed struct{}

func (NoopActivityFeed) EmitActivity(string) {}

type RecordEventInput struct {
	Type             core.InteractionType
	SearchId         core.SearchID
	EventId          core.EventID
	CorrelationId    correlation.ID
	ClientOccurredAt time.Time
	Platform         string
	AppVersion       string
	Payload          core.EventPayload
}

const (
	maxPayloadBytes = 8 << 10
	maxPayloadKeys  = 32
)

func validatePayloadBounds(payload core.EventPayload) error {
	if len(payload) > maxPayloadKeys {
		return core.NewInvalidEventError(fmt.Sprintf("payload must hold at most %d keys", maxPayloadKeys))
	}
	if !payloadStringsAreStorable(payload) {
		return core.NewInvalidEventError("payload strings must be valid UTF-8 without NUL")
	}
	return validatePayloadSize(payload)
}

func payloadStringsAreStorable(payload core.EventPayload) bool {
	for key, raw := range payload {
		if !core.IsStorableText(key) || !jsonStringsAreStorable(raw) {
			return false
		}
	}
	return true
}

func jsonStringsAreStorable(raw json.RawMessage) bool {
	if !utf8.Valid(raw) {
		return false
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	for {
		tok, err := dec.Token()
		if err != nil {
			return errors.Is(err, io.EOF)
		}
		if s, isString := tok.(string); isString && !core.IsStorableText(s) {
			return false
		}
	}
}

func validatePayloadSize(payload core.EventPayload) error {
	stored, err := json.Marshal(payload)
	if err != nil {
		return core.NewInvalidEventError("payload must be JSON-serializable")
	}
	if len(stored) > maxPayloadBytes {
		return core.NewInvalidEventError(fmt.Sprintf("payload must serialize to at most %d bytes", maxPayloadBytes))
	}
	return nil
}

func validatePayloadTypes(payload core.EventPayload) error {
	for _, key := range [...]string{core.PayloadKeyDwellMs, core.PayloadKeyTailNoiseTop5} {
		if !payloadHas[float64](payload, key) {
			return core.NewInvalidEventError(fmt.Sprintf("payload.%s must be a number", key))
		}
	}
	if !payloadHas[bool](payload, core.PayloadKeyZeroResult) {
		return core.NewInvalidEventError(fmt.Sprintf("payload.%s must be a boolean", core.PayloadKeyZeroResult))
	}
	for _, key := range [...]string{core.PayloadKeyResultSignature, core.PayloadKeySessionId} {
		if !payloadHas[string](payload, key) {
			return core.NewInvalidEventError(fmt.Sprintf("payload.%s must be a string", key))
		}
	}
	return nil
}

func payloadHas[T float64 | bool | string](payload core.EventPayload, key string) bool {
	raw, present := payload[key]
	if !present {
		return true
	}
	if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return false
	}
	var value T
	return json.Unmarshal(raw, &value) == nil
}

func validateEventID(t core.InteractionType, eventID core.EventID) error {
	if eventID == "" {
		return core.NewInvalidEventError(fmt.Sprintf("event_id is required for %q events", t))
	}
	if id, err := ids.ParseEntityId(string(eventID)); err != nil || id.IsZero() {
		return core.NewInvalidEventError("event_id must be a non-nil UUID")
	}
	return nil
}

func (s *RecordEventService) RecordAnonymousAuthFailure(ctx context.Context, reason, appVersion string) error {
	payload, err := core.NewEventPayload(
		core.Field("reason", reason),
		core.Field("app_version", appVersion),
	)
	if err != nil {
		return fmt.Errorf("record anonymous auth failure: %w", err)
	}
	event := core.InteractionEvent{
		OccurredAt: s.now().UTC(),
		UserId:     ids.AnonymousUserId(),
		Type:       core.InteractionTypeAuthFailed,
		Payload:    payload,
	}
	if err := s.eventStore.Append(ctx, event); err != nil {
		return fmt.Errorf("record anonymous auth failure: %w", err)
	}
	s.activity.EmitActivity(core.InteractionTypeAuthFailed.String())
	return nil
}

func (s *RecordEventService) Execute(ctx context.Context, userId ids.UserId, input RecordEventInput) error {
	if input.Type == core.InteractionTypeUnknown {
		return fmt.Errorf("record event: unknown event type")
	}
	if !input.Type.ClientSubmittable() {
		return core.NewInvalidEventError(fmt.Sprintf("event type %q is not client-submittable", input.Type))
	}
	if err := validateEventID(input.Type, input.EventId); err != nil {
		return err
	}
	if err := validatePayloadBounds(input.Payload); err != nil {
		return err
	}
	if err := validatePayloadTypes(input.Payload); err != nil {
		return err
	}
	if err := eventfields.Check(input.Type.String(), input.Payload); err != nil {
		return core.NewInvalidEventError(err.Error())
	}

	event := core.InteractionEvent{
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
	if err := s.eventStore.Append(ctx, event); err != nil {
		return fmt.Errorf("record event: %w", err)
	}
	s.activity.EmitActivity(input.Type.String())
	return nil
}
