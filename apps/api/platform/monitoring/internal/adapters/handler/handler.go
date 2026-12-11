package handler

import (
	"altune/api/platform/monitoring/internal/domain"
	"altune/api/platform/monitoring/internal/ports"
	"altune/api/platform/monitoring/internal/service"
	"altune/api/shared/apierror"
	"altune/api/shared/apispec"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/httpserver"
	"altune/api/shared/logging"
	"context"
	"net/http"
	"runtime"
	"time"

	"github.com/go-chi/chi/v5"
)

type LiveMetrics map[string]any

type LiveMetricsSource func() LiveMetrics

type Deps struct {
	Now         clock.Func
	NewTicker   clock.TickerFunc
	Health      HealthProbe
	Logs        *logging.RingBuffer
	Events      *service.EventFeed
	Eval        *service.EvalMeter
	Acquisition ports.AcquisitionReader
	LiveMetrics LiveMetricsSource
	Discography ports.DiscographyQualityReader
	ClientSLI   ports.ClientSLIReader
	SLOs        ports.SLOReportReader
	Postgres    ports.PostgresHealthReader
	Shutdown    <-chan struct{}
	Streams     StreamBounds
}

type Handler struct {
	now          clock.Func
	newTicker    clock.TickerFunc
	deps         Deps
	probeTimeout time.Duration
	streams      StreamBounds
}

func NewObserveHandler(d Deps) *Handler {
	if d.Now == nil {
		panic("handler.NewObserveHandler: a nil clock")
	}
	if d.NewTicker == nil {
		panic("handler.NewObserveHandler: a nil ticker")
	}
	defaults := DefaultStreamBounds()
	streams := StreamBounds{
		WriteIdle:   positiveOr(d.Streams.WriteIdle, defaults.WriteIdle),
		Heartbeat:   positiveOr(d.Streams.Heartbeat, defaults.Heartbeat),
		MaxLifetime: positiveOr(d.Streams.MaxLifetime, defaults.MaxLifetime),
	}
	return &Handler{now: d.Now, newTicker: d.NewTicker, deps: d, probeTimeout: defaultProbeTimeout, streams: streams}
}

func positiveOr(d, fallback time.Duration) time.Duration {
	if d > 0 {
		return d
	}
	return fallback
}

func (h *Handler) serveClientSLI(w http.ResponseWriter, r *http.Request) {
	if h.deps.ClientSLI == nil {
		httpserver.WriteJSON(w, http.StatusOK, clientSLIResponse{})
		return
	}
	now := h.now().UTC()
	sinceMs, err := httpserver.ParseQueryInt(r, "since_ms", 0, 1, maxUnixMilliseconds, apierror.CodeDiscoveryInvalidParam)
	if err == nil && sinceMs == 0 {
		err = apierror.NewError(apierror.CodeDiscoveryInvalidParam, "since_ms is required")
	}
	untilMs, untilErr := httpserver.ParseQueryInt(r, "until_ms", int(now.UnixMilli()), 1, maxUnixMilliseconds, apierror.CodeDiscoveryInvalidParam)
	if err == nil {
		err = untilErr
	}
	since, until := time.UnixMilli(int64(sinceMs)).UTC(), time.UnixMilli(int64(untilMs)).UTC()
	if err == nil && (!until.After(since) || until.Sub(since) > maxClientSLISpan) {
		err = apierror.NewError(apierror.CodeDiscoveryInvalidParam, "until_ms must be after since_ms by at most 24 hours")
	}
	if err != nil {
		httpserver.HandleServiceError(w, r, err)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), clientSLITimeout)
	defer cancel()
	counts, err := h.deps.ClientSLI.ClientSLI(ctx, since, until)
	if err != nil {
		httpserver.HandleServiceError(w, r, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, clientSLIResponse{
		SinceMs: since.UnixMilli(), UntilMs: until.UnixMilli(),
		PlayAttempt: counts.PlayAttempt, PlayOK: counts.PlayOK, SignInOK: counts.SignInOK, AuthFailed: counts.AuthFailed,
	})
}

func (h *Handler) serveSLOs(w http.ResponseWriter, _ *http.Request) {
	if h.deps.SLOs == nil {
		httpserver.WriteJSON(w, http.StatusOK, projectSLOs(domain.NotEvaluatingReport(domain.SLOSpecs())))
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, projectSLOs(h.deps.SLOs.SLOReport()))
}

