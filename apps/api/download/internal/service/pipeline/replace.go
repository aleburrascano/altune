package pipeline

import (
	"altune/api/download/internal/domain"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/service/matching"
	"altune/api/shared/events"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"context"
	"fmt"
	"log/slog"
)

type ReplaceService struct {
	*pipeline
}

func NewReplaceService(acquire *AcquireTrackAudioService) *ReplaceService {
	return &ReplaceService{pipeline: acquire.pipeline}
}

func (s *ReplaceService) ExecuteReplace(ctx context.Context, job domain.AcquisitionJob) error {
	ctx, cancel := s.acquireBudget(ctx, job)
	defer cancel()
	track, found, err := s.loadTrack(ctx, job.UserID, job.TrackID)
	if err != nil || !found {
		return err
	}
	_, err = s.replaceLoaded(ctx, job, track, matching.ReplacementGate{}, WillRetry, domain.JobKindReplace)
	return err
}

func (s *ReplaceService) ReplaceGated(ctx context.Context, job domain.AcquisitionJob, track *domain.TrackSnapshot, gate matching.ReplacementGate) (ReplaceAttempt, error) {
	ctx, cancel := s.acquireBudget(ctx, job)
	defer cancel()
	ac, err := s.forUpgradeSweep().replaceLoaded(ctx, job, track, gate, neverRetry, domain.JobKindUpgrade)
	return attemptOf(ac, err), err
}

func (s *ReplaceService) forUpgradeSweep() *ReplaceService {
	sweep := *s.pipeline
	sweep.events = events.NoopPublisher()
	sweep.rerecordings = noRerecordingFinder{}
	return &ReplaceService{pipeline: &sweep}
}

type noRerecordingFinder struct{}

func (noRerecordingFinder) FindRerecording(context.Context, domain.RerecordingQuery) (domain.TrackLabel, bool, error) {
	return domain.TrackLabel{}, false, nil
}

func attemptOf(ac *AcquisitionContext, err error) ReplaceAttempt {
	attempt := ReplaceAttempt{NoSource: err != nil && foundNoSource(err)}
	if ac != nil && ac.Selected != nil {
		attempt.SourceKey = sourceKey(ac.Selected.URL)
		attempt.Grade = ac.CollectEvidence().Grade
	}
	return attempt
}

func (s *ReplaceService) replaceLoaded(ctx context.Context, job domain.AcquisitionJob, track *domain.TrackSnapshot, gate matching.ReplacementGate, retry retryPolicy, kind domain.JobKind) (*AcquisitionContext, error) {
	trackId := track.ID
	job.TrackID = trackId
	ac := s.startAcquisition(ctx, job, track, kind)
	ac.Replace.Gate = gate
	ac.Replace.StoredKnownWrong = storedFileKnownWrong(s.evidence, track)
	defer s.observe(ac)
	defer CleanupTemp(ctx, s.workspace, ac)
	if err := s.noteUpgradeFacts(kind, track, ac); err != nil {
		return ac, s.outcomes().settleReplace(ctx, err, retry, ac)
	}
	if err := configureReplaceExclusion(ctx, ac, track, trackId); err != nil {
		return ac, s.outcomes().settleReplace(ctx, err, retry, ac)
	}
	s.storedFiles.fingerprint(ctx, ac, track)
	s.rejections.loadPrior(ctx, trackId, ac)
	if err := s.runAcquisition(ctx, ac); err != nil {
		return ac, s.outcomes().settleReplace(ctx, err, retry, ac)
	}
	s.superseded.release(ctx, job.UserID, trackId, ac)
	return ac, nil
}

func (s *ReplaceService) noteUpgradeFacts(kind domain.JobKind, track *domain.TrackSnapshot, ac *AcquisitionContext) error {
	if kind != domain.JobKindUpgrade {
		return nil
	}
	history, err := s.evidence.UpgradeHistory(track.Evidence)
	if err != nil {
		return fmt.Errorf("read the upgrade history of track %s: %w", track.ID, err)
	}
	facts := &UpgradeFacts{History: history}
	if stored, err := s.evidence.Decode(track.Evidence); err == nil {
		facts.ReplacedWrittenAt = stored.CompletedAt
		facts.ReplacedBelow = domain.SourceFormat{ID: stored.SourceFormatID, Kbps: stored.SourceKbps}.IsLowBitrate(s.floorKbps)
	}
	ac.Upgrade = facts
	return nil
}

func storedFileKnownWrong(codec ports.EvidenceCodec, track *domain.TrackSnapshot) bool {
	catalog, stored := track.CatalogDuration, track.StoredDuration
	if catalog.Known() && stored.Known() && !catalog.SameRecording(stored) {
		return true
	}
	evidence, err := codec.Decode(track.Evidence)
	return err == nil && evidence.Grade == domain.GradeF
}

func configureReplaceExclusion(ctx context.Context, ac *AcquisitionContext, track *domain.TrackSnapshot, trackId ids.TrackId) error {
	ac.preserveCurrentAudio(track)
	if track.AudioSourceURL == nil {
		slog.InfoContext(ctx, "acquisition.replacing_unknown_source", logging.KeyTrackID, trackId.String())
	}
	if len(ac.Replace.ExcludeKeys) > 0 {
		slog.InfoContext(ctx, "acquisition.replacing_source",
			logging.KeyTrackID, trackId.String(), "excluded_keys", ac.Replace.ExcludeKeys)
	}
	return requireCurrentFileFact(track)
}

func requireCurrentFileFact(track *domain.TrackSnapshot) error {
	if sourceKey(deref(track.AudioSourceURL)) != "" || track.StoredDuration.Known() {
		return nil
	}
	return ErrReplaceFactMissing
}
