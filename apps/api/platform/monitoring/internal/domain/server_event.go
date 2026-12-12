package domain

import (
	"altune/api/shared/correlation"
	"altune/api/shared/ids"
	"fmt"
	"time"
)

const ServerPlatform = "server"

type ServerEvent struct {
	UserId        ids.UserId
	Name          string
	EventId       ClientEventID
	CorrelationId correlation.ID
	Payload       Payload
	OccurredAt    time.Time
}

func ParseServerEventType(s string) (ServerEventType, bool) {
	t, ok := serverEventTypes[s]
	return t, ok
}

func (e ServerEvent) AsClientEvent(occurredAt time.Time) (ClientEvent, error) {
	eventType, known := ParseServerEventType(e.Name)
	if !known {
		return ClientEvent{}, NewInvalidClientEventError(fmt.Sprintf("%q is not an event the server sends", e.Name))
	}
	if e.UserId.IsZero() {
		return ClientEvent{}, NewInvalidClientEventError("a server event belongs to a user")
	}
	return ClientEvent{
		UserId:        e.UserId,
		Type:          ClientEventType(eventType),
		EventId:       e.EventId,
		CorrelationId: e.CorrelationId,
		OccurredAt:    occurredAt,
		Platform:      ServerPlatform,
		Payload:       e.Payload,
	}, nil
}
