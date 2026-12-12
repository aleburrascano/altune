package wiring

import (
	"altune/api/app/internal/adapters/monitoringfromauth"
	"altune/api/app/internal/adapters/monitoringfromdownload"
	"altune/api/app/internal/adapters/monitoringfromjobs"
	"altune/api/app/internal/adapters/monitoringfromleader"
	"altune/api/app/internal/adapters/monitoringfromlibrary"
	"altune/api/app/internal/adapters/monitoringfromplayback"
	"altune/api/app/internal/adapters/monitoringfromrequestmetrics"
	"altune/api/app/internal/adapters/monitoringfromsearch"
	"altune/api/app/internal/jobs"
	"altune/api/app/internal/server"
	"altune/api/download"
	"altune/api/platform/auth"
	"altune/api/platform/monitoring"
	"altune/api/platform/requestmetrics"
	"altune/api/search"
	"altune/api/shared/clock"
	"altune/api/shared/database"
	"altune/api/shared/events"
	"altune/api/shared/logging"
	"altune/api/shared/telemetry"
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

func authMiddleware(verifier auth.TokenVerifier, metrics *telemetry.Registry) func(http.Handler) http.Handler {
	return auth.MustMiddleware(verifier, clock.Now, auth.NewAuthMetrics(metrics), auth.DefaultFailureLimits)
}

type observeWiring struct {
	infra
	probes        monitoring.Probes
	download      *download.Module
	eventBus      *events.InProcessBus
	eventTap      *monitoring.EventTap
	logRing       *logging.RingBuffer
	lifecycleDone <-chan struct{}
	searchWiring  *searchWiring
	alertMonitor  *monitoring.AlertMonitor
	eventFeed     *monitoring.EventFeed
	evalMeter     *monitoring.EvalMeter
	sloEval       *monitoring.SLOEvaluator
	refusals      *monitoring.RefusalCounter
	refusalStore  monitoring.RefusalStore
}

func (a *observeWiring) dependencyHealth(ctx context.Context) monitoring.DependencyHealth {
	return monitoring.CheckDependencies(ctx, clock.Now, a.probes, monitoring.DefaultProbeTimeout)
}

const alertCheckInterval = 30 * time.Second

func (a *observeWiring) startAlertMonitor(ctx context.Context) error {
	notifier := monitoring.NewAlertNotifier(ctx, alertNotifierSettings(a.cfg))
	if err := a.startSLOEvaluator(ctx); err != nil {
		return err
	}
	conditions, err := a.alertConditions(monitoringfromsearch.NewCoverageEvents(search.NewPostgresEventStore(a.pool, clock.Now)))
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

const (
	sloRollupInterval         = time.Hour
	routeOutcomeFlushInterval = time.Minute
)

func (a *observeWiring) startSLOEvaluator(ctx context.Context) error {
	if !a.cfg.Capabilities().HasSLOEval() {
		return nil
	}
	outcomes := requestmetrics.NewPostgresOutcomeStore(a.pool)
	flusher, err := requestmetrics.NewFlusher(a.latency, outcomes, clock.Now)
	if err != nil {
		return fmt.Errorf("route outcome flush: %w", err)
	}
	a.jobs.EveryInstance(ctx, jobs.RouteOutcomeFlush, routeOutcomeFlushInterval, jobs.WarnOnFailure(jobs.RouteOutcomeFlush, flusher.Flush))
	evaluator, err := monitoring.NewSLOEvaluator(monitoring.NewPostgresSLOStore(a.pool), monitoringfromrequestmetrics.NewRouteOutcomes(outcomes), clock.Now)
	if err != nil {
		return fmt.Errorf("slo eval: %w", err)
	}
	a.sloEval = evaluator
	a.jobs.Ticker(jobs.SLOLive, monitoring.SLOLiveInterval, jobs.WarnOnFailure(jobs.SLOLive, evaluator.Live))
	a.jobs.Ticker(jobs.SLORollup, sloRollupInterval, jobs.WarnOnFailure(jobs.SLORollup, evaluator.Rollup))
	return nil
}

func (a *observeWiring) sloReports() monitoring.SLOReportReader {
	if a.sloEval == nil {
		return nil
	}
	return a.sloEval
}

func newAlertMonitor(notifier monitoring.AlertNotifier, interval time.Duration, conditions []monitoring.Condition) (*monitoring.AlertMonitor, error) {
	monitor, err := monitoring.NewAlertMonitor(notifier, interval, clock.Now, conditions...)
	if err != nil {
		return nil, fmt.Errorf("alert monitor: %w", err)
	}
	return monitor, nil
}

func (a *observeWiring) postgresHealth() monitoring.PostgresHealthReader {
	if !a.cfg.PostgresHealthEnabled {
		return nil
	}
	return monitoring.NewPostgresHealthStore(a.pool)
}

func (a *observeWiring) alertConditions(coverage monitoring.CoverageEvents) ([]monitoring.Condition, error) {
	r0, err := monitoring.AlertConditions(monitoring.AlertSources{
		SLO:              a.sloEval,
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

func (a *observeWiring) alertableJobHealth() monitoring.JobHealthReader {
	var names []string
	for _, name := range jobs.AlertableJobs() {
		names = append(names, string(name))
	}
	return monitoringfromjobs.NewJobHealth(names, func(name string) monitoringfromjobs.Control {
		return a.jobs.Control(jobs.Name(name))
	})
}

func (a *observeWiring) wireObserve(ctx context.Context, r *chi.Mux, verifier auth.TokenVerifier, tap *monitoring.EventTap) error {
	if err := a.startObserveSources(ctx, tap); err != nil {
		return err
	}
	deps := monitoring.Deps{
		SLOs:        a.sloReports(),
		Coverage:    monitoring.NewPostgresCoverageReader(a.pool, clock.Now),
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

func (a *observeWiring) startObserveSources(ctx context.Context, tap *monitoring.EventTap) error {
	a.eventFeed = monitoring.NewEventFeed()
	a.eventFeed.Start(ctx, tap)
	meter, err := newEvalMeter(a.jobs, a.evalMeterRunner())
	if err != nil {
		return err
	}
	a.evalMeter = meter
	a.jobs.Ticker(jobs.EvalMeter, monitoring.EvalMeterInterval, meter.Pass)
	refusalFlusher, err := monitoring.NewRefusalFlusher(a.refusals, a.refusalStore)
	if err != nil {
		return fmt.Errorf("telemetry refusal flush: %w", err)
	}
	a.jobs.EveryInstance(ctx, jobs.TelemetryRefusalFlush, routeOutcomeFlushInterval, jobs.WarnOnFailure(jobs.TelemetryRefusalFlush, refusalFlusher.Flush))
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

func (a *observeWiring) observeAcquisition() monitoring.AcquisitionReader {
	if !a.download.On() {
		return nil
	}
	return monitoringfromdownload.NewAcquisitionReader(a.download.Scheduler())
}

func (a *observeWiring) liveSources() monitoring.LiveSources {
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

func (a *observeWiring) evalMeterRunner() monitoring.EvalMeterRunner {
	return monitoringfromsearch.NewEvalMeterRunner(a.searchWiring.buildEvalRunner())
}
