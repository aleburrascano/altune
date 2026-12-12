package domain

import (
	"altune/api/shared/correlation"
	"altune/api/shared/eventfields"
	"altune/api/shared/ids"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"
	"unicode/utf8"
)

func ParseClientEventType(s string) (ClientEventType, bool) {
	t, ok := clientEventTypes[s]
	return t, ok
}

type ClientEventID string

type ClientCorrelationID string

type Payload map[string]json.RawMessage

type ClientEvent struct {
	UserId           ids.UserId
	Type             ClientEventType
	EventId          ClientEventID
	CorrelationId    correlation.ID
	ClientOccurredAt time.Time
	OccurredAt       time.Time
	Platform         string
	AppVersion       string
	Payload          Payload
}

const ClientEventRetention = 30 * 24 * time.Hour

const (
	MaxClientEventPayloadBytes = 8 << 10
	MaxClientEventPayloadKeys  = 32
)

func (e ClientEvent) Validate() error {
	if err := e.validateEventID(); err != nil {
		return err
	}
	if signedOutOnly(string(e.Type), e.Payload) {
		return NewInvalidClientEventError("this event is sent to the signed-out endpoint, never with a session")
	}
	if len(e.Payload) > MaxClientEventPayloadKeys {
		return NewInvalidClientEventError(fmt.Sprintf("payload must hold at most %d keys", MaxClientEventPayloadKeys))
	}
	if !storable(e.Payload) {
		return NewInvalidClientEventError("payload strings must be valid UTF-8 without NUL")
	}
	stored, err := json.Marshal(e.Payload)
	if err != nil {
		return NewInvalidClientEventError("payload must be JSON-serializable")
	}
	if len(stored) > MaxClientEventPayloadBytes {
		return NewInvalidClientEventError(fmt.Sprintf("payload must serialize to at most %d bytes", MaxClientEventPayloadBytes))
	}
	if err := eventfields.Check(string(e.Type), e.Payload); err != nil {
		return NewInvalidClientEventError(err.Error())
	}
	return nil
}

func (e ClientEvent) validateEventID() error {
	if e.EventId == "" {
		return NewInvalidClientEventError(fmt.Sprintf("event_id is required for %q events", e.Type))
	}
	if id, err := ids.ParseEntityId(string(e.EventId)); err != nil || id.IsZero() {
		return NewInvalidClientEventError("event_id must be a non-nil UUID")
	}
	return nil
}

func storable(p Payload) bool {
	for key, raw := range p {
		if !utf8.ValidString(key) || containsNUL(key) || !utf8.Valid(raw) || !stringsStorable(raw) {
			return false
		}
	}
	return true
}

func stringsStorable(raw json.RawMessage) bool {
	dec := json.NewDecoder(bytes.NewReader(raw))
	for {
		token, err := dec.Token()
		if err != nil {
			return errors.Is(err, io.EOF)
		}
		if s, isString := token.(string); isString && containsNUL(s) {
			return false
		}
	}
}

func containsNUL(s string) bool {
	for i := range len(s) {
		if s[i] == 0 {
			return true
		}
	}
	return false
}
