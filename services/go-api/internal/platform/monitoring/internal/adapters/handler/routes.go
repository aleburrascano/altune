package handler

import (
	"altune/go-api/internal/shared/apierror"
	"altune/go-api/internal/shared/apispec"
	"altune/go-api/internal/shared/httpserver"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func (h *Handler) Register(r chi.Router) {
	r.Get("/health", h.serveHealth)
	h.registerReads(r)
	h.registerStreams(r)
}

func (h *Handler) registerReads(r chi.Router) {
	r.Get("/metrics/live", h.serveMetricsLive)
	r.Get("/eval", h.serveEval)
	r.Get("/acquisition", h.serveAcquisition)
	r.Get("/quality/discography", h.serveDiscographyQuality)
	r.Get("/slis/client", h.serveClientSLI)
}

func (h *Handler) registerStreams(r chi.Router) {
	r.With(auditStreamOpen).Get("/events/stream", h.streamEvents)
	r.With(auditStreamOpen).Get("/logs/stream", h.streamLogs)
}

func (h *ClientEventHandler) Routes() chi.Router {
	r := chi.NewRouter()
	apispec.Post(r.With(h.limiter, httpserver.MaxBodySize(maxClientEventBodyBytes)), "/events", h.handleRecord,
		apispec.Body[clientEventRequest](), apispec.Status(http.StatusNoContent),
		apispec.Errors(apierror.CodeInternal, apierror.CodeDiscoveryRateLimited, apierror.CodeDiscoveryInvalidBody,
			apierror.CodeRequestTooLarge, apierror.CodeDiscoveryInvalidEventType, apierror.CodeDiscoveryInvalidEvent))
	return r
}
