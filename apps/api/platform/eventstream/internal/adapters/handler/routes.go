package handler

import (
	"altune/api/shared/apierror"
	"altune/api/shared/apispec"
	"altune/api/shared/events"

	"github.com/go-chi/chi/v5"
)

const (
	eventStreamMedia      = "text/event-stream"
	rateStreamConnections = "event-stream-connections"
)

type Routes struct {
	stream *EventStreamHandler
}

func NewRoutes(stream *EventStreamHandler) Routes {
	return Routes{stream: stream}
}

func (rt Routes) LongLived(r chi.Router) {
	apispec.Stream(r, "/events", rt.stream.ServeHTTP, eventStreamMedia, apispec.Events[events.StreamFrame](),
		apispec.Auth(apispec.AuthUser), apispec.Rate(rateStreamConnections),
		apispec.Errors(apierror.CodeEventStreamUnsupported, apierror.CodeEventStreamTooManyStreams))
}
