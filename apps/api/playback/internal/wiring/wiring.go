package wiring

import (
	"altune/api/playback/internal/adapters/catalog"
	"altune/api/playback/internal/adapters/handler"
	"altune/api/playback/internal/adapters/persistence"
	"altune/api/playback/internal/ports"
	"altune/api/playback/internal/service"
	"altune/api/shared/clock"
	"altune/api/shared/telemetry"
	"context"
	"errors"
	"fmt"
	"time"

	playbacktelemetry "altune/api/playback/internal/adapters/telemetry"
)

var errDepsIncomplete = errors.New("playback: New needs a database, a metrics registry, a track source and positive lookup and erasure timeouts")

type database interface {
	persistence.QueueStateDB
	persistence.DeletedUserDataDB
}

type Deps struct {
	DB                      database
	Metrics                 *telemetry.Registry
	Tracks                  ports.TrackSource
	NowPlayingLookupTimeout time.Duration
	ErasureScanTimeout      time.Duration
	QueueSaveLimit          handler.QueueSaveLimit
}

func (d Deps) validate() error {
	if d.DB == nil || d.Metrics == nil || d.Tracks == nil || d.NowPlayingLookupTimeout <= 0 || d.ErasureScanTimeout <= 0 {
		return errDepsIncomplete
	}
	return nil
}

type Module struct {
	routes  handler.Routes
	sweeper *service.ErasureSweeper
}

func New(d Deps) (*Module, error) {
	if err := d.validate(); err != nil {
		return nil, err
	}
	metrics := playbacktelemetry.NewPlaybackMetrics(d.Metrics)
	queueStates, err := persistence.NewPostgresQueueStateRepository(d.DB, metrics, clock.Now)
	if err != nil {
		return nil, fmt.Errorf("build the queue state repository: %w", err)
	}
	identities, err := persistence.NewPostgresDeletedIdentityRepository(d.DB)
	if err != nil {
		return nil, fmt.Errorf("build the deleted identity repository: %w", err)
	}
	guardedTracks, err := catalog.NewGuardedSource(catalog.GuardedSourceDeps{
		Tracks: d.Tracks, Metrics: metrics, Clock: clock.Now, LookupTimeout: d.NowPlayingLookupTimeout,
	})
	if err != nil {
		return nil, fmt.Errorf("guard the track source: %w", err)
	}
	nowPlaying, err := service.NewNowPlayingReader(guardedTracks)
	if err != nil {
		return nil, fmt.Errorf("build the now-playing reader: %w", err)
	}
	queues, err := service.NewQueueService(queueStates, nowPlaying, clock.Now)
	if err != nil {
		return nil, fmt.Errorf("build the queue service: %w", err)
	}
	queueHandler, err := handler.NewQueueHandler(handler.QueueHandlerDeps{
		Service: queues, Limit: d.QueueSaveLimit, Clock: clock.Now, Metrics: metrics,
	})
	if err != nil {
		return nil, fmt.Errorf("build the queue handler: %w", err)
	}
	sweeper, err := service.NewErasureSweeper(service.ErasureSweeperDeps{
		Identities: identities, Queues: queues, Metrics: metrics, Reaper: queueStates, RunBudget: d.ErasureScanTimeout,
	})
	if err != nil {
		return nil, fmt.Errorf("build the erasure sweeper: %w", err)
	}
	return &Module{routes: handler.NewRoutes(queueHandler), sweeper: sweeper}, nil
}

func (m *Module) Routes() handler.Routes { return m.routes }

func (m *Module) EraseDeletedUserData(ctx context.Context) error {
	if _, err := m.sweeper.Execute(ctx); err != nil {
		return fmt.Errorf("erase deleted user data: %w", err)
	}
	return nil
}