func (h *Handler) serveHealth(w http.ResponseWriter, r *http.Request) {
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	dependencies := h.runProbe(r.Context())
	httpserver.WriteJSON(w, healthStatusCode(dependencies), healthResponse{
		dependencyHealthDTO: dependencyHealthWire(dependencies),
		Goroutines:          runtime.NumGoroutine(),
		HeapMB:              ms.HeapAlloc / bytesPerMB,
	})
}

func (h *Handler) runProbe(ctx context.Context) DependencyHealth {
	probeCtx, cancel := context.WithTimeout(ctx, h.probeTimeout)
	defer cancel()
	return h.deps.Health(probeCtx)
}

func (h *Handler) servePostgresHealth(w http.ResponseWriter, r *http.Request) {
	if h.deps.Postgres == nil {
		httpserver.WriteJSON(w, http.StatusOK, postgresHealthResponse{Breaches: []string{}})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), postgresHealthTimeout)
	defer cancel()
	health, err := h.deps.Postgres.PostgresHealth(ctx)
	if err != nil {
		httpserver.HandleServiceError(w, r, err)
		return
	}
	breaches := []string{}
	for _, b := range health.Breaches() {
		breaches = append(breaches, string(b))
	}
	httpserver.WriteJSON(w, http.StatusOK, postgresHealthResponse{
		Enabled:         true,
		CheckedAtMs:     h.now().UTC().UnixMilli(),
		WALBytes:        health.WALBytes,
		ArchiveReady:    health.ArchiveReady,
		ArchiverFailing: health.ArchiverFailing,
		Limits: postgresLimitsDTO{
			WALBytes:     domain.MaxPostgresWALBytes,
			ArchiveReady: domain.MaxPostgresArchiveReady,
		},
		Breaches: breaches,
	})
}

func (h *Handler) serveDiscographyQuality(w http.ResponseWriter, r *http.Request) {
	windowDays, ok := httpserver.QueryInt(w, r, "window_days", defaultQualityWindowDays, 1, maxQualityWindowDays, apierror.CodeObserveInvalidWindowDays)
	if !ok {
		return
	}
	groupBy, err := groupByFromQuery(httpserver.QueryString(r, "by"))
	if err != nil {
		httpserver.HandleServiceError(w, r, err)
		return
	}
	resp := emptyDiscographyQualityResponse(windowDays, groupBy)
	if h.deps.Discography == nil {
		httpserver.WriteJSON(w, http.StatusOK, resp)
		return
	}
	since := h.now.UTC().AddDate(0, 0, -windowDays)
	queryCtx, cancel := context.WithTimeout(r.Context(), defaultQualityTimeout)
	defer cancel()
	result, err := queryDiscographyQuality(queryCtx, h.deps.Discography, since, groupBy, qualityLatestN)
	if err != nil {
		httpserver.HandleServiceError(w, r, err)
		return
	}
	resp.Cases = result.cases
	resp.SuspectRate = result.suspectRate
	resp.LastSampleAt = result.lastSample
	httpserver.WriteJSON(w, http.StatusOK, resp)
}

func (h *Handler) serveAcquisition(w http.ResponseWriter, r *http.Request) {
	httpserver.WriteJSON(w, http.StatusOK, readAcquisitionStatus(r.Context(), h.deps.Acquisition))
}

func (h *Handler) serveEval(w http.ResponseWriter, _ *http.Request) {
	if h.deps.Eval == nil {
		httpserver.WriteJSON(w, http.StatusOK, evalStatusDTO{Enabled: false, State: service.StateDisabled})
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, projectEvalStatus(h.deps.Eval.Status()))
}

func (h *Handler) serveMetricsLive(w http.ResponseWriter, _ *http.Request) {
	if h.deps.LiveMetrics == nil {
		httpserver.WriteJSON(w, http.StatusOK, struct{}{})
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, h.deps.LiveMetrics())
}

const rateStreamConnections = "stream-connections"

func operatorOnly() apispec.Option { return apispec.Auth(apispec.AuthOperator) }

func unlimited() apispec.Option { return apispec.Rate(apispec.RateNone) }

