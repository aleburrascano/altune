package handler

import (
	"altune/api/search/internal/domain"
	"altune/api/search/internal/service"
	apierror "altune/api/shared/apierror"
	"altune/api/shared/apispec"
	"altune/api/shared/httpserver"
	"altune/api/shared/ids"
	"altune/api/shared/requestuser"
	"altune/api/shared/telemetry"
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

type eventHandler struct {
	eventSvc     *service.RecordEventService
	clientEvents ClientEventSink
	limiter      func(http.Handler) http.Handler
}

func (h *eventHandler) handleRecordEvent(w http.ResponseWriter, r *http.Request) {
	userId := requestuser.UserID(r)

	var req DiscoveryEventRequest
	if !httpserver.DecodeJSONWithCode(w, r, &req, apierror.CodeDiscoveryInvalidBody) {
		return
	}

	eventType := domain.ParseInteractionType(string(req.Type))
	if eventType == domain.InteractionTypeUnknown {
		httpserver.HandleServiceError(w, r, apierror.NewError(apierror.CodeDiscoveryInvalidEventType, "invalid event type"))
		return
	}

	client := telemetry.ClientOf(r)
	input := service.RecordEventInput{
		Type:             eventType,
		SearchId:         req.SearchID,
		EventId:          req.EventID,
		CorrelationId:    boundedCorrelationID(req.CorrelationID),
		ClientOccurredAt: parseClientTime(req.ClientOccurredAt),
		Platform:         client.Platform,
		AppVersion:       client.AppVersion,
		Payload:          telemetry.CurrentPayload(req.Payload),
	}
	if err := h.eventSvc.Execute(r.Context(), userId, input); err != nil {
		handleError(w, r, err)
		return
	}

	h.emitClientEvent(r, eventType, userId, req)
	w.WriteHeader(http.StatusNoContent)
}

const maxCorrelationIDLength = 64

func clientPayload(payload domain.EventPayload) map[string]any {
	out := make(map[string]any, len(payload))
	for key, raw := range payload {
		var value any
		if err := json.Unmarshal(raw, &value); err == nil {
			out[key] = value
		}
	}
	return out
}

func boundedCorrelationID(raw domain.CorrelationID) domain.CorrelationID {
	if len(raw) > maxCorrelationIDLength {
		return ""
	}
	return raw
}

func (h *eventHandler) emitClientEvent(r *http.Request, eventType domain.InteractionType, userId ids.UserId, req DiscoveryEventRequest) {
	h.clientEvents.Emit(r.Context(), telemetry.ClientEvent{
		Type:          eventType.String(),
		EventID:       string(req.EventID),
		CorrelationID: string(boundedCorrelationID(req.CorrelationID)),
		AppVersion:    r.Header.Get(telemetry.AppVersionHeader),
		Platform:      r.Header.Get(telemetry.PlatformHeader),
		UserID:        userId.String(),
		Payload:       clientPayload(domain.EventPayload(req.Payload)),
	})
}

func parseClientTime(raw string) time.Time {
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return time.Time{}
	}
	return t
}

func (h *eventHandler) mount(r chi.Router) {
	apispec.Post(r.With(h.limiter, httpserver.MaxBodySize(maxEventBodyBytes)), "/events", h.handleRecordEvent,
		asUser(), apispec.Rate(rateDiscoveryEvents), apispec.Write(apispec.WriteNatural),
		apispec.Body[DiscoveryEventRequest](), apispec.Status(http.StatusNoContent),
		bodyErrors(apierror.CodeDiscoveryInvalidEventType, apierror.CodeDiscoveryInvalidEvent))
}
