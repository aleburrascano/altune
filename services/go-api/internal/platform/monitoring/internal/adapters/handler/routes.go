package handler

import (
	"altune/go-api/internal/shared/apierror"
	"altune/go-api/internal/shared/apispec"
	"altune/go-api/internal/shared/httpserver"
	"altune/go-api/internal/shared/logging"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func observeErrors(extra ...apierror.Code) apispec.Option {
	return apispec.Errors(append([]apierror.Code{
		apierror.CodeInternal,
		apierror.CodeObservePrincipalRequired,
	}, extra...)...)
}

func (h *Handler) Register(r chi.Router) {
	apispec.Get(r, "/health", h.serveHealth, apispec.Returns[healthResponse](http.StatusOK), observeErrors())
	h.registerReads(r)
	h.registerStreams(r)
}

func (h *Handler) registerReads(r chi.Router) {
	apispec.Get(r, "/metrics/live", h.serveMetricsLive, apispec.Returns[liveMetricsResponse](http.StatusOK), observeErrors())
	apispec.Get(r, "/eval", h.serveEval, apispec.Returns[evalStatusDTO](http.StatusOK), observeErrors())
	apispec.Get(r, "/acquisition", h.serveAcquisition, apispec.Returns[acquisitionStatusDTO](http.StatusOK), observeErrors())
	apispec.Get(r, "/quality/discography", h.serveDiscographyQuality, apispec.Query[discographyQualityQuery](),
		apispec.Returns[discographyQualityResponse](http.StatusOK),
		observeErrors(apierror.CodeObserveInvalidGroupBy, apierror.CodeObserveInvalidWindowDays, apierror.CodeObserveQualityTimeout))
	apispec.Get(r, "/slis/client", h.serveClientSLI, apispec.Query[clientSLIQuery](),
		apispec.Returns[clientSLIResponse](http.StatusOK),
		observeErrors(apierror.CodeDiscoveryInvalidParam))
	if h.deps.Postgres != nil {
		apispec.Get(r, "/postgres", h.servePostgresHealth,
			apispec.Returns[postgresHealthResponse](http.StatusOK), observeErrors())
	}
}

func (h *Handler) registerStreams(r chi.Router) {
	apispec.Stream(r.With(auditStreamOpen), "/events/stream", h.streamEvents, eventStreamMedia, apispec.Frame[tapEventDTO](),
		observeErrors(apierror.CodeObserveEventFeedDown, apierror.CodeObserveStreamLimit, apierror.CodeObserveStreamingUnsupported))
	apispec.Stream(r.With(auditStreamOpen), "/logs/stream", h.streamLogs, eventStreamMedia, apispec.Frame[logging.CapturedRecord](),
		observeErrors(apierror.CodeObserveStreamUnavailable, apierror.CodeObserveStreamLimit, apierror.CodeObserveStreamingUnsupported))
}

func (h *ClientEventHandler) Routes() chi.Router {
	r := chi.NewRouter()
	apispec.Post(r.With(h.limiter, httpserver.MaxBodySize(maxClientEventBodyBytes)), "/events", h.handleRecord,
		apispec.Body[clientEventRequest](), apispec.Status(http.StatusNoContent),
		apispec.Errors(apierror.CodeInternal, apierror.CodeDiscoveryRateLimited, apierror.CodeDiscoveryInvalidBody,
			apierror.CodeRequestTooLarge, apierror.CodeDiscoveryInvalidEventType, apierror.CodeDiscoveryInvalidEvent))
	return r
}
