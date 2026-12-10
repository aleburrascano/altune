package wiring

import (
	"altune/api/app/internal/jobs"
	"altune/api/platform/monitoring"
	"altune/api/platform/requestmetrics"
	"altune/api/shared/config"
	"altune/api/shared/telemetry"
	"context"
	"net/http"
)

type (
	Handles  = handles
	Assembly = composed
)

var (
	Assemble        = assemble
	ClientEventSink = clientEventSink
	NewAlertMonitor = newAlertMonitor
	NewEvalMeter    = newEvalMeter
	SearchBaseDeps  = searchBaseDeps
)

type AuthSurface struct{ a *Module }

func NewAuthSurface(cfg *config.Config) AuthSurface { return AuthSurface{a: New(Deps{Config: cfg})} }

func (s AuthSurface) Wrap(ctx context.Context, api http.Handler, transport http.RoundTripper) (http.Handler, error) {
	return s.a.authWiring.withAuth(ctx, api, transport)
}

func (s AuthSurface) Close() { s.a.authWiring.closeAuthPool() }

func LiveSourcesOf(metrics *telemetry.Registry, latency *requestmetrics.Registry) monitoring.LiveSources {
	o := &observeWiring{infra: infra{metrics: metrics, latency: latency, jobs: &jobs.Runner{}}}
	return o.liveSources()
}
