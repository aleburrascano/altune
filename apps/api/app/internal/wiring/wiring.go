package wiring

import (
	"altune/api/app/internal/adapters/leaderfromdatabase"
	"altune/api/app/internal/jobs"
	"altune/api/app/internal/server"
	"altune/api/app/internal/shutdown"
	"altune/api/download"
	platformauth "altune/api/platform/auth"
	"altune/api/platform/monitoring"
	"altune/api/platform/requestmetrics"
	"altune/api/playback"
	"altune/api/search"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/config"
	"altune/api/shared/database"
	"altune/api/shared/events"
	"altune/api/shared/logging"
	"altune/api/shared/telemetry"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	sharedRedis "altune/api/shared/redis"

	"github.com/jackc/pgx/v5/pgxpool"
	goredis "github.com/redis/go-redis/v9"
)

const eventIDFloorFile = "altune-event-id-floor"

var buildCommit = "unknown"

func BuildCommit() string { return buildCommit }

type infra struct {
	cfg            *config.Config
	pool           *pgxpool.Pool
	redisClient    *goredis.Client
	requestMetrics *requestmetrics.Module
	metrics        *telemetry.Registry
	jobs           *jobs.Runner
	background     *background.Tracker
}

type Module struct {
	infra
	probes        monitoring.Probes
	download      *download.Module
	eventBus      *events.InProcessBus
	eventTap      *monitoring.EventTap
	clientEvents  monitoring.ClientEventStore
	openEvents    monitoring.OpenClientEventStore
	refusalStore  monitoring.RefusalStore
	refusals      *monitoring.RefusalCounter
	logRing       *logging.RingBuffer
	lifecycleDone <-chan struct{}
	election      jobs.Election

	authWiring     *authWiring
	downloadWiring *downloadWiring
	jobStarter     *jobStarter
	libraryWiring  *libraryWiring
	observeWiring  *observeWiring
	playbackWiring *playbackWiring
	routing        *routing
	searchWiring   *searchWiring
	shutdownPlan   *shutdownPlan
}

func (a *Module) bindFeatures() {
	a.authWiring = &authWiring{infra: a.infra, probes: &a.probes}
	a.downloadWiring = &downloadWiring{infra: a.infra}
	a.jobStarter = &jobStarter{infra: a.infra, clientEvents: a.clientEvents, openEvents: a.openEvents, refusalStore: a.refusalStore}
	a.libraryWiring = &libraryWiring{infra: a.infra, downloadWiring: a.downloadWiring}
	a.playbackWiring = &playbackWiring{infra: a.infra}
	a.searchWiring = &searchWiring{infra: a.infra}
}

func (a *Module) bindOperations() {
	a.observeWiring = &observeWiring{
		infra: a.infra, probes: a.probes, download: a.download, eventBus: a.eventBus, eventTap: a.eventTap,
		logRing: a.logRing, lifecycleDone: a.lifecycleDone, searchWiring: a.searchWiring,
		refusals: a.refusals, refusalStore: a.refusalStore,
	}
	a.routing = &routing{infra: a.infra, eventBus: a.eventBus, lifecycleDone: a.lifecycleDone, observeWiring: a.observeWiring, refusals: a.refusals}
	a.shutdownPlan = &shutdownPlan{infra: a.infra, download: a.download, observeWiring: a.observeWiring}
}

type Deps struct {
	Config  *config.Config
	LogRing *logging.RingBuffer
}

func New(deps Deps) *Module {
	a := &Module{
		infra: infra{
			cfg:     deps.Config,
			metrics: telemetry.NewRegistry(),
			jobs:    &jobs.Runner{Now: clock.Now, NewTicker: clock.NewTicker},
		},
		logRing: deps.LogRing,
	}
	a.bindFeatures()
	return a
}

