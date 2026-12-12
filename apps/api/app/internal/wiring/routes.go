package wiring

import (
	"altune/api/app/internal/server"
	"altune/api/platform/auth"
	"altune/api/platform/eventstream"
	"altune/api/platform/monitoring"
	"altune/api/playback"
	"altune/api/search"
	"altune/api/shared/clock"
	"altune/api/shared/events"
	"altune/api/shared/httpserver"
	"altune/api/shared/telemetry"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

const (
	apiWriteTimeout   = 60 * time.Second
	apiRequestTimeout = 50 * time.Second
)

type routing struct {
	infra
	eventBus      *events.InProcessBus
	lifecycleDone <-chan struct{}
	observeWiring *observeWiring
	refusals      *monitoring.RefusalCounter
}

func (a *routing) mountRoutes(
	verifier auth.TokenVerifier,
	cat catalogWiring,
	playbackRoutes playback.Routes,
	discovery *search.Module,
	clientEventRoutes http.Handler,
	openEventRoutes http.Handler,
) (*chi.Mux, error) {
	r, err := a.newRouter(apiWriteTimeout)
	if err != nil {
		return nil, err
	}
	discoveryRoutes := discovery.Routes()
	stream, err := eventstream.New(eventstream.Deps{
		Now:           clock.Now,
		NewTicker:     clock.NewTicker,
		Bus:           a.eventBus,
		MaxConnsTotal: a.cfg.SSEMaxConns,
		Shutdown:      a.lifecycleDone,
	})
	if err != nil {
		return nil, fmt.Errorf("event stream: %w", err)
	}
	downloadRoutes := cat.download.Routes()

	requireAuth := authMiddleware(verifier, a.metrics)

	r.Method(http.MethodGet, "/health", monitoring.NewHealthEndpoint(a.observeWiring.dependencyHealth, buildCommit, clock.Now))
	server.MountV1(r, apiRequestTimeout, server.V1Routes{
		Bounded: func(r chi.Router) {
			r.Use(httpserver.ObserveRoutes(monitoring.NewRefusalObserver(a.refusals)))
			discovery.PublicRoutes(r)
			r.Mount("/public/telemetry", openEventRoutes)

			r.Group(func(r chi.Router) {
				r.Use(requireAuth)

				cat.libraryRoutes.Bounded(r)
				downloadRoutes.Bounded(r)
				playbackRoutes.Bounded(r)
				discoveryRoutes.Bounded(r)
				r.Mount("/telemetry", clientEventRoutes)
			})
		},
		LongLived: func(r chi.Router) {
			r.Use(requireAuth)

			cat.libraryRoutes.LongLived(r)
			downloadRoutes.LongLived(r)
			playbackRoutes.LongLived(r)
			discoveryRoutes.LongLived(r)
			stream.LongLived(r)
		},
	})

	return r, nil
}

func (a *routing) newRouter(writeTimeout time.Duration) (*chi.Mux, error) {
	spelling, err := httpserver.NewCodeSpelling(telemetry.AppVersionHeader, a.cfg.CurrentErrorCodesMinAppVersion)
	if err != nil {
		return nil, fmt.Errorf("CURRENT_ERROR_CODES_MIN_APP_VERSION: %w", err)
	}
	return server.BuildRouter(server.RouterSettings{
		WriteTimeout: writeTimeout,
		CORSOrigins:  a.cfg.CORSOrigins,
		Development:  a.cfg.Environment().IsDevelopment(),
		Latency:      a.latency,
		CodeSpelling: spelling,
	}), nil
}
