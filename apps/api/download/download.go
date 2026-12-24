package download

import (
	"altune/api/download/internal/adapters/evidence"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/adapters/persistence"
	"altune/api/download/internal/adapters/ytdlp"
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/wiring"
	"context"
	"fmt"
)

type (
	Status       = core.SchedulerStatus
	Verification = core.Verification
	JobRecord    = core.JobRecord

	ScheduleOutcome = core.ScheduleOutcome

	TrackLibrary    = ports.TrackLibrary
	AudioWriter     = ports.AudioWriter
	StatusRules     = ports.StatusRules
	InPlaceVerdicts = ports.InPlaceVerdicts
	InPlaceRecord   = core.InPlaceRecord
	Grade           = core.Grade
	TrackSnapshot   = core.TrackSnapshot
	TrackStatus     = core.TrackStatus
	TrackEvent      = core.TrackEvent
	TrackLabel      = core.TrackLabel
	TrackName       = core.TrackName
	CatalogSource   = core.CatalogSource
	Completion      = core.Completion
	ClaimNumber     = core.ClaimNumber
	Attempt         = core.Attempt
	TrackClaim      = core.TrackClaim
	OrphanedAudio   = core.OrphanedAudio

	AcquisitionEvidence = core.AcquisitionEvidence

	PipelineEvent         = core.PipelineEvent
	PipelineEventRecorder = ports.PipelineEventRecorder

	AudioRef   = core.AudioRef
	ISRC       = core.ISRC
	MBID       = core.MBID
	ExternalID = core.ExternalID

	RecordingResolverPorts = wiring.RecordingResolverPorts
	RecordingResolverPort  = ports.RecordingResolver
	RecordingLookup        = ports.RecordingLookup
	RecordingSearch        = ports.RecordingSearch
	RecordingDetail        = core.RecordingDetail
	RecordingRelease       = core.RecordingRelease
	RecordingFacts         = core.RecordingFacts
	WorkRecording          = core.WorkRecording
	ISRCLookup             = ports.ISRCLookup
	ISRCRecording          = core.ISRCRecording
	RerecordingLookup      = ports.RerecordingLookup
	RerecordingFinder      = ports.RerecordingFinder

	Settings          = wiring.Settings
	YouTubeDownloader = wiring.YouTubeDownloader
	Deps              = wiring.Deps
	SourceDeps        = wiring.SourceDeps
	Module            = wiring.Module
)

const (
	NoClaim = core.NoClaim

	ScheduleAccepted     = core.ScheduleAccepted
	ScheduleJobInFlight  = core.ScheduleJobInFlight
	ScheduleShuttingDown = core.ScheduleShuttingDown
	SchedulePaused       = core.SchedulePaused
	ScheduleTrackMissing = core.ScheduleTrackMissing
)

var (
	ErrTrackNotFound = core.ErrTrackNotFound
	ErrLeaseLost     = core.ErrLeaseLost

	NewDatabase    = persistence.NewDatabase
	NewRunningJobs = persistence.NewPostgresRunningJobs

	WriteEvidence = evidence.Write

	NewRecordingResolver  = wiring.NewRecordingResolver
	NoopISRCLookup        = memory.NoopISRCLookup
	NoopRecordingLookup   = memory.NoopRecordingLookup
	NoopRecordingResolver = memory.NoopRecordingResolver
	NoopRerecordingFinder = memory.NoopRerecordingFinder
	NoopRerecordingLookup = memory.NoopRerecordingLookup

	YouTubeCanaryURL = ytdlp.YouTubeCanary.URL

	NewYouTubeDownloader = wiring.NewYouTubeDownloader
	LiveSources          = wiring.LiveSources
)

func New(ctx context.Context, d Deps) (*Module, error) {
	m, err := wiring.New(ctx, d)
	if err != nil {
		return nil, fmt.Errorf("build the download module: %w", err)
	}
	return m, nil
}