func (a *Module) Run(ctx context.Context) error {
	ctx, cancel := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer cancel()
	pool, err := database.NewPool(ctx, a.cfg.DatabaseURL, a.cfg.DBPoolMaxConns)
	if err != nil {
		return fmt.Errorf("database: %w", err)
	}
	redisClient := sharedRedis.NewClient(ctx, a.cfg.RedisURL, a.cfg.RedisPoolSize)
	tracker, err := NewTracker(a.cfg)
	if err != nil {
		return err
	}
	metrics := telemetry.NewRegistry()
	transport, err := NewProviderTransport(metrics)
	if err != nil {
		return fmt.Errorf("new: %w", err)
	}
	assembly, err := assemble(ctx, a.cfg, handles{Pool: pool, Redis: redisClient, Transport: transport, Tracker: tracker, LogRing: a.logRing, Metrics: metrics})
	if err != nil {
		return err
	}
	serveErr := server.Serve(ctx, server.NewHTTPServer(fmt.Sprintf("%s:%d", a.cfg.Host, a.cfg.Port), assembly.Handler()))
	cancel()
	slog.InfoContext(ctx, "waiting for background tasks")
	shutdownCtx, endShutdown := background.DetachCancelable(ctx)
	defer endShutdown()
	outcomes := assembly.Shutdown(shutdownCtx)
	shutdown.CloseDatastores(ctx, outcomes, shutdown.Datastores{Pool: pool, Redis: redisClient})
	assembly.app.authWiring.closeAuthPool()
	slog.InfoContext(ctx, "shutdown complete")
	if serveErr != nil {
		return fmt.Errorf("serve: %w", serveErr)
	}
	return nil
}

type handles struct {
	Pool       *pgxpool.Pool
	Redis      *goredis.Client
	Transport  http.RoundTripper
	Tracker    *background.Tracker
	LogRing    *logging.RingBuffer
	Metrics    *telemetry.Registry
	Election   jobs.Election
	NewTicker  clock.TickerFunc
	RefusalNow clock.Func
}

func (h handles) refusalNow() clock.Func {
	if h.RefusalNow == nil {
		return clock.Now
	}
	return h.RefusalNow
}

func NewTracker(cfg *config.Config) (*background.Tracker, error) {
	tracker, err := background.NewTracker(background.TrackerLimits{MaxInFlight: cfg.BackgroundMaxInFlight})
	if err != nil {
		return nil, fmt.Errorf("background tracker: %w", err)
	}
	return tracker, nil
}

type composed struct {
	app     *Module
	handler http.Handler
}

func assemble(ctx context.Context, cfg *config.Config, h handles) (*composed, error) {
	if h.Pool == nil {
		return nil, errors.New("assemble: Handles.Pool is required: the leader election, the stores and /health all use it")
	}
	if h.Transport == nil {
		return nil, errors.New("assemble: Handles.Transport is required, so provider calls never fall back to an unguarded transport")
	}
	if h.Tracker == nil {
		return nil, errors.New("assemble: Handles.Tracker is required: it bounds, counts and drains every detached task, and shutdown drains it before the datastores close")
	}
	a := New(Deps{Config: cfg, LogRing: h.LogRing})
	a.attach(ctx, h)
	handler, err := a.compose(ctx, h.Transport)
	if err != nil {
		return nil, err
	}
	return &composed{app: a, handler: handler}, nil
}

func (s *composed) Handler() http.Handler { return s.handler }

func (s *composed) Jobs() *jobs.Runner { return s.app.jobs }

func (s *composed) Shutdown(ctx context.Context) []shutdown.Outcome {
	return s.app.shutdownPlan.runShutdownSequence(ctx)
}

func (a *Module) attach(ctx context.Context, h handles) {
	a.pool = h.Pool
	if h.Metrics != nil {
		a.metrics = h.Metrics
	}
	a.requestMetrics = requestmetrics.New(requestmetrics.Deps{Now: clock.Now, Database: requestmetrics.NewDatabase(h.Pool), Metrics: a.metrics, CarriedToken: platformauth.CarriedToken})
	a.clientEvents = monitoring.NewPostgresClientEventStore(h.Pool)
	a.openEvents = monitoring.NewPostgresOpenClientEventStore(h.Pool)
	a.refusalStore = monitoring.NewPostgresRefusalStore(h.Pool)
	a.refusals = monitoring.NewRefusalCounter(h.refusalNow())
	a.probes.DB = h.Pool.Ping
	a.redisClient = h.Redis
	if h.Redis != nil {
		a.probes.Redis = func(ctx context.Context) error { return h.Redis.Ping(ctx).Err() }
	}
	a.background = h.Tracker
	a.election = h.Election
	if h.NewTicker != nil {
		a.jobs.NewTicker = h.NewTicker
	}
	a.lifecycleDone = ctx.Done()
	a.bindFeatures()
}

