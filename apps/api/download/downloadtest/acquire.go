package downloadtest

import (
	"altune/api/download/internal/adapters/evidence"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/adapters/scratchfiles"
	"altune/api/download/internal/domain"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/service"
	"altune/api/shared/clock"
	"altune/api/shared/events"
	"altune/api/shared/ids"
	"altune/api/shared/random"
	"context"
	"fmt"
)

type (
	RecordingProvider = domain.RecordingProvider
	RecordingLookup   = ports.RecordingLookup
	RerecordingFinder = ports.RerecordingFinder
	RecordingResolver = ports.RecordingResolver
)

const (
	ProviderYouTube    = domain.ProviderYouTube
	ProviderDeezer     = domain.ProviderDeezer
	ProviderSoundCloud = domain.ProviderSoundCloud
)

type RecordingPorts struct {
	Lookup       ports.RecordingLookup
	Rerecordings ports.RerecordingFinder
	Resolver     ports.RecordingResolver
}

func AcquireWithNoSource(ctx context.Context, ledger *memory.Ledger, recording RecordingPorts, userID ids.UserId, trackID ids.TrackId) error {
	verification := VerificationPorts()
	verification.RecordingLookup, verification.Rerecordings, verification.Recordings = recording.Lookup, recording.Rerecordings, recording.Resolver
	svc := NewAcquisitionServices(ledger, service.NewSourceRegistry(), memory.NewAudioStore(), scratchfiles.New(), verification, StagePorts(), service.DefaultAcquireSettings())
	if err := svc.Execute(ctx, domain.AcquisitionJob{UserID: userID, TrackID: trackID}); err != nil {
		return fmt.Errorf("execute the acquisition job: %w", err)
	}
	return nil
}

func VerificationPorts() service.VerificationPorts {
	return service.VerificationPorts{
		Identifier:      memory.NoopAudioIdentifier(),
		RecordingLookup: memory.NoopRecordingLookup(),
		Rerecordings:    memory.NoopRerecordingFinder(),
		Previews:        memory.NoopPreviewMatcher(),
		Recordings:      memory.NoopRecordingResolver(),
	}
}

type AcquisitionServices struct {
	*service.AcquireTrackAudioService
	*service.ReplaceService
}

func NewAcquisitionServices(
	ledger ports.LibraryTracks,
	sources *service.SourceRegistry,
	audioStore ports.AudioWriter,
	workspace ports.ScratchFolder,
	verification service.VerificationPorts,
	stages service.StagePorts,
	settings service.AcquireSettings,
) *AcquisitionServices {
	acquire := service.MustNewAcquireTrackAudioService(ledger, sources, audioStore, workspace, verification, stages, settings)
	return &AcquisitionServices{AcquireTrackAudioService: acquire, ReplaceService: service.NewReplaceService(acquire)}
}

func StagePorts() service.StagePorts {
	return service.StagePorts{
		Prober:        SilentAudioProber(),
		Tagger:        memory.NoopAudioTagger(),
		Rejections:    memory.NoopRejectionStore(),
		StoredAudio:   memory.NoopStoredAudioReader(),
		Orphans:       service.MustDirectDeleteOrphans(memory.NewAudioStore()),
		Skips:         memory.NoopVerifySkipRecorder(),
		Evidence:      evidence.NewCodec(),
		Events:        events.NoopPublisher(),
		DownloadLimit: service.Unlimited(),
		Observer:      service.NoObserver(),
		Sleep:         clock.Sleep,
		Now:           clock.Now,
		Unit:          random.Real,
	}
}
