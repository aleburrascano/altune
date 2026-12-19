package downloadtest

import (
	"altune/api/download/internal/adapters/evidence"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/adapters/previewcheck"
	"altune/api/download/internal/adapters/scratchfiles"
	"altune/api/download/internal/adapters/soundcloud"
	"altune/api/download/internal/adapters/sourcekey"
	"altune/api/download/internal/adapters/youtube"
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/clock"
	"altune/api/shared/events"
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
	ProviderYouTube    = youtube.Provider
	ProviderDeezer     = previewcheck.Provider
	ProviderSoundCloud = soundcloud.Provider
)

type RecordingPorts struct {
	Lookup       ports.RecordingLookup
	Rerecordings ports.RerecordingFinder
	Resolver     ports.RecordingResolver
}

func AcquireWithNoSource(ctx context.Context, ledger *memory.Ledger, recording RecordingPorts, track core.TrackSnapshot) error {
	verification := VerificationPorts()
	verification.RecordingLookup, verification.Rerecordings, verification.Recordings = recording.Lookup, recording.Rerecordings, recording.Resolver
	svc := NewAcquisitionServices(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(), AudioStore: memory.NewAudioStore(), Workspace: scratchfiles.New(), Verification: verification, Stages: StagePorts()}, pipeline.DefaultAcquireSettings())
	if err := svc.Execute(ctx, core.AcquisitionJob{UserID: track.UserId, TrackID: track.ID}); err != nil {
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

func NewAcquisitionServices(deps pipeline.AcquireDeps, settings pipeline.AcquireSettings) *AcquisitionServices {
	acquire := pipeline.MustNewAcquireTrackAudioService(deps, settings)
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
		SourceKeys:    sourcekey.Keyer{},
		Events:        events.NoopPublisher(),
		DownloadLimit: pipeline.Unlimited(),
		Observer:      pipeline.NoObserver(),
		Sleep:         InstantSleep,
		Now:           FixedNow,
		Timeout:       clock.NewTimeout,
		Unit:          random.Real,
	}
}
