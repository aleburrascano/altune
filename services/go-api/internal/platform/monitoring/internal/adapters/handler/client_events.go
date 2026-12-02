package handler

import (
	"altune/go-api/internal/platform/monitoring/internal/domain"
	"altune/go-api/internal/shared/apierror"
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/httpserver"
	"altune/go-api/internal/shared/requestuser"
	"altune/go-api/internal/shared/telemetry"
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

const (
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
	eventType, ok := domain.ParseClientEventType(string(req.Type))
	if !ok {
		httpserver.HandleServiceError(w, r, apierror.NewError(apierror.CodeDiscoveryInvalidEventType, "invalid event type"))
		return
	}

	event := domain.ClientEvent{
		UserId:           userId,
		Type:             eventType,
		EventId:          req.EventID,
		CorrelationId:    boundedCorrelationID(req.CorrelationID),
		ClientOccurredAt: parseClientTime(req.ClientOccurredAt),
		Payload:          domain.Payload(req.Payload),
	}
	if err := h.recorder.Record(r.Context(), event); err != nil {
		httpserver.HandleServiceError(w, r, mapClientEventError(err))
		return
	}

	h.sink.Emit(r.Context(), telemetry.ClientEvent{
		Type:          string(eventType),
		EventID:       string(req.EventID),
		CorrelationID: string(event.CorrelationId),
		AppVersion:    r.Header.Get(telemetry.AppVersionHeader),
		Platform:      r.Header.Get(telemetry.PlatformHeader),
		UserID:        userId.String(),
		Payload:       sinkPayload(event.Payload),
	})
	w.WriteHeader(http.StatusNoContent)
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