func (h *Handler) Register(r chi.Router) {
	apispec.Get(r, "/health", h.serveHealth, operatorOnly(), unlimited(), apispec.Returns[healthResponse](http.StatusOK), observeErrors())
	h.registerReads(r)
	h.registerStreams(r)
}

func (h *Handler) registerReads(r chi.Router) {
	apispec.Get(r, "/metrics/live", h.serveMetricsLive, operatorOnly(), unlimited(), apispec.Returns[liveMetricsResponse](http.StatusOK), observeErrors())
	apispec.Get(r, "/eval", h.serveEval, operatorOnly(), unlimited(), apispec.Returns[evalStatusDTO](http.StatusOK), observeErrors())
	apispec.Get(r, "/acquisition", h.serveAcquisition, operatorOnly(), unlimited(), apispec.Returns[acquisitionStatusDTO](http.StatusOK), observeErrors())
	apispec.Get(r, "/quality/discography", h.serveDiscographyQuality, apispec.Query[discographyQualityQuery](),
		operatorOnly(), unlimited(),
		apispec.Returns[discographyQualityResponse](http.StatusOK),
		observeErrors(apierror.CodeObserveInvalidGroupBy, apierror.CodeObserveInvalidWindowDays, apierror.CodeObserveQualityTimeout))
	apispec.Get(r, "/slis/client", h.serveClientSLI, apispec.Query[clientSLIQuery](),
		operatorOnly(), unlimited(),
		apispec.Returns[clientSLIResponse](http.StatusOK),
		observeErrors(apierror.CodeDiscoveryInvalidParam))
	apispec.Get(r, "/slos", h.serveSLOs, operatorOnly(), unlimited(), apispec.Returns[slosResponse](http.StatusOK), observeErrors())
	apispec.Get(r, "/postgres", h.servePostgresHealth, operatorOnly(), unlimited(),
		apispec.Returns[postgresHealthResponse](http.StatusOK), observeErrors())
}

func (h *Handler) registerStreams(r chi.Router) {
	apispec.Stream(r.With(auditStreamOpen), "/events/stream", h.streamEvents, eventStreamMedia, apispec.Frame[tapEventDTO](),
		operatorOnly(), apispec.Rate(rateStreamConnections),
		observeErrors(apierror.CodeObserveEventFeedDown, apierror.CodeObserveStreamLimit, apierror.CodeObserveStreamingUnsupported))
	apispec.Stream(r.With(auditStreamOpen), "/logs/stream", h.streamLogs, eventStreamMedia, apispec.Frame[logging.CapturedRecord](),
		operatorOnly(), apispec.Rate(rateStreamConnections),
		observeErrors(apierror.CodeObserveStreamUnavailable, apierror.CodeObserveStreamLimit, apierror.CodeObserveStreamingUnsupported))
}

func (h *Handler) untilShutdown(parent context.Context) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(parent)
	background.Go(ctx, "monitoring.sse_shutdown_panic", func() {
		select {
		case <-h.deps.Shutdown:
			cancel()
		case <-ctx.Done():
		}
	})
	return ctx, cancel
}

func (h *Handler) streamEvents(w http.ResponseWriter, r *http.Request) {
	if !h.hasLiveEventFeed() {
		httpserver.HandleServiceError(w, r, errEventFeedUnavailable)
		return
	}
	ch, cancel, err := h.deps.Events.Subscribe()
	if err != nil {
		rejectSubscription(w, r, "events", err, service.ErrTooManySubscribers)
		return
	}
	defer cancel()
	ctx, stop := h.untilShutdown(r.Context())
	defer stop()
	streamSSE(h.now, h.newTicker, w, r.WithContext(ctx), ch, h.streams)
}

func (h *Handler) hasLiveEventFeed() bool {
	return h.deps.Events != nil && h.deps.Events.Available()
}

func (h *Handler) streamLogs(w http.ResponseWriter, r *http.Request) {
	if h.deps.Logs == nil {
		httpserver.HandleServiceError(w, r, streamUnavailable("logs"))
		return
	}
	ch, cancel, err := h.deps.Logs.Subscribe()
	if err != nil {
		rejectSubscription(w, r, "logs", err, logging.ErrTooManySubscribers)
		return
	}
	defer cancel()
	ctx, stop := h.untilShutdown(r.Context())
	defer stop()
	streamSSE(h.now, h.newTicker, w, r.WithContext(ctx), ch, h.streams)
}
