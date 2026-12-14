package search

import (
	"altune/api/search/internal/adapters/capture"
	"altune/api/search/internal/adapters/handler"
	"altune/api/search/internal/adapters/matchermodel"
	"altune/api/search/internal/adapters/persistence"
	"altune/api/search/internal/adapters/votesmodel"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/learning"
	"altune/api/search/internal/ports"
	"altune/api/search/internal/service"
	"altune/api/search/internal/wiring"
	"context"
	"fmt"

	searchtelemetry "altune/api/search/internal/adapters/telemetry"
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
	FactFetcher                = ports.FactFetcher
	SourceRef                  = domain.SourceRef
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
	RankOptions                = service.RankOptions
	ReleaseListing             = service.ReleaseListing
	ReleaseGroup               = domain.ReleaseGroup
	MatcherDocument            = matchermodel.Document
	VotesDocument              = votesmodel.Document
	ReplayTap                  = capture.Tap
	ReplayRecord               = capture.Record
	ReplayFact                 = capture.Fact
	ReplayPage                 = capture.Page
	ReplayListing              = capture.Listing
	VotesFitRequest            = learning.VotesRequest
	VotesAsked                 = learning.VotesAsked
	VotesWithoutFloor          = learning.VotesWithoutFloor
	MatcherTrainRequest        = learning.MatcherRequest
	MatcherAsked               = learning.MatcherAsked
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
	ResultSignature               = domain.ResultSignature
	EmbeddedMatcher               = wiring.EmbeddedMatcher
	EmbeddedMatcherDocument       = wiring.EmbeddedMatcherDocument
	EmbeddedVotesDocument         = wiring.EmbeddedVotesDocument
	EmbeddedVotes                 = wiring.EmbeddedVotes
	MissingFacts                  = domain.MissingFacts
	ReadReplayTaps                = capture.ReadTaps
	ReadReplayRecords             = capture.ReadRecords
	FitVotes                      = learning.FitVotes
	DefaultVotesOptions           = learning.DefaultVotesOptions
	ResolveVotesFloors            = learning.ResolveVotesFloors
	TrainMatcher                  = learning.TrainMatcher
	RemeasureMatcher              = learning.RemeasureMatcher
	DefaultMatcherOptions         = learning.DefaultMatcherOptions
	ResolveMatcherFloors          = learning.ResolveMatcherFloors
	ScoreSearchReplay             = learning.ScoreSearchReplay
	ScoreDiscographyReplay        = learning.ScoreDiscographyReplay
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
