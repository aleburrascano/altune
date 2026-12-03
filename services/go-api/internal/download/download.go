package download

import (
	"altune/go-api/internal/download/internal/adapters/memory"
	"altune/go-api/internal/download/internal/adapters/persistence"
	"altune/go-api/internal/download/internal/adapters/qualitycheck"
	"altune/go-api/internal/download/internal/adapters/ytdlp"
	"altune/go-api/internal/download/internal/adapters/ytmsearch"
	"altune/go-api/internal/download/internal/domain"
	"altune/go-api/internal/download/internal/ports"
	"altune/go-api/internal/download/internal/service"
	"altune/go-api/internal/download/internal/wiring"
	"context"
	"fmt"
)

type (
	Status       = domain.SchedulerStatus
	Verification = domain.Verification
	JobRecord    = domain.JobRecord

	TrackLibrary    = ports.TrackLibrary
	StatusRules     = ports.StatusRules
	InPlaceVerdicts = ports.InPlaceVerdicts
	InPlaceRecord   = domain.InPlaceRecord
	TrackSnapshot   = domain.TrackSnapshot
	TrackStatus     = domain.TrackStatus
	TrackEvent      = domain.TrackEvent
	TrackLabel      = domain.TrackLabel
	CatalogSource   = domain.CatalogSource
	Completion      = domain.Completion
	ClaimNumber     = domain.ClaimNumber
	OrphanedAudio   = domain.OrphanedAudio

	FetchedAudio = domain.FetchedAudio

	MBID       = domain.MBID
	ExternalID = domain.ExternalID

	RecordingResolverPorts = service.ResolverPorts
	RecordingResolverPort  = ports.RecordingResolver
	RecordingLookup        = ports.RecordingLookup
	RecordingSearch        = ports.RecordingSearch
	RecordingDetail        = domain.RecordingDetail
	RecordingRelease       = domain.RecordingRelease
	RecordingFacts         = domain.RecordingFacts
	WorkRecording          = domain.WorkRecording
	ISRCLookup             = ports.ISRCLookup
	ISRCRecording          = domain.ISRCRecording
	RerecordingLookup      = ports.RerecordingLookup
	RerecordingFinder      = ports.RerecordingFinder

	EvalCandidate     = qualitycheck.Candidate
	EvalCase          = qualitycheck.Case
	EvalCatalogSource = qualitycheck.CatalogSource
	EvalReport        = qualitycheck.Report
	EvalSource        = qualitycheck.Source
	EvalTrack         = qualitycheck.Track

	YouTubeMusicSearchClient = ytmsearch.Client
	YouTubeMusicSearchConfig = ytmsearch.Config
	YouTubeMusicSong         = ytmsearch.Song
	YouTubeMusicVideoType    = ytmsearch.VideoType

	Settings = wiring.Settings
	Deps     = wiring.Deps
	Module   = wiring.Module
)

const (
	TrackPending = domain.TrackPending
	TrackReady   = domain.TrackReady
	TrackFailed  = domain.TrackFailed

	EventFailPending     = domain.EventFailPending
	EventMarkFailed      = domain.EventMarkFailed
	EventMarkReady       = domain.EventMarkReady
	EventReplaceAudio    = domain.EventReplaceAudio
	EventRevertToPending = domain.EventRevertToPending

	VideoTypeOfficialVideo = ytmsearch.VideoTypeOfficialVideo
	VideoTypeUserUpload    = ytmsearch.VideoTypeUserUpload
)

var (
	ErrTrackNotFound     = domain.ErrTrackNotFound
	ErrIllegalTransition = domain.ErrIllegalTransition
	ErrLeaseLost         = domain.ErrLeaseLost

	NewDatabase = persistence.NewDatabase

	NewRecordingResolver  = service.NewMusicBrainzResolver
	NoopISRCLookup        = memory.NoopISRCLookup
	NoopRecordingLookup   = memory.NoopRecordingLookup
	NoopRecordingResolver = memory.NoopRecordingResolver
	NoopRerecordingFinder = memory.NoopRerecordingFinder
	NoopRerecordingLookup = memory.NoopRerecordingLookup

	LoadEvalBaseline      = qualitycheck.LoadBaseline
	LoadEvalDir           = qualitycheck.LoadDir
	LoadEmbeddedEvalCases = qualitycheck.LoadEmbedded
	RunAllEvalCases       = qualitycheck.RunAll
	SummarizeEval         = qualitycheck.Summarize

	UnrequestedQualifiers = service.UnrequestedQualifiers
	IsYouTubeVideoID      = domain.IsYouTubeVideoID
	NewYtmSearchFor       = ytmsearch.ForClient
	YouTubeCanary         = ytdlp.YouTubeCanary

	YtDlpSearcher = wiring.YtDlpSearcher
	LiveSources   = wiring.LiveSources
)

func New(ctx context.Context, d Deps) (*Module, error) {
	m, err := wiring.New(ctx, d)
	if err != nil {
		return nil, fmt.Errorf("build the download module: %w", err)
	}
	return m, nil
}
