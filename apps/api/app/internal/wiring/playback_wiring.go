package wiring

import (
	"altune/api/app/internal/adapters/playbackfromlibrary"
	"altune/api/library"
	"altune/api/playback"
	"fmt"
)

type playbackWiring struct {
	infra
}

func (a *playbackWiring) wirePlayback(trackRepo *library.PostgresTrackRepository) (*playback.Module, error) {
	module, err := playback.New(playback.Deps{
		DB:                      a.pool,
		Metrics:                 a.metrics,
		Tracks:                  playbackfromlibrary.NewNowPlayingTracks(trackRepo),
		NowPlayingLookupTimeout: a.cfg.PlaybackNowPlayingLookupTimeout,
		ErasureScanTimeout:      a.cfg.PlaybackErasureScanTimeout,
		QueueSaveLimit:          playback.QueueSaveLimit{Every: a.cfg.PlaybackQueueRateEvery, Burst: a.cfg.PlaybackQueueRateBurst},
	})
	if err != nil {
		return nil, fmt.Errorf("build the playback module: %w", err)
	}
	return module, nil
}
