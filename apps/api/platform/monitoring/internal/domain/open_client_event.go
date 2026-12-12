package domain

import (
	"altune/api/shared/eventfields"
	"altune/api/shared/ids"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"time"
)

const (
	OpenEventRetention         = 7 * 24 * time.Hour
	MaxOpenEventPayloadKeys    = 12
	openEventCorrelationLength = 36
)

type OpenEventLimits struct {
	ClientPerMinute int
	ClientBurst     int
	GlobalPerMinute int
	GlobalBurst     int
	DailyRows       int
}

var DefaultOpenEventLimits = OpenEventLimits{
	ClientPerMinute: 30,
	ClientBurst:     20,
	GlobalPerMinute: 600,
	GlobalBurst:     100,
	DailyRows:       20000,
}

var openPlatforms = map[string]bool{"web": true, "ios": true}

var openAppVersion = regexp.MustCompile(`^[0-9A-Za-z.+-]{1,32}$`)

var ErrOpenEventNotAccepted = errors.New("event type is not accepted without a session")

func ParseOpenEventType(s string) (OpenEventType, bool) {
	t, ok := openEventTypes[s]
	return t, ok
}

type OpenClientEvent struct {
	Type             OpenEventType
	EventId          ClientEventID
	CorrelationId    ClientCorrelationID
	ClientOccurredAt time.Time
	OccurredAt       time.Time
	Platform         string
	AppVersion       string
	Payload          Payload
}

func (e OpenClientEvent) Validate() error {
	if _, ok := ParseOpenEventType(string(e.Type)); !ok {
		return ErrOpenEventNotAccepted
	}
	if !openPlatforms[e.Platform] {
		return NewInvalidClientEventError("platform header must be web or ios")
	}
	if !openAppVersion.MatchString(e.AppVersion) {
		return NewInvalidClientEventError("app version header is missing or malformed")
	}
	if err := e.validateIDs(); err != nil {
		return err
	}
	if len(e.Payload) > MaxOpenEventPayloadKeys {
		return NewInvalidClientEventError(fmt.Sprintf("payload must hold at most %d keys", MaxOpenEventPayloadKeys))
	}
	if !storable(e.Payload) {
		return NewInvalidClientEventError("payload strings must be valid UTF-8 without NUL")
	}
	return e.validatePayload()
}

func (e OpenClientEvent) validateIDs() error {
	if id, err := ids.ParseEntityId(string(e.EventId)); err != nil || id.IsZero() || len(e.EventId) != openEventCorrelationLength {
		return NewInvalidClientEventError("event_id must be a non-nil UUID")
	}
	if e.CorrelationId == "" && e.correlationRequired() {
		return NewInvalidClientEventError("correlation_id is required for this event")
	}
	if e.CorrelationId == "" {
		return nil
	}
	if _, err := ids.ParseEntityId(string(e.CorrelationId)); err != nil || len(e.CorrelationId) != openEventCorrelationLength {
		return NewInvalidClientEventError("correlation_id must be a UUID")
	}
	return nil
}

func (e OpenClientEvent) correlationRequired() bool {
	return e.Type != OpenEventScreenView && e.Type != OpenEventFailureShown
}

func (e OpenClientEvent) validatePayload() error {
	skip, err := e.validateByType()
	if err != nil {
		return err
	}
	if err := eventfields.CheckStrict(string(e.Type), e.Payload, skip...); err != nil {
		return NewInvalidClientEventError(err.Error())
	}
	return nil
}

func (e OpenClientEvent) validateByType() ([]string, error) {
	condition, conditional := sessionConditions[string(e.Type)]
	if !conditional {
		return nil, nil
	}
	if !condition.holds(e.Payload) {
		return nil, NewInvalidClientEventError(fmt.Sprintf("payload.%s must be a value that needs no session", condition.field))
	}
	if e.Type == OpenEventScreenView {
		return []string{"screen"}, e.validateRoute()
	}
	return nil, nil
}

func (e OpenClientEvent) validateRoute() error {
	var screen, route string
	if !e.string("screen", &screen) {
		return NewInvalidClientEventError("payload.screen must be a signed-out screen")
	}
	if !e.string("route", &route) || route != openScreenRoutes[screen] {
		return NewInvalidClientEventError("payload.route must be the route of the screen")
	}
	return nil
}

func (e OpenClientEvent) string(key string, into *string) bool {
	raw, present := e.Payload[key]
	return present && json.Unmarshal(raw, into) == nil
}
