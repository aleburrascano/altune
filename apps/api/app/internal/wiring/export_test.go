package wiring

import (
	"altune/api/app/internal/jobs"
	"altune/api/platform/monitoring"
	"altune/api/platform/requestmetrics"
	"altune/api/shared/clock"
	"altune/api/shared/config"
	"altune/api/shared/telemetry"
	"context"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

type (
	Handles  = handles
	Assembly = composed
)

var (
	Assemble        = assemble
	ClientEventSink = clientEventSink
	NewAlertMonitor = newAlertMonitor
	SearchBaseDeps  = searchBaseDeps
)

type AuthSurface struct{ a *Module }

func NewAuthSurface(cfg *config.Config) AuthSurface { return AuthSurface{a: New(Deps{Config: cfg})} }

func (s AuthSurface) Wrap(ctx context.Context, api http.Handler, transport http.RoundTripper) (http.Handler, error) {
	return s.a.authWiring.withAuth(ctx, api, transport)
}

func (s AuthSurface) Close() { s.a.authWiring.closeAuthPool() }

func SLOJobsRegistered(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool) ([]string, error) {
	runner := &jobs.Runner{Now: clock.Now, NewTicker: clock.NewTicker}
	o := &observeWiring{infra: infra{cfg: cfg, pool: pool, jobs: runner, latency: requestmetrics.New(requestmetrics.Deps{Now: clock.Now})}}
	if err := o.startSLOEvaluator(ctx); err != nil {
		return nil, err
	}
	var names []string
	for _, h := range runner.Health() {
		names = append(names, h.Name)
	}
	return names, nil
}

func LiveSourcesOf(metrics *telemetry.Registry, latency *requestmetrics.Registry) monitoring.LiveSources {
	o := &observeWiring{infra: infra{metrics: metrics, latency: latency, jobs: &jobs.Runner{}}}
	return o.liveSources()
}
