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
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

const (
	rateOpenEvents        = "open-client-events"
	maxOpenEventBodyBytes = 2 << 10
	globalLimitKey        = "all"
)

var errOpenEventsRateLimited = apierror.NewError(apierror.CodeDiscoveryRateLimited, "too many requests, try again later")

type OpenEventRecorder interface {
	Record(ctx context.Context, event domain.OpenClientEvent) error
}

type OpenEventHandler struct {
	recorder      OpenEventRecorder
	clientLimiter func(http.Handler) http.Handler
	globalLimiter func(http.Handler) http.Handler
}

func NewOpenEventHandler(recorder OpenEventRecorder, limits domain.OpenEventLimits, now clock.Func) *OpenEventHandler {
	if recorder == nil || now == nil || limits.ClientPerMinute <= 0 || limits.ClientBurst <= 0 ||
		limits.GlobalPerMinute <= 0 || limits.GlobalBurst <= 0 {
		panic("handler.NewOpenEventHandler: a recorder, a clock and positive limits are required")
	}
	client := httpserver.RateLimit{Every: time.Minute / time.Duration(limits.ClientPerMinute), Burst: limits.ClientBurst}
	global := httpserver.RateLimit{Every: time.Minute / time.Duration(limits.GlobalPerMinute), Burst: limits.GlobalBurst}
	return &OpenEventHandler{
		recorder: recorder,
		clientLimiter: httpserver.MustNewUserRateLimiter(client, now).Middleware(
			func(r *http.Request) (string, bool) { return requestuser.ClientKey(r), true },
			errOpenEventsRateLimited, nil),
		globalLimiter: httpserver.MustNewUserRateLimiter(global, now).Middleware(
			func(*http.Request) (string, bool) { return globalLimitKey, true },
			errOpenEventsRateLimited, nil),
	}
}

func (h *OpenEventHandler) handleRecord(w http.ResponseWriter, r *http.Request) {
	var req publicClientEventRequest
	if !httpserver.DecodeJSONWithCode(w, r, &req, apierror.CodeDiscoveryInvalidBody) {
		return
	}
	eventType, ok := domain.ParseOpenEventType(string(req.Type))
	if !ok {
		httpserver.HandleServiceError(w, r, mapOpenEventError(domain.ErrOpenEventNotAccepted))
		return
	}
	occurredAt, ok := openClientTime(req.ClientOccurredAt)
	if !ok {
		httpserver.HandleServiceError(w, r, apierror.NewError(apierror.CodeDiscoveryInvalidEvent, "client_occurred_at must be an RFC 3339 time"))
		return
	}
	client := telemetry.ClientOf(r)
	event := domain.OpenClientEvent{
		Type:             eventType,
		EventId:          req.EventID,
		CorrelationId:    req.CorrelationID,
		ClientOccurredAt: occurredAt,
		Platform:         client.Platform,
		AppVersion:       client.AppVersion,
		Payload:          domain.Payload(req.Payload),
	}
	if err := h.recorder.Record(r.Context(), event); err != nil {
		mapped := mapOpenEventError(err)
		logOpenRefusal(r.Context(), eventType, mapped)
		httpserver.HandleServiceError(w, r, mapped)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func logOpenRefusal(ctx context.Context, eventType domain.OpenEventType, err error) {
	reason := "unavailable"
	var coded *apierror.CodedError
	if errors.As(err, &coded) {
		reason = coded.Code().String()
	}
	slog.WarnContext(ctx, "open_telemetry.refused", "event_type", string(eventType), "reason", reason)
}

func openClientTime(raw string) (time.Time, bool) {
	if raw == "" {
		return time.Time{}, true
	}
	t, err := time.Parse(time.RFC3339, raw)
	return t, err == nil
}

func (h *OpenEventHandler) Routes() chi.Router {
	r := chi.NewRouter()
	apispec.Post(r.With(h.clientLimiter, h.globalLimiter, httpserver.MaxBodySize(maxOpenEventBodyBytes)), "/events", h.handleRecord,
		apispec.Body[publicClientEventRequest](), apispec.Status(http.StatusNoContent),
		apispec.Auth(apispec.AuthPublic), apispec.Rate(rateOpenEvents), apispec.Write(apispec.WriteNatural),
		apispec.Errors(apierror.CodeInternal, apierror.CodeDiscoveryRateLimited, apierror.CodeDiscoveryInvalidBody,
			apierror.CodeRequestTooLarge, apierror.CodeDiscoveryInvalidEventType, apierror.CodeDiscoveryInvalidEvent))
	return r
}
