package downloadtest

import (
	"altune/api/download/internal/adapters/evidence"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/adapters/scratchfiles"
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/clock"
	"altune/api/shared/events"
	"altune/api/shared/ids"
	"altune/api/shared/random"
	"context"
	"fmt"
)

type (
	RecordingProvider = core.RecordingProvider
	RecordingLookup   = ports.RecordingLookup
	RerecordingFinder = ports.RerecordingFinder
	RecordingResolver = ports.RecordingResolver
)

const (
	ProviderYouTube    = core.ProviderYouTube
	ProviderDeezer     = core.ProviderDeezer
	ProviderSoundCloud = core.ProviderSoundCloud
)

type RecordingPorts struct {
	Lookup       ports.RecordingLookup
	Rerecordings ports.RerecordingFinder
	Resolver     ports.RecordingResolver
}

func AcquireWithNoSource(ctx context.Context, ledger *memory.Ledger, recording RecordingPorts, userID ids.UserId, trackID ids.TrackId) error {
	verification := VerificationPorts()
	verification.RecordingLookup, verification.Rerecordings, verification.Recordings = recording.Lookup, recording.Rerecordings, recording.Resolver
	svc := NewAcquisitionServices(ledger, pipeline.NewSourceRegistry(), memory.NewAudioStore(), scratchfiles.New(), verification, StagePorts(), pipeline.DefaultAcquireSettings())
	if err := svc.Execute(ctx, core.AcquisitionJob{UserID: userID, TrackID: trackID}); err != nil {
		return fmt.Errorf("execute the acquisition job: %w", err)
	}
	return nil
}

func VerificationPorts() pipeline.VerificationPorts {
	return pipeline.VerificationPorts{
		Identifier:      memory.NoopAudioIdentifier(),
		RecordingLookup: memory.NoopRecordingLookup(),
		Rerecordings:    memory.NoopRerecordingFinder(),
		Previews:        memory.NoopPreviewMatcher(),
		Recordings:      memory.NoopRecordingResolver(),
	}
}

type AcquisitionServices struct {
	*pipeline.AcquireTrackAudioService
	*pipeline.ReplaceService
}

func NewAcquisitionServices(
	ledger ports.LibraryTracks,
	sources *pipeline.SourceRegistry,
	audioStore ports.AudioWriter,
	workspace ports.ScratchFolder,
	verification pipeline.VerificationPorts,
	stages pipeline.StagePorts,
	settings pipeline.AcquireSettings,
) *AcquisitionServices {
	acquire := pipeline.MustNewAcquireTrackAudioService(pipeline.AcquireDeps{Ledger: ledger, Sources: sources, AudioStore: audioStore, Workspace: workspace, Verification: verification, Stages: stages}, settings)
	return &AcquisitionServices{AcquireTrackAudioService: acquire, ReplaceService: pipeline.NewReplaceService(acquire)}
}

func StagePorts() pipeline.StagePorts {
	return pipeline.StagePorts{
		Prober:        SilentAudioProber(),
		Tagger:        memory.NoopAudioTagger(),
		Rejections:    memory.NoopRejectionStore(),
		StoredAudio:   memory.NoopStoredAudioReader(),
		Orphans:       pipeline.MustDirectDeleteOrphans(memory.NewAudioStore()),
		Skips:         memory.NoopVerifySkipRecorder(),
		Evidence:      evidence.NewCodec(),
		Events:        events.NoopPublisher(),
		DownloadLimit: pipeline.Unlimited(),
		Observer:      pipeline.NoObserver(),
		Sleep:         clock.Sleep,
		Now:           clock.Now,
		Timeout:       clock.NewTimeout,
		Unit:          random.Real,
	}
}
