package wiring

import (
	"altune/api/playback/internal/adapters/cache"
	"altune/api/playback/internal/adapters/catalog"
	"altune/api/playback/internal/adapters/deezer"
	"altune/api/playback/internal/adapters/handler"
	"altune/api/playback/internal/adapters/persistence"
	"altune/api/playback/internal/ports"
	"altune/api/playback/internal/shell"
	"altune/api/shared/clock"
	"altune/api/shared/telemetry"
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	playbacktelemetry "altune/api/playback/internal/adapters/telemetry"

	goredis "github.com/redis/go-redis/v9"
)

var errDepsIncomplete = errors.New("playback: New needs a database, a metrics registry, a track source and a lyrics client")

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
	LyricsCalls             *http.Client
	Redis                   *goredis.Client
}

func (d Deps) validate() error {
	if d.DB == nil || d.Metrics == nil || d.Tracks == nil || d.LyricsCalls == nil {
		return errDepsIncomplete
	}
	return nil
}

type Module struct {
	routes  handler.Routes
	sweeper *shell.ErasureSweeper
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
	nowPlaying, err := shell.NewNowPlayingReader(guardedTracks)
	if err != nil {
		return nil, fmt.Errorf("build the now-playing reader: %w", err)
	}
	queues, err := shell.NewQueueService(queueStates, nowPlaying, clock.Now)
	if err != nil {
		return nil, fmt.Errorf("build the queue service: %w", err)
	}
	queueHandler, err := handler.NewQueueHandler(handler.QueueHandlerDeps{
		Service: queues, Limit: d.QueueSaveLimit, Clock: clock.Now, Metrics: metrics,
	})
	if err != nil {
		return nil, fmt.Errorf("build the queue handler: %w", err)
	}
	sweeper, err := shell.NewErasureSweeper(shell.ErasureSweeperDeps{
		Identities: identities, Queues: queues, Metrics: metrics, Reaper: queueStates, RunBudget: d.ErasureScanTimeout,
	})
	if err != nil {
		return nil, fmt.Errorf("build the erasure sweeper: %w", err)
	}
	lyricsHandler, err := newLyricsHandler(d, metrics)
	if err != nil {
		return nil, err
	}
	return &Module{routes: handler.NewRoutes(queueHandler, lyricsHandler), sweeper: sweeper}, nil
}

func newLyricsHandler(d Deps, metrics playbacktelemetry.RegistryPlaybackMetrics) (*handler.LyricsHandler, error) {
	source, err := deezer.NewLyricsSource(d.LyricsCalls, clock.Now)
	if err != nil {
		return nil, fmt.Errorf("build the deezer lyrics source: %w", err)
	}
	reader, err := shell.NewLyricsReader(source, cache.NewRedisLyricsCache(d.Redis), metrics)
	if err != nil {
		return nil, fmt.Errorf("build the lyrics reader: %w", err)
	}
	lyrics, err := handler.NewLyricsHandler(handler.LyricsHandlerDeps{Reader: reader, Clock: clock.Now, Metrics: metrics})
	if err != nil {
		return nil, fmt.Errorf("build the lyrics handler: %w", err)
	}
	return lyrics, nil
}

func (m *Module) Routes() handler.Routes { return m.routes }

func (m *Module) EraseDeletedUserData(ctx context.Context) error {
	if _, err := m.sweeper.Execute(ctx); err != nil {
		return fmt.Errorf("erase deleted user data: %w", err)
	}
	return nil
}
