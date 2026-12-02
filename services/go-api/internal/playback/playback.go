package playback

import (
	"altune/go-api/internal/playback/internal/adapters/handler"
	playbacktelemetry "altune/go-api/internal/playback/internal/adapters/telemetry"
	"altune/go-api/internal/playback/internal/domain"
	"altune/go-api/internal/playback/internal/ports"
	"altune/go-api/internal/playback/internal/wiring"
	"fmt"
)

type (
	TrackSource     = ports.TrackSource
	NowPlayingTrack = ports.NowPlayingTrack
	QueueSaveLimit  = handler.QueueSaveLimit
	Routes          = handler.Routes
	Deps            = wiring.Deps
	Module          = wiring.Module
)

var (
	ErrTrackSourceUnavailable  = domain.ErrTrackSourceUnavailable
	ErrNowPlayingTrackNotFound = domain.ErrNowPlayingTrackNotFound
	ReadSnapshot               = playbacktelemetry.ReadSnapshot
)

func New(d Deps) (*Module, error) {
	m, err := wiring.New(d)
	if err != nil {
		return nil, fmt.Errorf("build the playback module: %w", err)
	}
	return m, nil
}
