package pipeline

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/shell/matching"
	"altune/api/shared/logging"
	"context"
	"errors"
	"time"
)

type AcquireTrackAudioService struct {
	*pipeline
	reacquire reacquirePolicy
	inPlace   *InPlaceChecker
}

func NewAcquireTrackAudioService(
	ledger ports.LibraryTracks,
	sources *SourceRegistry,
	audioStore ports.AudioWriter,
	workspace ports.ScratchFolder,
	wiring VerificationPorts,
	stages StagePorts,
	settings AcquireSettings,
) (*AcquireTrackAudioService, error) {
	const owner = "NewAcquireTrackAudioService"
	if err := errors.Join(
		settings.validate(owner),
		MissingPort(owner, "ledger", ledger),
		MissingPort(owner, "source registry", sources),
		MissingPort(owner, "audio store", audioStore),
		wiring.validate(owner), stages.validate(owner), requireWorkspace(owner, workspace),
	); err != nil {
		return nil, err
	}
	cuts := matching.CutsWithProvenMax(settings.ProvenMaxBitErrorRate)
	s := &AcquireTrackAudioService{
		pipeline: &pipeline{
			ledger:          ledger,
			events:          stages.Events,
			recordings:      wiring.Recordings,
			rerecordings:    wiring.Rerecordings,
			evidence:        stages.Evidence,
			workspace:       workspace,
			contextObserver: stages.Observer,
			now:             stages.Now,
			timeout:         stages.Timeout,
			acquireTimeout:  settings.Timeout,
			floorKbps:       settings.LowBitrateFloorKbps,
			steps: newStepFactory(stepFactoryDeps{
				Sources:         sources,
				Tagger:          stages.Tagger,
				Store:           audioStore,
				Prober:          stages.Prober,
				Identifier:      wiring.Identifier,
				Lookup:          wiring.RecordingLookup,
				Skips:           stages.Skips,
				Orphans:         stages.Orphans,
				Ledger:          ledger,
				Evidence:        stages.Evidence,
				Workspace:       workspace,
				Limit:           stages.DownloadLimit,
				Sleep:           stages.Sleep,
				Unit:            stages.Unit,
				Now:             stages.Now,
				Timeout:         stages.Timeout,
				Cuts:            cuts,
				ConfidenceFloor: settings.ConfidenceFloor,
				StoreKeyPrefix:  settings.StoreKeyPrefix,
				FloorKbps:       settings.LowBitrateFloorKbps,
			}),
			rejections:  newRejectionMemory(rejectionMemoryDeps{Store: stages.Rejections, Now: stages.Now, Timeout: stages.Timeout}),
			storedFiles: storedFileFingerprinter{workspace: workspace, reader: stages.StoredAudio, identifier: wiring.Identifier},
			superseded:  supersededAudio{ledger: ledger, orphans: orphanQueue{recorder: stages.Orphans, timeout: stages.Timeout}, grace: settings.SupersededAudioGrace, now: stages.Now, timeout: stages.Timeout},
		},
		reacquire: reacquirePolicy{ledger: ledger, audioStore: audioStore},
		inPlace: &InPlaceChecker{
			workspace:       workspace,
			storedAudio:     stages.StoredAudio,
			recordings:      wiring.Recordings,
			identifier:      wiring.Identifier,
			previews:        wiring.Previews,
			recordingLookup: wiring.RecordingLookup,
			evidence:        stages.Evidence,
			now:             stages.Now,
			timeout:         stages.Timeout,
			cuts:            cuts,
		},
	}
	return s, nil
}

func MustNewAcquireTrackAudioService(
	ledger ports.LibraryTracks,
	sources *SourceRegistry,
	audioStore ports.AudioWriter,
	workspace ports.ScratchFolder,
	wiring VerificationPorts,
	stages StagePorts,
	settings AcquireSettings,
) *AcquireTrackAudioService {
	s, err := NewAcquireTrackAudioService(ledger, sources, audioStore, workspace, wiring, stages, settings)
	if err != nil {
		panic(err)
	}
	return s
}

const AcquireTimeout = 10 * time.Minute

func (s *AcquireTrackAudioService) Execute(ctx context.Context, job core.AcquisitionJob) error {
	ctx, cancel := s.acquireBudget(ctx, job)
	defer cancel()
	track, found, err := s.loadTrack(ctx, job.UserID, job.TrackID)
	if err != nil || !found {
		return err
	}
	proceed, err := s.reacquire.reconcile(ctx, track)
	if err != nil || !proceed {
		return err
	}
	ac := s.startAcquisition(ctx, job, track, core.JobKindAcquire)
	defer s.observe(ac)
	defer CleanupTemp(ctx, s.workspace, ac)
	s.rejections.loadPrior(ctx, job.TrackID, ac)
	if err := s.runAcquisition(ctx, ac); err != nil {
		return s.outcomes().settleExecute(ctx, err, ac)
	}
	return nil
}

func (s *AcquireTrackAudioService) RefuseQueued(ctx context.Context, job core.AcquisitionJob) {
	s.outcomes().refuseQueued(logging.ContextWithSubjectUser(ctx, job.UserID.String()), job)
}
