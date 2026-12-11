package handler

import (
	"altune/api/platform/monitoring/internal/domain"
	"altune/api/shared/apierror"
	"altune/api/shared/apispec"
	"altune/api/shared/clock"
	"altune/api/shared/httpserver"
	"altune/api/shared/requestuser"
	"altune/api/shared/telemetry"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
)

const (
	rateClientEvents         = "client-events"
	maxClientEventBodyBytes  = 32 << 10
	maxCorrelationIDLength   = 64
	defaultClientEventBudget = 300
)

var errClientEventsRateLimited = apierror.NewError(apierror.CodeDiscoveryRateLimited, "too many requests, try again later")

type ClientEventRecorder interface {
	Record(ctx context.Context, event domain.ClientEvent) error
}

type ClientEventSink interface {
	Emit(ctx context.Context, event telemetry.ClientEvent)
}

type ClientEventLimit struct {
	Max    int
	Window time.Duration
}

var DefaultClientEventLimit = ClientEventLimit{Max: defaultClientEventBudget, Window: time.Minute}

type ClientEventHandler struct {
	recorder ClientEventRecorder
	sink     ClientEventSink
	limiter  func(http.Handler) http.Handler
}

func NewClientEventHandler(recorder ClientEventRecorder, sink ClientEventSink, limit ClientEventLimit, now clock.Func) *ClientEventHandler {
	if recorder == nil || sink == nil || now == nil || limit.Max <= 0 || limit.Window <= 0 {
		panic("handler.NewClientEventHandler: a recorder, a sink, a clock and a positive limit are required")
	}
	rate := httpserver.RateLimit{Every: limit.Window / time.Duration(limit.Max), Burst: limit.Max}
	return &ClientEventHandler{
		recorder: recorder,
		sink:     sink,
		limiter:  requestuser.LimitPerUser(rate, now, errClientEventsRateLimited, nil),
	}
}

func (h *ClientEventHandler) handleRecord(w http.ResponseWriter, r *http.Request) {
	userId := requestuser.UserID(r)

	var req clientEventRequest
	if !httpserver.DecodeJSONWithCode(w, r, &req, apierror.CodeDiscoveryInvalidBody) {
		return
	}
	eventID, err := optionalEventID(req.EventID)
	if err != nil {
		httpserver.HandleServiceError(w, r, err)
		return
	}
	eventType, ok := domain.ParseClientEventType(string(req.Type))
	if !ok {
		httpserver.HandleServiceError(w, r, apierror.NewError(apierror.CodeDiscoveryInvalidEventType, "invalid event type"))
		return
	}

	payload, err := cleanedPayload(req.Payload)
	if err != nil {
		httpserver.HandleServiceError(w, r, apierror.NewError(apierror.CodeDiscoveryInvalidBody, "invalid payload"))
		return
	}

	client := telemetry.ClientOf(r)
	event := domain.ClientEvent{
		Platform:         client.Platform,
		AppVersion:       client.AppVersion,
		UserId:           userId,
		Type:             eventType,
		EventId:          eventID,
		CorrelationId:    boundedCorrelationID(req.CorrelationID),
		ClientOccurredAt: parseClientTime(req.ClientOccurredAt),
		Payload:          telemetry.CurrentPayload(payload),
	}
	if err := h.recorder.Record(r.Context(), event); err != nil {
		httpserver.HandleServiceError(w, r, mapClientEventError(err))
		return
	}

	h.sink.Emit(r.Context(), telemetry.ClientEvent{
		Type:          string(eventType),
		EventID:       string(eventID),
		CorrelationID: string(event.CorrelationId),
		AppVersion:    client.AppVersion,
		Platform:      client.Platform,
		UserID:        userId.String(),
		Payload:       sinkPayload(event.Payload),
	})
	w.WriteHeader(http.StatusNoContent)
}

func optionalEventID(id *domain.ClientEventID) (domain.ClientEventID, error) {
	if id == nil {
		return "", nil
	}
	if *id == "" {
		return "", apierror.NewError(apierror.CodeDiscoveryInvalidBody, "event_id must not be empty")
	}
	return *id, nil
}

func cleanedPayload(p clientEventPayload) (domain.Payload, error) {
	out := make(domain.Payload, len(p))
	for key, raw := range p {
		var value any
		if err := json.Unmarshal(raw, &value); err != nil {
			return nil, fmt.Errorf("decode payload key: %w", err)
		}
		cleaned, err := json.Marshal(value)
		if err != nil {
			return nil, fmt.Errorf("encode payload key: %w", err)
		}
		out[key] = cleaned
	}
	return out, nil
}

func boundedCorrelationID(raw domain.ClientCorrelationID) domain.ClientCorrelationID {
	if len(raw) > maxCorrelationIDLength || strings.ContainsRune(string(raw), 0) {
		return ""
	}
	return raw
}

func sinkPayload(p domain.Payload) map[string]any {
	out := make(map[string]any, len(p))
	for key, raw := range p {
		var value any
		if err := json.Unmarshal(raw, &value); err != nil {
			continue
		}
		out[key] = value
	}
	return out
}

func parseClientTime(raw string) time.Time {
	if raw == "" {
		return time.Time{}
	}
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return time.Time{}
	}
	return t
}

func (h *ClientEventHandler) Routes() chi.Router {
	r := chi.NewRouter()
	apispec.Post(r.With(h.limiter, httpserver.MaxBodySize(maxClientEventBodyBytes)), "/events", h.handleRecord,
		apispec.Auth(apispec.AuthUser), apispec.Rate(rateClientEvents), apispec.Write(apispec.WriteNatural),
		apispec.Body[clientEventRequest](), apispec.Status(http.StatusNoContent),
		apispec.Errors(apierror.CodeInternal, apierror.CodeDiscoveryRateLimited, apierror.CodeDiscoveryInvalidBody,
			apierror.CodeRequestTooLarge, apierror.CodeDiscoveryInvalidEventType, apierror.CodeDiscoveryInvalidEvent))
	return r
}
