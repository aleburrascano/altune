package wiring

import (
	"altune/go-api/internal/app/internal/adapters/monitoringfromauth"
	"altune/go-api/internal/app/internal/adapters/monitoringfromdownload"
	"altune/go-api/internal/app/internal/adapters/monitoringfromjobs"
	"altune/go-api/internal/app/internal/adapters/monitoringfromleader"
	"altune/go-api/internal/app/internal/adapters/monitoringfromlibrary"
	"altune/go-api/internal/app/internal/adapters/monitoringfromplayback"
	"altune/go-api/internal/app/internal/adapters/monitoringfromrequestmetrics"
	"altune/go-api/internal/app/internal/adapters/monitoringfromsearch"
	"altune/go-api/internal/app/internal/jobs"
	"altune/go-api/internal/app/internal/server"
	"altune/go-api/internal/platform/auth"
	"altune/go-api/internal/platform/monitoring"
	"altune/go-api/internal/search"
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/config"
	"altune/go-api/internal/shared/database"
	"altune/go-api/internal/shared/random"
	"altune/go-api/internal/shared/telemetry"
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

func newAuthVerifier(ctx context.Context, cfg *config.Config, metrics *telemetry.Registry) (*auth.SupabaseJWTVerifier, error) {
	r0, err := auth.New(ctx, auth.Deps{
		JWKSURL:    cfg.SupabaseJWTJWKSURL,
		ProjectURL: cfg.SupabaseProjectURL,
		Audience:   cfg.SupabaseJWTAud,
		Now:        clock.Now,
		Jitter:     random.Real,
		Metrics:    auth.NewAuthMetrics(metrics),
		Revoker:    auth.NoopTokenRevoker(),
		Schedule:   auth.DefaultJWKSSchedule(),
	})
	if err != nil {
		return r0, fmt.Errorf("call failed: %w", err)
	}
	return r0, nil
}

func authMiddleware(verifier auth.TokenVerifier, metrics *telemetry.Registry) func(http.Handler) http.Handler {
	return auth.MustMiddleware(verifier, clock.Now, auth.NewAuthMetrics(metrics), auth.DefaultFailureLimits)
}

func (a *Module) connectAuth(ctx context.Context) (auth.TokenVerifier, error) {
	supaVerifier, err := newAuthVerifier(ctx, a.cfg, a.metrics)
	if err != nil {
		return nil, fmt.Errorf("auth: %w", err)
	}
	a.probes.Auth = supaVerifier.CheckHealth
	return supaVerifier, nil
}

func (a *Module) dependencyHealth(ctx context.Context) monitoring.DependencyHealth {
	return monitoring.CheckDependencies(ctx, clock.Now, a.probes, monitoring.DefaultProbeTimeout)
}

const alertCheckInterval = 30 * time.Second

func (a *Module) startAlertMonitor(ctx context.Context) error {
	notifier := monitoring.NewAlertNotifier(ctx, alertNotifierSettings(a.cfg))
	clientSLI, err := a.clientSLI()
	if err != nil {
		return err
	}
	conditions, err := a.alertConditions(monitoringfromsearch.NewCoverageEvents(search.NewPostgresEventStore(a.pool, clock.Now)), clientSLI)
	if err != nil {
		return err
	}
	monitor, err := newAlertMonitor(notifier, alertCheckInterval, conditions)
	if err != nil {
		return err
	}
	a.alertMonitor = monitor
	a.jobs.Ticker(jobs.AlertMonitor, alertCheckInterval, monitor.Pass)
	return nil
}

func newAlertMonitor(notifier monitoring.AlertNotifier, interval time.Duration, conditions []monitoring.Condition) (*monitoring.AlertMonitor, error) {
	monitor, err := monitoring.NewAlertMonitor(notifier, interval, clock.Now, conditions...)
	if err != nil {
		return nil, fmt.Errorf("alert monitor: %w", err)
	}
	return monitor, nil
}

func (a *Module) clientSLI() (monitoring.ClientSLIReader, error) {
	reader, err := monitoring.NewClientSLI(
		monitoring.NewPostgresClientEventStore(a.pool),
		monitoringfromsearch.NewAuthFailures(search.NewPostgresEventStore(a.pool, clock.Now)),
	)
	if err != nil {
		return nil, fmt.Errorf("client SLI: %w", err)
	}
	return reader, nil
}

func (a *Module) postgresHealth() monitoring.PostgresHealthReader {
	if !a.cfg.PostgresHealthEnabled {
		return nil
	}
	return monitoring.NewPostgresHealthStore(a.pool)
}

func (a *Module) alertConditions(coverage monitoring.CoverageEvents, clientSLI monitoring.ClientSLIReader) ([]monitoring.Condition, error) {
	r0, err := monitoring.AlertConditions(monitoring.AlertSources{
		ClientSLI:        clientSLI,
		PostgresHealth:   a.postgresHealth(),
		DependencyHealth: a.dependencyHealth,
		Coverage:         coverage,
		Sessions:         monitoringfromdownload.NewSourceSessions(a.download),
		Jobs:             a.alertableJobHealth(),
		Requests:         monitoringfromrequestmetrics.NewRequestLatency(a.latency),
		Clock:            clock.Now,
	})
	if err != nil {
		return r0, fmt.Errorf("conditions: %w", err)
	}
	return r0, nil
}

func (a *Module) alertableJobHealth() monitoring.JobHealthReader {
	var names []string
	for _, name := range jobs.AlertableJobs() {
		names = append(names, string(name))
	}
	return monitoringfromjobs.NewJobHealth(names, func(name string) monitoringfromjobs.Control {
		return a.jobs.Control(jobs.Name(name))
	})
}

func (a *Module) wireObserve(ctx context.Context, r *chi.Mux, verifier auth.TokenVerifier, tap *monitoring.EventTap) error {
	if err := a.startObserveSources(ctx, tap); err != nil {
		return err
	}
	clientSLI, err := a.clientSLI()
	if err != nil {
		return err
	}
	deps := monitoring.Deps{
		ClientSLI:   clientSLI,
		Postgres:    a.postgresHealth(),
		Now:         clock.Now,
		NewTicker:   clock.NewTicker,
		Health:      a.dependencyHealth,
		Logs:        a.logRing,
		Events:      a.eventFeed,
		Eval:        a.evalMeter,
		Acquisition: a.observeAcquisition(),
		LiveMetrics: monitoring.NewLiveMetrics(a.liveSources()),
		Discography: monitoringfromsearch.NewDiscographyQualityReader(search.NewPostgresEventStore(a.pool, clock.Now)),
		Shutdown:    a.lifecycleDone,
	}
	mountObserve(r, verifier, a.metrics, a.cfg.OverseerPrincipalID, monitoring.New(deps))
	return nil
}

func (a *Module) startObserveSources(ctx context.Context, tap *monitoring.EventTap) error {
	a.eventFeed = monitoring.NewEventFeed()
	a.eventFeed.Start(ctx, tap)
	meter, err := newEvalMeter(&a.jobs, a.evalMeterRunner())
	if err != nil {
		return err
	}
	a.evalMeter = meter
	a.jobs.Ticker(jobs.EvalMeter, monitoring.EvalMeterInterval, meter.Pass)
	return nil
}

func newEvalMeter(runner *jobs.Runner, run monitoring.EvalMeterRunner) (*monitoring.EvalMeter, error) {
	meter, err := monitoring.NewEvalMeter(clock.Now, run, runner.Control(jobs.EvalMeter).Disabled)
	if err != nil {
		return nil, fmt.Errorf("eval meter: %w", err)
	}
	return meter, nil
}

func mountObserve(r chi.Router, verifier auth.TokenVerifier, metrics *telemetry.Registry, principalID string, h *monitoring.Handler) {
	r.Route("/observe", func(or chi.Router) {
		or.Use(server.V1ResponseHeaders)
		or.Use(authMiddleware(verifier, metrics))
		or.Use(monitoring.OperatorGate(principalID))
		h.Register(or)
	})
}

func (a *Module) observeAcquisition() monitoring.AcquisitionReader {
	if !a.download.On() {
		return nil
	}
	return monitoringfromdownload.NewAcquisitionReader(a.download.Scheduler())
}

func (a *Module) liveSources() monitoring.LiveSources {
	return monitoring.LiveSources{
		Auth:         monitoringfromauth.NewSnapshot(a.metrics),
		Catalog:      monitoringfromlibrary.NewSnapshot(a.metrics),
		Playback:     monitoringfromplayback.NewSnapshot(a.metrics),
		Providers:    monitoringfromsearch.NewProviderSnapshot(a.metrics),
		Latency:      monitoringfromrequestmetrics.NewRequestLatency(a.latency),
		Leader:       monitoringfromleader.NewLeaderCounters(a.jobs.LeaderCounters),
		PoolStats:    func() database.PoolStats { return database.ReadPoolStats(a.pool) },
		Redis:        a.redisClient,
		EventBus:     a.eventBus,
		EventTap:     a.eventTap,
		EventFeed:    a.eventFeed,
		AlertMonitor: a.alertMonitor,
		Background:   a.background,
	}
}

func (a *Module) evalMeterRunner() monitoring.EvalMeterRunner {
	return monitoringfromsearch.NewEvalMeterRunner(a.buildEvalRunner())
}
