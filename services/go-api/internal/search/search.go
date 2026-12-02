package search

import (
	"altune/go-api/internal/search/internal/adapters/handler"
	"altune/go-api/internal/search/internal/adapters/persistence"
	searchtelemetry "altune/go-api/internal/search/internal/adapters/telemetry"
	"altune/go-api/internal/search/internal/domain"
	"altune/go-api/internal/search/internal/ports"
	"altune/go-api/internal/search/internal/service"
	"altune/go-api/internal/search/internal/wiring"
	"context"
	"fmt"
)

type (
	ClientEventSink            = handler.ClientEventSink
	NoClientEvents             = handler.NoClientEvents
	FeaturedArtist             = domain.FeaturedArtist
	ResultKind                 = domain.ResultKind
	ResultKindSet              = domain.ResultKindSet
	SearchQuery                = domain.SearchQuery
	SearchResult               = domain.SearchResult
	OwnedTrack                 = ports.OwnedTrack
	OwnedTrackLister           = ports.OwnedTrackLister
	TrackNumberFiller          = ports.TrackNumberFiller
	DiscographyQualityReader   = ports.DiscographyQualityReader
	SpellingHintsStore         = ports.SpellingHintsStore
	QueryCount                 = ports.QueryCount
	ChartProvider              = ports.ChartProvider
	ISRCRecording              = ports.ISRCRecording
	MusicBrainzRecording       = ports.MusicBrainzRecording
	MusicBrainzRecordingDetail = ports.MusicBrainzRecordingDetail
	MusicBrainzRelease         = ports.MusicBrainzRelease
	MusicBrainzWorkRecording   = ports.MusicBrainzWorkRecording
	SearchOutput               = service.SearchOutput
	SearchService              = service.SearchService
	UnreleasedConfig           = service.UnreleasedConfig
	OwnershipEnrichmentService = service.OwnershipEnrichmentService
	NoActivityFeed             = service.NoopActivityFeed
	SmokeResult                = service.SmokeResult
	Deps                       = wiring.Deps
	ProviderSettings           = wiring.ProviderSettings
	SearchSettings             = wiring.SearchSettings
	UnreleasedSettings         = wiring.UnreleasedSettings
	Module                     = wiring.Module
)

const (
	ResultKindAlbum  = domain.ResultKindAlbum
	ResultKindArtist = domain.ResultKindArtist
	ResultKindTrack  = domain.ResultKindTrack
)

var (
	DefaultDiscoveryRateLimits    = handler.DefaultDiscoveryRateLimits
	NewSearchQuery                = domain.NewSearchQuery
	ParseDiscographyGroupBy       = ports.ParseDiscographyGroupBy
	NewVocabularyRefreshService   = service.NewVocabularyRefreshService
	NewOwnershipEnrichmentService = service.NewOwnershipEnrichmentService
	NewOwnershipReader            = service.NewOwnershipReader
	RunSmokeEval                  = service.RunSmokeEval
	NewPostgresEventStore         = persistence.NewPostgresEventStore
	NewCountingTransport          = searchtelemetry.NewCountingTransport
	ReadProviderMetricsSnapshot   = searchtelemetry.ReadSnapshot
	ProviderRetryRecorder         = searchtelemetry.RetryRecorder
)

func New(ctx context.Context, d Deps) (*Module, error) {
	m, err := wiring.New(ctx, d)
	if err != nil {
		return nil, fmt.Errorf("build the search module: %w", err)
	}
	return m, nil
}
