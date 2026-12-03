package service

import (
	"altune/go-api/internal/search/internal/domain"
	"altune/go-api/internal/search/internal/ports"
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/ids"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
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
		return nil, domain.ErrActivityCollaboratorRequired
	}
	return &RecordEventService{eventStore: eventStore, activity: activity, now: now}, nil
}

type NoopActivityFeed struct{}

func (NoopActivityFeed) EmitActivity(string) {}

type RecordEventInput struct {
	Type             domain.InteractionType
	SearchId         domain.SearchID
	EventId          domain.EventID
	CorrelationId    domain.CorrelationID
	ClientOccurredAt time.Time
	Payload          domain.EventPayload
}

const (
	maxPayloadBytes = 8 << 10
	maxPayloadKeys  = 32
)

func validatePayloadBounds(payload domain.EventPayload) error {
	if len(payload) > maxPayloadKeys {
		return domain.NewInvalidEventError(fmt.Sprintf("payload must hold at most %d keys", maxPayloadKeys))
	}
	if !payloadStringsAreStorable(payload) {
		return domain.NewInvalidEventError("payload strings must be valid UTF-8 without NUL")
	}
	return validatePayloadSize(payload)
}

func payloadStringsAreStorable(payload domain.EventPayload) bool {
	for key, raw := range payload {
		if !domain.IsStorableText(key) || !jsonStringsAreStorable(raw) {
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
		if s, isString := tok.(string); isString && !domain.IsStorableText(s) {
			return false
		}
	}
}

func validatePayloadSize(payload domain.EventPayload) error {
	stored, err := json.Marshal(payload)
	if err != nil {
		return domain.NewInvalidEventError("payload must be JSON-serializable")
	}
	if len(stored) > maxPayloadBytes {
		return domain.NewInvalidEventError(fmt.Sprintf("payload must serialize to at most %d bytes", maxPayloadBytes))
	}
	return nil
}

func validatePayloadTypes(payload domain.EventPayload) error {
	for _, key := range [...]string{domain.PayloadKeyDwellMs, domain.PayloadKeyTailNoiseTop5} {
		if !payloadHas[float64](payload, key) {
			return domain.NewInvalidEventError(fmt.Sprintf("payload.%s must be a number", key))
		}
	}
	if !payloadHas[bool](payload, domain.PayloadKeyZeroResult) {
		return domain.NewInvalidEventError(fmt.Sprintf("payload.%s must be a boolean", domain.PayloadKeyZeroResult))
	}
	for _, key := range [...]string{domain.PayloadKeyResultSignature, domain.PayloadKeySessionId} {
		if !payloadHas[string](payload, key) {
			return domain.NewInvalidEventError(fmt.Sprintf("payload.%s must be a string", key))
		}
	}
	return nil
}

func payloadHas[T float64 | bool | string](payload domain.EventPayload, key string) bool {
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

func requiresEventID(t domain.InteractionType) bool {
	return slices.Contains(eventTypesRequiringID, t)
}

var eventTypesRequiringID = []domain.InteractionType{
	domain.InteractionTypeLibraryAdd, domain.InteractionTypeWrongAlbum,
	domain.InteractionTypeAcquisitionUi, domain.InteractionTypeClientError,
}

func validateEventID(t domain.InteractionType, eventID domain.EventID) error {
	if eventID == "" && requiresEventID(t) {
		return domain.NewInvalidEventError(fmt.Sprintf("event_id is required for %q events", t))
	}
	if eventID == "" {
		return nil
	}
	if id, err := ids.ParseEntityId(string(eventID)); err != nil || id.IsZero() {
		return domain.NewInvalidEventError("event_id must be a non-nil UUID")
	}
	return nil
}

func (s *RecordEventService) RecordAnonymousAuthFailure(ctx context.Context, reason, appVersion string) error {
	payload, err := domain.NewEventPayload(
		domain.Field("reason", reason),
		domain.Field("app_version", appVersion),
	)
	if err != nil {
		return fmt.Errorf("record anonymous auth failure: %w", err)
	}
	event := domain.InteractionEvent{
		OccurredAt: s.now().UTC(),
		UserId:     ids.AnonymousUserId(),
		Type:       domain.InteractionTypeAuthFailed,
		Payload:    payload,
	}
	if err := s.eventStore.Append(ctx, event); err != nil {
		return fmt.Errorf("record anonymous auth failure: %w", err)
	}
	s.activity.EmitActivity(domain.InteractionTypeAuthFailed.String())
	return nil
}

func (s *RecordEventService) Execute(ctx context.Context, userId ids.UserId, input RecordEventInput) error {
	if input.Type == domain.InteractionTypeUnknown {
		return fmt.Errorf("record event: unknown event type")
	}
	if !input.Type.ClientSubmittable() {
		return domain.NewInvalidEventError(fmt.Sprintf("event type %q is not client-submittable", input.Type))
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

	event := domain.InteractionEvent{
		OccurredAt:       s.now().UTC(),
		UserId:           userId,
		Type:             input.Type,
		SearchId:         input.SearchId,
		EventId:          input.EventId,
		CorrelationId:    input.CorrelationId,
		ClientOccurredAt: input.ClientOccurredAt,
		Payload:          input.Payload,
	}
	if err := s.eventStore.Append(ctx, event); err != nil {
		return fmt.Errorf("record event: %w", err)
	}
	s.activity.EmitActivity(input.Type.String())
	return nil
}
