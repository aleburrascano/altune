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
	svc := service.MustNewAcquireTrackAudioService(ledger, service.NewSourceRegistry(), memory.NewAudioStore(), scratchfiles.New(),
		service.VerificationPorts{
			Identifier:      memory.NoopAudioIdentifier(),
			RecordingLookup: recording.Lookup,
			Rerecordings:    recording.Rerecordings,
			Previews:        memory.NoopPreviewMatcher(),
			Recordings:      recording.Resolver,
		}, service.StagePorts{
			Prober:         SilentAudioProber(),
			Tagger:         memory.NoopAudioTagger(),
			Rejections:     memory.NoopRejectionStore(),
			StoredAudio:    memory.NoopStoredAudioReader(),
			Orphans:        service.MustDirectDeleteOrphans(memory.NewAudioStore()),
			Skips:          memory.NoopVerifySkipRecorder(),
			Evidence:       evidence.NewCodec(),
			Events:         events.NoopPublisher(),
			PipelineEvents: memory.NewPipelineEvents(),
			DownloadLimit:  service.Unlimited(),
			Observer:       service.NoObserver(),
			Sleep:          clock.Sleep,
			Now:            clock.Now,
			Unit:           random.Real,
		}, service.DefaultAcquireSettings())
	if err := svc.Execute(ctx, domain.AcquisitionJob{UserID: userID, TrackID: trackID}); err != nil {
		return fmt.Errorf("execute the acquisition job: %w", err)
	}
	return nil
}
