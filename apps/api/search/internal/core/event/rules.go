package event

import (
	"altune/api/search/internal/core"
	"altune/api/shared/eventfields"
	"altune/api/shared/ids"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"unicode/utf8"
)

const (
	MaxPayloadBytes = 8 << 10
	MaxPayloadKeys  = 32
)

func Check(t InteractionType, eventID EventID, payload EventPayload) error {
	if !t.ClientSubmittable() {
		return NewInvalidEventError(fmt.Sprintf("event type %q is not client-submittable", t))
	}
	if err := checkEventID(t, eventID); err != nil {
		return err
	}
	if err := checkPayloadBounds(payload); err != nil {
		return err
	}
	if err := checkPayloadTypes(payload); err != nil {
		return err
	}
	if err := eventfields.Check(t.String(), payload); err != nil {
		return NewInvalidEventError(err.Error())
	}
	return nil
}

func checkEventID(t InteractionType, eventID EventID) error {
	if eventID == "" {
		return NewInvalidEventError(fmt.Sprintf("event_id is required for %q events", t))
	}
	if id, err := ids.ParseEntityId(string(eventID)); err != nil || id.IsZero() {
		return NewInvalidEventError("event_id must be a non-nil UUID")
	}
	return nil
}

func checkPayloadBounds(payload EventPayload) error {
	if len(payload) > MaxPayloadKeys {
		return NewInvalidEventError(fmt.Sprintf("payload must hold at most %d keys", MaxPayloadKeys))
	}
	if !payloadStringsAreStorable(payload) {
		return NewInvalidEventError("payload strings must be valid UTF-8 without NUL")
	}
	return checkPayloadSize(payload)
}

func payloadStringsAreStorable(payload EventPayload) bool {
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

func checkPayloadSize(payload EventPayload) error {
	stored, err := json.Marshal(payload)
	if err != nil {
		return NewInvalidEventError("payload must be JSON-serializable")
	}
	if len(stored) > MaxPayloadBytes {
		return NewInvalidEventError(fmt.Sprintf("payload must serialize to at most %d bytes", MaxPayloadBytes))
	}
	return nil
}

func checkPayloadTypes(payload EventPayload) error {
	for _, key := range [...]string{PayloadKeyDwellMs, PayloadKeyTailNoiseTop5} {
		if !payloadHas[float64](payload, key) {
			return NewInvalidEventError(fmt.Sprintf("payload.%s must be a number", key))
		}
	}
	if !payloadHas[bool](payload, PayloadKeyZeroResult) {
		return NewInvalidEventError(fmt.Sprintf("payload.%s must be a boolean", PayloadKeyZeroResult))
	}
	for _, key := range [...]string{PayloadKeyResultSignature, PayloadKeySessionId} {
		if !payloadHas[string](payload, key) {
			return NewInvalidEventError(fmt.Sprintf("payload.%s must be a string", key))
		}
	}
	return nil
}

func payloadHas[T float64 | bool | string](payload EventPayload, key string) bool {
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