func (a *Module) compose(ctx context.Context, transport http.RoundTripper) (http.Handler, error) {
	verifier, err := a.authWiring.connectAuth(ctx)
	if err != nil {
		return nil, err
	}
	if err := a.openEventBus(ctx); err != nil {
		return nil, err
	}
	if err := a.applyDisabledJobs(ctx); err != nil {
		return nil, fmt.Errorf("startup switches: %w", err)
	}
	f, err := a.wireFeatures(ctx, transport)
	if err != nil {
		return nil, err
	}
	a.bindOperations()
	clientEventRoutes, err := monitoring.NewClientEventRoutes(a.clientEvents, clientEventSink(a.cfg), clock.Now)
	if err != nil {
		return nil, fmt.Errorf("client events: %w", err)
	}
	openEventRoutes, err := monitoring.NewOpenEventRoutes(a.openEvents, clock.Now)
	if err != nil {
		return nil, fmt.Errorf("open client events: %w", err)
	}
	r, err := a.routing.mountRoutes(verifier, f.catalog, f.playback.Routes(), f.discovery, clientEventRoutes, openEventRoutes)
	if err != nil {
		return nil, err
	}
	if err := a.observeWiring.startAlertMonitor(ctx); err != nil {
		return nil, err
	}
	if err := a.observeWiring.wireObserve(ctx, r, verifier, a.eventTap); err != nil {
		return nil, err
	}
	a.jobStarter.startCatalogJobs(ctx, f.catalog, f.playback, f.discovery)

	election, err := a.backgroundElection()
	if err != nil {
		return nil, err
	}
	a.jobs.Lead(ctx, election)
	return a.authWiring.withAuth(ctx, r, transport)
}

func (a *Module) backgroundElection() (jobs.Election, error) {
	if a.election != nil {
		return a.election, nil
	}
	election, err := jobs.NewElection(jobs.ElectionDeps{
		Locks:   leaderfromdatabase.NewLockStore(database.NewAdvisoryLocks(a.pool)),
		Key:     jobs.BackgroundLockKey,
		Logger:  slog.Default(),
		Metrics: a.metrics,
	})
	if err != nil {
		return nil, fmt.Errorf("background election: %w", err)
	}
	return election, nil
}

func (a *Module) openEventBus(ctx context.Context) error {
	a.eventBus = events.NewInProcessBus(ctx, clock.Now, filepath.Join(os.TempDir(), eventIDFloorFile))
	tap, err := monitoring.NewEventTap(a.eventBus, clock.Now)
	if err != nil {
		return fmt.Errorf("event tap: %w", err)
	}
	a.eventTap = tap
	a.searchWiring.eventTap = tap
	return nil
}

type features struct {
	discovery *search.Module
	catalog   catalogWiring
	playback  *playback.Module
}

func (a *Module) wireFeatures(ctx context.Context, transport http.RoundTripper) (features, error) {
	disc, err := search.New(ctx, a.searchWiring.discoveryDeps(ctx, transport))
	if err != nil {
		return features{}, fmt.Errorf("discovery: %w", err)
	}
	a.jobStarter.startDiscoveryBackgroundJobs(ctx, disc)
	cat, err := a.libraryWiring.wireCatalog(ctx, transport, a.eventTap, disc)
	if err != nil {
		return features{}, fmt.Errorf("catalog: %w", err)
	}
	a.download = cat.download
	if err := a.applyStartupSwitches(ctx); err != nil {
		return features{}, fmt.Errorf("startup switches: %w", err)
	}
	playbackModule, err := a.playbackWiring.wirePlayback(cat.trackRepo)
	if err != nil {
		return features{}, fmt.Errorf("playback: %w", err)
	}
	ownership, err := newOwnershipEnrichment(cat, a.background)
	if err != nil {
		return features{}, fmt.Errorf("ownership enrichment: %w", err)
	}
	if err := disc.AttachOwnership(ownership); err != nil {
		return features{}, fmt.Errorf("ownership enrichment: %w", err)
	}
	return features{discovery: disc, catalog: cat, playback: playbackModule}, nil
}

func (a *Module) applyDisabledJobs(ctx context.Context) error {
	if err := a.jobs.DisableAtStartup(ctx, a.cfg.DisabledJobs); err != nil {
		return fmt.Errorf("disable at startup: %w", err)
	}
	return nil
}

func (a *Module) applyStartupSwitches(ctx context.Context) error {
	if a.cfg.AcquisitionPaused {
		slog.InfoContext(ctx, "acquisition started paused")
	}
	if err := a.applyDisabledJobs(ctx); err != nil {
		return err
	}
	return nil
}
