package wiring

import (
	"altune/api/app/internal/jobs"
	"altune/api/app/internal/shutdown"
	platformauth "altune/api/platform/auth"
	"altune/api/platform/monitoring"
	"altune/api/platform/requestmetrics"
	"altune/api/platform/requestmetrics/requestmetricstest"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/config"
	"altune/api/shared/telemetry"
	"context"
	"net/http"
	"time"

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

func requestMetricsNow() time.Time { return time.Date(2026, 12, 11, 10, 30, 0, 0, time.UTC) }

const SearchUnreleasedBuildInterval = searchUnreleasedBuildInterval

type AuthSurface struct{ a *Module }

func NewAuthSurface(cfg *config.Config) AuthSurface {
	a := New(Deps{Config: cfg})
	a.requestMetrics = requestmetricstest.New(requestmetricstest.Deps{Now: requestMetricsNow})
	a.bindFeatures()
	return AuthSurface{a: a}
}

func (s AuthSurface) Wrap(ctx context.Context, api http.Handler, transport http.RoundTripper) (http.Handler, error) {
	return s.a.authWiring.withAuth(ctx, api, transport)
}

func (s AuthSurface) Close() { s.a.authWiring.closeAuthPool() }

func SLOJobsRegistered(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool) ([]string, error) {
	runner := &jobs.Runner{Now: clock.Now, NewTicker: clock.NewTicker}
	o := &observeWiring{infra: infra{cfg: cfg, pool: pool, jobs: runner, requestMetrics: requestmetrics.New(requestmetrics.Deps{Now: requestMetricsNow, Database: requestmetrics.NewDatabase(pool), Metrics: telemetry.NewRegistry(), CarriedToken: platformauth.CarriedToken})}}
	if err := o.startSLOEvaluator(ctx); err != nil {
		return nil, err
	}
	var names []string
	for _, h := range runner.Health() {
		names = append(names, h.Name)
	}
	return names, nil
}

type OutcomeShutdown struct {
	observe *observeWiring
	cancel  context.CancelFunc
}

func neverTicks(time.Duration) (<-chan time.Time, func()) {
	return make(chan time.Time), func() {}
}

func StartRouteOutcomeFlush(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool, requestMetrics *requestmetrics.Module, tracker *background.Tracker) (*OutcomeShutdown, error) {
	ctx, cancel := context.WithCancel(ctx)
	runner := &jobs.Runner{Now: clock.Now, NewTicker: neverTicks}
	o := &observeWiring{infra: infra{cfg: cfg, pool: pool, jobs: runner, requestMetrics: requestMetrics, background: tracker}}
	if err := o.startSLOEvaluator(ctx); err != nil {
		cancel()
		return nil, err
	}
	return &OutcomeShutdown{observe: o, cancel: cancel}, nil
}

func (s *OutcomeShutdown) FirstFlushDone() bool {
	for _, h := range s.observe.jobs.Health() {
		if h.Name == string(jobs.RouteOutcomeFlush) {
			return !h.LastSuccess.IsZero()
		}
	}
	return false
}

func FinalOutcomeFlush(flush func(context.Context) error) func(context.Context) {
	plan := &shutdownPlan{observeWiring: &observeWiring{outcomeFlush: flush}}
	return plan.finalOutcomeFlush()
}

func (s *OutcomeShutdown) Shutdown(ctx context.Context) []shutdown.Outcome {
	s.cancel()
	plan := &shutdownPlan{infra: s.observe.infra, observeWiring: s.observe}
	return plan.runShutdownSequence(ctx)
}

func LiveSourcesOf(metrics *telemetry.Registry, requestMetrics *requestmetrics.Module) monitoring.LiveSources {
	o := &observeWiring{infra: infra{metrics: metrics, requestMetrics: requestMetrics, jobs: &jobs.Runner{}}}
	return o.liveSources()
}
