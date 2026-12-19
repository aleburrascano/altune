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

type AcquireDeps struct {
	Ledger       ports.LibraryTracks
	Sources      *SourceRegistry
	AudioStore   ports.AudioWriter
	Workspace    ports.ScratchFolder
	Verification VerificationPorts
	Stages       StagePorts
}

func NewAcquireTrackAudioService(d AcquireDeps, settings AcquireSettings) (*AcquireTrackAudioService, error) {
	const owner = "NewAcquireTrackAudioService"
	verification, stages := d.Verification, d.Stages
	if err := errors.Join(
		settings.validate(owner),
		MissingPort(owner, "ledger", d.Ledger),
		MissingPort(owner, "source registry", d.Sources),
		MissingPort(owner, "audio store", d.AudioStore),
		verification.validate(owner), stages.validate(owner), requireWorkspace(owner, d.Workspace),
	); err != nil {
		return nil, err
	}
	cuts := matching.CutsWithProvenMax(settings.ProvenMaxBitErrorRate)
	s := &AcquireTrackAudioService{
		pipeline: &pipeline{
			ledger:          d.Ledger,
			events:          stages.Events,
			recordings:      verification.Recordings,
			rerecordings:    verification.Rerecordings,
			evidence:        stages.Evidence,
			sourceKeys:      stages.SourceKeys,
			workspace:       d.Workspace,
			contextObserver: stages.Observer,
			now:             stages.Now,
			timeout:         stages.Timeout,
			acquireTimeout:  settings.Timeout,
			floorKbps:       settings.LowBitrateFloorKbps,
			steps: newStepFactory(stepFactoryDeps{
				Sources:         d.Sources,
				Tagger:          stages.Tagger,
				Store:           d.AudioStore,
				Prober:          stages.Prober,
				Identifier:      verification.Identifier,
				Lookup:          verification.RecordingLookup,
				Skips:           stages.Skips,
				Orphans:         stages.Orphans,
				Ledger:          d.Ledger,
				Evidence:        stages.Evidence,
				Workspace:       d.Workspace,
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
			storedFiles: storedFileFingerprinter{workspace: d.Workspace, reader: stages.StoredAudio, identifier: verification.Identifier},
			superseded:  supersededAudio{ledger: d.Ledger, orphans: orphanQueue{recorder: stages.Orphans, timeout: stages.Timeout}, grace: settings.SupersededAudioGrace, now: stages.Now, timeout: stages.Timeout},
		},
		reacquire: reacquirePolicy{ledger: d.Ledger, audioStore: d.AudioStore},
		inPlace: &InPlaceChecker{
			workspace:       d.Workspace,
			storedAudio:     stages.StoredAudio,
			recordings:      verification.Recordings,
			identifier:      verification.Identifier,
			previews:        verification.Previews,
			recordingLookup: verification.RecordingLookup,
			evidence:        stages.Evidence,
			now:             stages.Now,
			timeout:         stages.Timeout,
			cuts:            cuts,
		},
	}
	return s, nil
}

func MustNewAcquireTrackAudioService(d AcquireDeps, settings AcquireSettings) *AcquireTrackAudioService {
	s, err := NewAcquireTrackAudioService(d, settings)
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
