package pipeline

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/shell/matching"
	"altune/api/shared/events"
	"altune/api/shared/logging"
	"context"
	"fmt"
	"log/slog"
)

type replacement struct {
	track *core.TrackSnapshot
	gate  matching.ReplacementGate
	retry retryPolicy
	kind  core.JobKind
}

func replaceOnRequest(track *core.TrackSnapshot) replacement {
	return replacement{track: track, retry: WillRetry, kind: core.JobKindReplace}
}

func replaceIfBetter(track *core.TrackSnapshot, gate matching.ReplacementGate) replacement {
	return replacement{track: track, gate: gate, retry: neverRetry, kind: core.JobKindUpgrade}
}

type ReplaceService struct {
	*pipeline
}

func NewReplaceService(acquire *AcquireTrackAudioService) *ReplaceService {
	return &ReplaceService{pipeline: acquire.pipeline}
}

func (s *ReplaceService) ExecuteReplace(ctx context.Context, job core.AcquisitionJob) error {
	ctx, cancel := s.acquireBudget(ctx, job)
	defer cancel()
	track, found, err := s.loadTrack(ctx, job.UserID, job.TrackID)
	if err != nil || !found {
		return err
	}
	_, err = s.replaceLoaded(ctx, job, replaceOnRequest(track))
	return err
}

func (s *ReplaceService) ReplaceGated(ctx context.Context, job core.AcquisitionJob, track *core.TrackSnapshot, gate matching.ReplacementGate) (ReplaceAttempt, error) {
	ctx, cancel := s.acquireBudget(ctx, job)
	defer cancel()
	ac, err := s.forUpgradeSweep().replaceLoaded(ctx, job, replaceIfBetter(track, gate))
	return attemptOf(ac, err), err
}

func (s *ReplaceService) forUpgradeSweep() *ReplaceService {
	sweep := *s.pipeline
	sweep.events = events.NoopPublisher()
	sweep.rerecordings = noRerecordingFinder{}
	return &ReplaceService{pipeline: &sweep}
}

type noRerecordingFinder struct{}

func (noRerecordingFinder) FindRerecording(context.Context, core.RerecordingQuery) (core.TrackLabel, bool, error) {
	return core.TrackLabel{}, false, nil
}

func attemptOf(ac *AcquisitionContext, err error) ReplaceAttempt {
	attempt := ReplaceAttempt{NoSource: err != nil && foundNoSource(err)}
	if ac != nil && ac.Selected != nil {
		attempt.SourceKey = ac.Selected.SourceKey
		attempt.Grade = ac.CollectEvidence().Grade
	}
	return attempt
}

func (s *ReplaceService) replaceLoaded(ctx context.Context, job core.AcquisitionJob, r replacement) (*AcquisitionContext, error) {
	track := r.track
	trackId := track.ID
	job.TrackID = trackId
	ac := s.startAcquisition(ctx, job, track, r.kind)
	ac.Replace.Gate = r.gate
	ac.Replace.StoredKnownWrong = storedFileKnownWrong(s.evidence, track)
	defer s.observe(ac)
	defer CleanupTemp(ctx, s.workspace, ac)
	if err := s.noteUpgradeFacts(r.kind, track, ac); err != nil {
		return ac, s.outcomes().settleReplace(ctx, err, r.retry, ac)
	}
	if err := s.configureExclusion(ctx, ac, track); err != nil {
		return ac, s.outcomes().settleReplace(ctx, err, r.retry, ac)
	}
	s.storedFiles.fingerprint(ctx, ac, track)
	s.rejections.loadPrior(ctx, trackId, ac)
	if err := s.runAcquisition(ctx, ac); err != nil {
		return ac, s.outcomes().settleReplace(ctx, err, r.retry, ac)
	}
	s.superseded.release(ctx, job.UserID, trackId, ac)
	return ac, nil
}

func (s *ReplaceService) noteUpgradeFacts(kind core.JobKind, track *core.TrackSnapshot, ac *AcquisitionContext) error {
	if kind != core.JobKindUpgrade {
		return nil
	}
	history, err := s.evidence.UpgradeHistory(track.Evidence)
	if err != nil {
		return fmt.Errorf("read the upgrade history of track %s: %w", track.ID, err)
	}
	facts := &UpgradeFacts{History: history}
	if stored, err := s.evidence.Decode(track.Evidence); err == nil {
		facts.ReplacedWrittenAt = stored.CompletedAt
		facts.ReplacedBelow = core.SourceFormat{ID: stored.SourceFormatID, Kbps: stored.SourceKbps}.IsLowBitrate(s.floorKbps)
	}
	ac.Upgrade = facts
	return nil
}

func storedFileKnownWrong(codec ports.EvidenceCodec, track *core.TrackSnapshot) bool {
	catalog, stored := track.CatalogDuration, track.StoredDuration
	if catalog.Known() && stored.Known() && !catalog.SameRecording(stored) {
		return true
	}
	evidence, err := codec.Decode(track.Evidence)
	return err == nil && evidence.Grade == core.GradeF
}

func (s *ReplaceService) configureExclusion(ctx context.Context, ac *AcquisitionContext, track *core.TrackSnapshot) error {
	currentKey := s.sourceKeys.SourceKey(deref(track.AudioSourceURL))
	ac.preserveCurrentAudio(track, currentKey)
	if track.AudioSourceURL == nil {
		slog.InfoContext(ctx, "acquisition.replacing_unknown_source", logging.KeyTrackID, track.ID.String())
	}
	if len(ac.Replace.ExcludeKeys) > 0 {
		slog.InfoContext(ctx, "acquisition.replacing_source",
			logging.KeyTrackID, track.ID.String(), "excluded_keys", ac.Replace.ExcludeKeys)
	}
	return requireCurrentFileFact(track, currentKey)
}

func requireCurrentFileFact(track *core.TrackSnapshot, currentKey core.SourceKey) error {
	if currentKey != "" || track.StoredDuration.Known() {
		return nil
	}
	return ErrReplaceFactMissing
}
