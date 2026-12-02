package handler

import (
	"altune/go-api/internal/shared/apierror"
	"altune/go-api/internal/shared/apispec"
	"altune/go-api/internal/shared/events"

	"github.com/go-chi/chi/v5"
)

const eventStreamMedia = "text/event-stream"

type Routes struct {
	stream *EventStreamHandler
}

func NewRoutes(stream *EventStreamHandler) Routes {
	return Routes{stream: stream}
}

func (rt Routes) LongLived(r chi.Router) {
	apispec.Stream(r, "/events", rt.stream.ServeHTTP, eventStreamMedia, apispec.Events[events.StreamFrame](),
		apispec.Errors(apierror.CodeEventStreamUnsupported, apierror.CodeEventStreamTooManyStreams))
}
