package playback

import (
	"altune/api/playback/internal/adapters/handler"
	playbacktelemetry "altune/api/playback/internal/adapters/telemetry"
	"altune/api/playback/internal/domain"
	"altune/api/playback/internal/ports"
	"altune/api/playback/internal/wiring"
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
