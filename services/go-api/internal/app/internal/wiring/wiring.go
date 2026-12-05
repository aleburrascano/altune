package wiring

import (
	"altune/go-api/internal/app/internal/jobs"
	"altune/go-api/internal/app/internal/server"
	"altune/go-api/internal/app/internal/shutdown"
	"altune/go-api/internal/download"
	"altune/go-api/internal/platform/leader"
	"altune/go-api/internal/platform/monitoring"
	"altune/go-api/internal/platform/requestmetrics"
	"altune/go-api/internal/playback"
	"altune/go-api/internal/search"
	"altune/go-api/internal/shared/background"
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/config"
	"altune/go-api/internal/shared/database"
	"altune/go-api/internal/shared/events"
	"altune/go-api/internal/shared/logging"
	sharedRedis "altune/go-api/internal/shared/redis"
	"altune/go-api/internal/shared/telemetry"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"
	goredis "github.com/redis/go-redis/v9"
)

const eventIDFloorFile = "altune-event-id-floor"

var buildCommit = "unknown"

func BuildCommit() string { return buildCommit }

type Module struct {
	cfg           *config.Config
	pool          *pgxpool.Pool
	authPool      *pgxpool.Pool
	probes        monitoring.Probes
	redisClient   *goredis.Client
	download      *download.Module
	evalSearch    *search.SearchService
	eventBus      *events.InProcessBus
	eventTap      *monitoring.EventTap
	clientEvents  monitoring.ClientEventStore
	alertMonitor  *monitoring.AlertMonitor
	logRing       *logging.RingBuffer
	latency       *requestmetrics.Registry
	metrics       *telemetry.Registry
	eventFeed     *monitoring.EventFeed
	evalMeter     *monitoring.EvalMeter
	lifecycleDone <-chan struct{}

	jobs jobs.Runner

	background *background.Tracker
}

type Deps struct {
	Config  *config.Config
	LogRing *logging.RingBuffer
}

func New(deps Deps) *Module {
	return &Module{
		cfg:     deps.Config,
		logRing: deps.LogRing,
		latency: requestmetrics.New(),
		metrics: telemetry.NewRegistry(),
		jobs:    jobs.Runner{Now: clock.Now, NewTicker: clock.NewTicker},
	}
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
	assembly.app.closeAuthPool()
	slog.InfoContext(ctx, "shutdown complete")
	if serveErr != nil {
		return fmt.Errorf("serve: %w", serveErr)
	}
	return nil
}

type handles struct {
	Pool      *pgxpool.Pool
	Redis     *goredis.Client
	Transport http.RoundTripper
	Tracker   *background.Tracker
	LogRing   *logging.RingBuffer
	Metrics   *telemetry.Registry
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

func (s *composed) Jobs() *jobs.Runner { return &s.app.jobs }

func (s *composed) Shutdown(ctx context.Context) []shutdown.Outcome {
	return s.app.runShutdownSequence(ctx)
}

func (a *Module) attach(ctx context.Context, h handles) {
	a.pool = h.Pool
	a.clientEvents = monitoring.NewPostgresClientEventStore(h.Pool)
	a.probes.DB = h.Pool.Ping
	a.redisClient = h.Redis
	if h.Redis != nil {
		a.probes.Redis = func(ctx context.Context) error { return h.Redis.Ping(ctx).Err() }
	}
	a.background = h.Tracker
	if h.Metrics != nil {
		a.metrics = h.Metrics
	}
	a.lifecycleDone = ctx.Done()
}

func (a *Module) compose(ctx context.Context, transport http.RoundTripper) (http.Handler, error) {
	verifier, err := a.connectAuth(ctx)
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
	clientEventRoutes, err := monitoring.NewClientEventRoutes(a.clientEvents, clientEventSink(a.cfg), clock.Now)
	if err != nil {
		return nil, fmt.Errorf("client events: %w", err)
	}
	r, err := a.mountRoutes(verifier, f.catalog, f.playback.Routes(), f.discovery, clientEventRoutes)
	if err != nil {
		return nil, err
	}
	if err := a.startAlertMonitor(ctx); err != nil {
		return nil, err
	}
	if err := a.wireObserve(ctx, r, verifier, a.eventTap); err != nil {
		return nil, err
	}
	a.startCatalogJobs(ctx, f.catalog, f.playback, f.discovery)

	election, err := jobs.NewElection(leader.AdaptLocks(database.NewAdvisoryLocks(a.pool).Acquire))
	if err != nil {
		return nil, fmt.Errorf("background election: %w", err)
	}
	a.jobs.Lead(ctx, election)
	return a.withAuth(ctx, r, transport)
}

func (a *Module) openEventBus(ctx context.Context) error {
	a.eventBus = events.NewInProcessBus(ctx, clock.Now, filepath.Join(os.TempDir(), eventIDFloorFile))
	tap, err := monitoring.NewEventTap(a.eventBus, clock.Now)
	if err != nil {
		return fmt.Errorf("event tap: %w", err)
	}
	a.eventTap = tap
	return nil
}

type features struct {
	discovery *search.Module
	catalog   catalogWiring
	playback  *playback.Module
}

func (a *Module) wireFeatures(ctx context.Context, transport http.RoundTripper) (features, error) {
	disc, err := search.New(ctx, a.discoveryDeps(ctx, transport))
	if err != nil {
		return features{}, fmt.Errorf("discovery: %w", err)
	}
	a.keepSearches(disc)
	a.startDiscoveryBackgroundJobs(ctx, disc)
	cat, err := a.wireCatalog(ctx, transport, a.eventTap, disc)
	if err != nil {
		return features{}, fmt.Errorf("catalog: %w", err)
	}
	a.download = cat.download
	if err := a.applyStartupSwitches(ctx); err != nil {
		return features{}, fmt.Errorf("startup switches: %w", err)
	}
	playbackModule, err := a.wirePlayback(cat.trackRepo)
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
	if a.cfg.AcquisitionPaused && a.download.On() {
		a.download.Scheduler().Pause()
		slog.InfoContext(ctx, "acquisition started paused")
	}
	if err := a.applyDisabledJobs(ctx); err != nil {
		return err
	}
	return nil
}
