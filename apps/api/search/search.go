package search

import (
	"altune/api/search/internal/adapters/handler"
	"altune/api/search/internal/adapters/persistence"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/ports"
	shellevent "altune/api/search/internal/shell/event"
	"altune/api/search/internal/wiring"
	"context"
	"fmt"

	searchtelemetry "altune/api/search/internal/adapters/telemetry"
)

type (
	ClientEventSink            = handler.ClientEventSink
	NoClientEvents             = handler.NoClientEvents
	FeaturedArtist             = find.FeaturedArtist
	OwnedTrack                 = ports.OwnedTrack
	OwnedTrackLister           = ports.OwnedTrackLister
	QueryCount                 = ports.QueryCount
	ISRCRecording              = ports.ISRCRecording
	MusicBrainzRecording       = ports.MusicBrainzRecording
	MusicBrainzRecordingDetail = ports.MusicBrainzRecordingDetail
	MusicBrainzRelease         = ports.MusicBrainzRelease
	MusicBrainzWorkRecording   = ports.MusicBrainzWorkRecording
	NoActivityFeed             = shellevent.NoopActivityFeed
	Deps                       = wiring.Deps
	ProviderSettings           = wiring.ProviderSettings
	SearchSettings             = wiring.SearchSettings
	Module                     = wiring.Module
)

var (
	DefaultDiscoveryRateLimits  = handler.DefaultDiscoveryRateLimits
	NewPostgresEventStore       = persistence.NewPostgresEventStore
	NewCountingTransport        = searchtelemetry.NewCountingTransport
	ReadProviderMetricsSnapshot = searchtelemetry.ReadSnapshot
	ProviderRetryRecorder       = searchtelemetry.RetryRecorder
)

func New(ctx context.Context, d Deps) (*Module, error) {
	m, err := wiring.New(ctx, d)
	if err != nil {
		return nil, fmt.Errorf("build the search module: %w", err)
	}
	return m, nil
}
