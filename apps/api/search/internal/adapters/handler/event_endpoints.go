package handler

import (
	"altune/api/search/internal/core"
	eventcore "altune/api/search/internal/core/event"
	shellevent "altune/api/search/internal/shell/event"
	apierror "altune/api/shared/apierror"
	"altune/api/shared/apispec"
	"altune/api/shared/clock"
	"altune/api/shared/correlation"
	"altune/api/shared/httpserver"
	"altune/api/shared/ids"
	"altune/api/shared/requestuser"
	"altune/api/shared/telemetry"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

type ClientEventSink interface {
	Emit(ctx context.Context, event telemetry.ClientEvent)
}

type NoClientEvents struct{}

func (NoClientEvents) Emit(context.Context, telemetry.ClientEvent) {}

type EventHandler struct {
	recorder     *shellevent.Recorder
	clientEvents ClientEventSink
	limiter      func(http.Handler) http.Handler
}

var (
	ErrEventRecorderRequired = errors.New("event handler: an event recorder is required")
	ErrEventSinkRequired     = errors.New("event handler: a client event sink is required")
	ErrEventLimitRequired    = errors.New("event handler: a complete request limit is required")
)

func NewEventHandler(recorder *shellevent.Recorder, clientEvents ClientEventSink, limit RequestLimit, now clock.Func) (*EventHandler, error) {
	if recorder == nil {
		return nil, ErrEventRecorderRequired
	}
	if clientEvents == nil {
		return nil, ErrEventSinkRequired
	}
	if !limit.complete() {
		return nil, ErrEventLimitRequired
	}
	if now == nil {
		return nil, core.ErrHandlerClockRequired
	}
	return &EventHandler{recorder: recorder, clientEvents: clientEvents, limiter: newUserRateLimiter(limit, now)}, nil
}

func (h *EventHandler) Mount(r chi.Router) {
	h.mount(r, "/search/events")
}

func (h *EventHandler) handleRecordEvent(w http.ResponseWriter, r *http.Request) {
	userId := requestuser.UserID(r)

	var req DiscoveryEventRequest
	if !httpserver.DecodeJSONWithCode(w, r, &req, apierror.CodeDiscoveryInvalidBody) {
		return
	}

	eventType := eventcore.ParseInteractionType(string(req.Type))
	if eventType == eventcore.InteractionTypeUnknown {
		httpserver.HandleServiceError(w, r, apierror.NewError(apierror.CodeDiscoveryInvalidEventType, "invalid event type"))
		return
	}

	client := telemetry.ClientOf(r)
	input := shellevent.Input{
		Type:             eventType,
		SearchId:         req.SearchID,
		EventId:          req.EventID,
		CorrelationId:    correlation.Lenient(string(req.CorrelationID)),
		ClientOccurredAt: parseClientTime(req.ClientOccurredAt),
		Platform:         client.Platform,
		AppVersion:       client.AppVersion,
		Payload:          telemetry.CurrentPayload(req.Payload),
	}
	if err := h.recorder.Record(r.Context(), userId, input); err != nil {
		handleError(w, r, err)
		return
	}

	h.emitClientEvent(r, eventType, userId, req)
	w.WriteHeader(http.StatusNoContent)
}

func clientPayload(payload eventcore.EventPayload) map[string]any {
	out := make(map[string]any, len(payload))
	for key, raw := range payload {
		var value any
		if err := json.Unmarshal(raw, &value); err == nil {
			out[key] = value
		}
	}
	return out
}

func (h *EventHandler) emitClientEvent(r *http.Request, eventType eventcore.InteractionType, userId ids.UserId, req DiscoveryEventRequest) {
	h.clientEvents.Emit(r.Context(), telemetry.ClientEvent{
		Type:          eventType.String(),
		EventID:       string(req.EventID),
		CorrelationID: correlation.Lenient(string(req.CorrelationID)).String(),
		AppVersion:    r.Header.Get(telemetry.AppVersionHeader),
		Platform:      r.Header.Get(telemetry.PlatformHeader),
		UserID:        userId.String(),
		Payload:       clientPayload(eventcore.EventPayload(req.Payload)),
	})
}

func parseClientTime(raw string) time.Time {
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return time.Time{}
	}
	return t
}

func (h *EventHandler) mount(r chi.Router, path string) {
	apispec.Post(r.With(h.limiter, httpserver.MaxBodySize(maxEventBodyBytes)), path, h.handleRecordEvent,
		asUser(), apispec.Rate(rateDiscoveryEvents), apispec.Write(apispec.WriteNatural),
		apispec.Body[DiscoveryEventRequest](), apispec.Status(http.StatusNoContent),
		bodyErrors(apierror.CodeDiscoveryInvalidEventType, apierror.CodeDiscoveryInvalidEvent))
}
