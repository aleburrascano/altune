package search

import (
	"altune/api/search/internal/adapters/capture"
	"altune/api/search/internal/adapters/handler"
	"altune/api/search/internal/adapters/persistence"
	"altune/api/search/internal/core"
	"altune/api/search/internal/learning"
	"altune/api/search/internal/ports"
	"altune/api/search/internal/shell"
	"altune/api/search/internal/wiring"
	"context"
	"fmt"

	searchtelemetry "altune/api/search/internal/adapters/telemetry"
)

type (
	ClientEventSink            = handler.ClientEventSink
	NoClientEvents             = handler.NoClientEvents
	FeaturedArtist             = core.FeaturedArtist
	ResultKind                 = core.ResultKind
	ResultKindSet              = core.ResultKindSet
	SearchQuery                = core.SearchQuery
	SearchResult               = core.SearchResult
	OwnedTrack                 = ports.OwnedTrack
	OwnedTrackLister           = ports.OwnedTrackLister
	OwnershipReader            = ports.OwnershipReader
	TrackNumberFiller          = ports.TrackNumberFiller
	DiscographyQualityReader   = ports.DiscographyQualityReader
	SpellingHintsStore         = ports.SpellingHintsStore
	QueryCount                 = ports.QueryCount
	ChartProvider              = ports.ChartProvider
	FactFetcher                = ports.FactFetcher
	SourceRef                  = core.SourceRef
	ISRCRecording              = ports.ISRCRecording
	MusicBrainzRecording       = ports.MusicBrainzRecording
	MusicBrainzRecordingDetail = ports.MusicBrainzRecordingDetail
	MusicBrainzRelease         = ports.MusicBrainzRelease
	MusicBrainzWorkRecording   = ports.MusicBrainzWorkRecording
	SearchOutput               = shell.SearchOutput
	SearchService              = shell.SearchService
	UnreleasedConfig           = shell.UnreleasedConfig
	OwnershipEnrichmentService = shell.OwnershipEnrichmentService
	NoActivityFeed             = shell.NoopActivityFeed
	RankOptions                = shell.RankOptions
	ReleaseListing             = shell.ReleaseListing
	ReplayTap                  = capture.Tap
	ReplayRecord               = capture.Record
	ReplayFact                 = capture.Fact
	ReplayPage                 = capture.Page
	ReplayListing              = capture.Listing
	VotesFitRequest            = learning.VotesRequest
	VotesLive                  = learning.VotesLive
	MatcherTrainRequest        = learning.MatcherRequest
	MatcherLive                = learning.MatcherLive
	ModelRegistry              = ports.ModelRegistry
	ModelKind                  = core.ModelKind
	ModelID                    = core.ModelID
	Deps                       = wiring.Deps
	ProviderSettings           = wiring.ProviderSettings
	SearchSettings             = wiring.SearchSettings
	UnreleasedSettings         = wiring.UnreleasedSettings
	Module                     = wiring.Module
)

const (
	ModelKindSameItem = core.ModelKindSameItem
	ModelKindVotes    = core.ModelKindVotes
)

const (
	ResultKindAlbum  = core.ResultKindAlbum
	ResultKindArtist = core.ResultKindArtist
	ResultKindTrack  = core.ResultKindTrack
)

var (
	DefaultDiscoveryRateLimits    = handler.DefaultDiscoveryRateLimits
	NewSearchQuery                = core.NewSearchQuery
	ParseDiscographyGroupBy       = ports.ParseDiscographyGroupBy
	NewVocabularyRefreshService   = shell.NewVocabularyRefreshService
	NewOwnershipEnrichmentService = shell.NewOwnershipEnrichmentService
	NewOwnershipReader            = shell.NewOwnershipReader
	EmbeddedMatcher               = wiring.EmbeddedMatcher
	EmbeddedMatcherDocument       = wiring.EmbeddedMatcherDocument
	EmbeddedVotesDocument         = wiring.EmbeddedVotesDocument
	EmbeddedVotes                 = wiring.EmbeddedVotes
	MissingFacts                  = core.MissingFacts
	ReadReplayTaps                = capture.ReadTaps
	ReadReplayRecords             = capture.ReadRecords
	FitVotes                      = learning.FitVotes
	DefaultVotesOptions           = learning.DefaultVotesOptions
	TrainMatcher                  = learning.TrainMatcher
	RemeasureMatcher              = learning.RemeasureMatcher
	DefaultMatcherOptions         = learning.DefaultMatcherOptions
	ScoreSearchReplay             = learning.ScoreSearchReplay
	ScoreDiscographyReplay        = learning.ScoreDiscographyReplay
	NewPostgresEventStore         = persistence.NewPostgresEventStore
	NewModelRegistry              = persistence.NewPostgresModelRegistry
	ParseModelKind                = core.ParseModelKind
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
