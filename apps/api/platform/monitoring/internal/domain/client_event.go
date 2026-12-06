package domain

import (
	"altune/api/shared/ids"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"
	"unicode/utf8"
)

type ClientEventType string

const (
	ClientEventPlaybackHealth     ClientEventType = "playback_health"
	ClientEventSearchDetailHealth ClientEventType = "search_detail_health"
	ClientEventDownloadUI         ClientEventType = "download_ui"
	ClientEventLegacyDetailHealth ClientEventType = "detail_health"
	ClientEventLegacyAcquisition  ClientEventType = "acquisition_ui"
	ClientEventClientError        ClientEventType = "client_error"
	ClientEventUserAction         ClientEventType = "user_action"
	ClientEventFailureShown       ClientEventType = "failure_shown"
	ClientEventSseReconnect       ClientEventType = "sse_reconnect"
	ClientEventOutboxFlushFailed  ClientEventType = "outbox_flush_failed"
	ClientEventDownloadFailed     ClientEventType = "download_failed"
	ClientEventScreenView         ClientEventType = "screen_view"
	ClientEventPlayStart          ClientEventType = "play_start"
)

var clientEventTypes = map[string]ClientEventType{
	string(ClientEventPlaybackHealth):     ClientEventPlaybackHealth,
	string(ClientEventSearchDetailHealth): ClientEventSearchDetailHealth,
	string(ClientEventDownloadUI):         ClientEventDownloadUI,
	string(ClientEventLegacyDetailHealth): ClientEventSearchDetailHealth,
	string(ClientEventLegacyAcquisition):  ClientEventDownloadUI,
	string(ClientEventClientError):        ClientEventClientError,
	string(ClientEventUserAction):         ClientEventUserAction,
	string(ClientEventFailureShown):       ClientEventFailureShown,
	string(ClientEventSseReconnect):       ClientEventSseReconnect,
	string(ClientEventOutboxFlushFailed):  ClientEventOutboxFlushFailed,
	string(ClientEventDownloadFailed):     ClientEventDownloadFailed,
	string(ClientEventScreenView):         ClientEventScreenView,
	string(ClientEventPlayStart):          ClientEventPlayStart,
}

func ParseClientEventType(s string) (ClientEventType, bool) {
	t, ok := clientEventTypes[s]
	return t, ok
}

func (t ClientEventType) RequiresEventID() bool {
	switch t {
	case ClientEventDownloadUI, ClientEventLegacyAcquisition, ClientEventClientError:
		return true
	case ClientEventPlaybackHealth, ClientEventSearchDetailHealth, ClientEventLegacyDetailHealth, ClientEventUserAction, ClientEventFailureShown,
		ClientEventSseReconnect, ClientEventOutboxFlushFailed, ClientEventDownloadFailed, ClientEventScreenView,
		ClientEventPlayStart:
		return false
	}
	return false
}

type ClientEventID string

type ClientCorrelationID string

type Payload map[string]json.RawMessage

type ClientEvent struct {
	UserId           ids.UserId
	Type             ClientEventType
	EventId          ClientEventID
	CorrelationId    ClientCorrelationID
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
	return nil
}

func (e ClientEvent) validateEventID() error {
	switch {
	case e.EventId == "" && e.Type.RequiresEventID():
		return NewInvalidClientEventError(fmt.Sprintf("event_id is required for %q events", e.Type))
	case e.EventId == "":
		return nil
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
