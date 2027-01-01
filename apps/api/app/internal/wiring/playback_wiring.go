package wiring

import (
	"altune/api/app/internal/adapters/playbackfromlibrary"
	"altune/api/library"
	"altune/api/platform/outbound"
	"altune/api/playback"
	"fmt"
	"net/http"
)

type playbackWiring struct {
	infra
}

func (a *playbackWiring) wirePlayback(trackRepo *library.PostgresTrackRepository, transport http.RoundTripper) (*playback.Module, error) {
	module, err := playback.New(playback.Deps{
		DB:                      a.pool,
		Metrics:                 a.metrics,
		Tracks:                  playbackfromlibrary.NewNowPlayingTracks(trackRepo),
		NowPlayingLookupTimeout: a.cfg.PlaybackNowPlayingLookupTimeout,
		ErasureScanTimeout:      a.cfg.PlaybackErasureScanTimeout,
		QueueSaveLimit:          playback.QueueSaveLimit{Every: a.cfg.PlaybackQueueRateEvery, Burst: a.cfg.PlaybackQueueRateBurst},
		LyricsCalls:             outbound.MustNewClient("playback-lyrics", outbound.Policy{Timeout: searchProviderTimeout, Retry: outbound.RetryByTransport, Breaker: outbound.BreakerNone}, transport),
		Redis:                   a.redisClient,
	})
	if err != nil {
		return nil, fmt.Errorf("build the playback module: %w", err)
	}
	return module, nil
}
