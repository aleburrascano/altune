package pipeline

import (
	"altune/api/download/internal/domain"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/service/matching"
	"altune/api/shared/background"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"altune/api/shared/redact"
	"context"
	"errors"
	"fmt"
	"log/slog"
)

var ErrKept = errors.New("upgrade kept the current file")

type RunnerConfig struct {
	MaxTries            int
	LowBitrateFloorKbps int
}

type ReplaceAttempt struct {
	SourceKey string
	Grade     domain.Grade
	NoSource  bool
}

type Replacer interface {
	ReplaceGated(ctx context.Context, job domain.AcquisitionJob, track *domain.TrackSnapshot, gate matching.ReplacementGate) (ReplaceAttempt, error)
}

type Runner struct {
	ledger   ports.LibraryTracks
	replacer Replacer
	store    ports.UpgradeStore
	cfg      RunnerConfig
	recheck  inPlaceRechecker
}

var ErrMissingRunnerPort = errors.New("replacement: a required runner port is missing")

func NewRunner(ledger ports.LibraryTracks, replacer Replacer, store ports.UpgradeStore, evidence ports.EvidenceCodec, cfg RunnerConfig, inPlace InPlace) (*Runner, error) {
	missing := []struct {
		name string
		gone bool
	}{
		{"ledger", ledger == nil},
		{"replacer", replacer == nil},
		{"store", store == nil},
		{"evidence", evidence == nil},
	}
	for _, port := range missing {
		if port.gone {
			return nil, fmt.Errorf("%w: %s", ErrMissingRunnerPort, port.name)
		}
	}
	return &Runner{ledger: ledger, replacer: replacer, store: store, cfg: cfg, recheck: inPlaceRechecker{evidence: evidence, inPlace: inPlace}}, nil
}

func MustNewRunner(ledger ports.LibraryTracks, replacer Replacer, store ports.UpgradeStore, evidence ports.EvidenceCodec, cfg RunnerConfig, inPlace InPlace) *Runner {
	r, err := NewRunner(ledger, replacer, store, evidence, cfg, inPlace)
	if err != nil {
		panic(err)
	}
	return r
}

type outcome string

const (
	upgraded       outcome = "upgraded"
	keptCurrent    outcome = "kept_current"
	noBetterSource outcome = "no_better_source"
	failed         outcome = "failed"
)

func outcomeOf(attempt ReplaceAttempt, err error) outcome {
	switch {
	case err == nil:
		return upgraded
	case errors.Is(err, matching.ErrNotAnUpgrade):
		return keptCurrent
	case attempt.NoSource:
		return noBetterSource
	default:
		return failed
	}
}

func (o outcome) countsAsTry() bool { return o == keptCurrent || o == noBetterSource }

func (r *Runner) ExecuteUpgrade(ctx context.Context, job domain.AcquisitionJob) error {
	track, err := r.ledger.Get(ctx, job.TrackID, job.UserID)
	if errors.Is(err, domain.ErrTrackNotFound) {
		slog.WarnContext(ctx, "acquisition.upgrade_track_not_found", logging.KeyTrackID, job.TrackID.String())
		return nil
	}
	if err != nil {
		return fmt.Errorf("get track: %w", err)
	}
	stored := r.recheck.inPlaceEvidenceOf(track.Evidence)
	current := stored.Grade
	if !track.Streamable || r.isSettled(track, current, stored.Format()) {
		slog.InfoContext(ctx, "acquisition.upgrade_skipped", logging.KeyTrackID, job.TrackID.String())
		return nil
	}
	current, settled, err := r.recheck.recheckedGrade(ctx, track, stored, current)
	if err != nil || settled {
		return err
	}
	if isUserUpload(track) {
		slog.InfoContext(ctx, "acquisition.upgrade_skipped", logging.KeyTrackID, job.TrackID.String())
		return nil
	}
	gate := matching.ReplacementGate{
		Current:       current,
		CatalogLength: track.CatalogDuration,
		StoredLength:  track.StoredDuration,
	}
	if stored.Format().IsLowBitrate(r.cfg.LowBitrateFloorKbps) {
		gate.Stored = stored.Format()
		gate.FloorKbps = r.cfg.LowBitrateFloorKbps
	}
	attempt, err := r.replacer.ReplaceGated(ctx, job, track, gate)
	return r.settle(ctx, job.TrackID, gate, attempt, err)
}

func (r *Runner) settle(ctx context.Context, trackId ids.TrackId, gate matching.ReplacementGate, attempt ReplaceAttempt, runErr error) error {
	result := outcomeOf(attempt, runErr)
	slog.InfoContext(ctx, "acquisition.upgrade_outcome",
		logging.KeyTrackID, trackId.String(),
		"outcome", string(result),
		"from", string(gate.Current),
		"to", string(attempt.Grade))
	if result == upgraded || ctx.Err() != nil {
		return runErr
	}
	settleCtx, cancel := background.Detach(ctx, settleBudget)
	defer cancel()
	r.record(settleCtx, trackId, gate, attempt, result)
	if result == failed {
		return runErr
	}
	return fmt.Errorf("%w: %s", ErrKept, result)
}

func (r *Runner) record(ctx context.Context, trackId ids.TrackId, gate matching.ReplacementGate, attempt ReplaceAttempt, result outcome) {
	note := domain.UpgradeAttempt{CountsAsTry: result.countsAsTry(), Outcome: string(result)}
	if result == keptCurrent {
		note.RejectedSourceKey = attempt.SourceKey
	}
	tries, err := r.store.NoteAttempt(ctx, trackId, note)
	if err != nil {
		slog.ErrorContext(ctx, "acquisition.upgrade_attempt_unrecorded",
			logging.KeyTrackID, trackId.String(), logging.KeyError, redact.LogError(err))
		return
	}
	if note.CountsAsTry && tries >= r.cfg.MaxTries {
		r.giveUp(ctx, trackId, gate.Current, tries)
	}
}

func (r *Runner) giveUp(ctx context.Context, trackId ids.TrackId, current domain.Grade, tries int) {
	reason := fmt.Sprintf("no source graded above %s after %d tries", current, tries)
	if err := r.store.GiveUp(ctx, trackId, domain.PipelineGeneration, reason); err != nil {
		slog.ErrorContext(ctx, "acquisition.upgrade_give_up_unrecorded",
			logging.KeyTrackID, trackId.String(), logging.KeyError, redact.LogError(err))
		return
	}
	slog.InfoContext(ctx, "acquisition.upgrade_gave_up",
		logging.KeyTrackID, trackId.String(), "grade", string(current), "tries", tries, "reason", reason)
}

func (r *Runner) isSettled(track *domain.TrackSnapshot, current domain.Grade, stored domain.SourceFormat) bool {
	switch {
	case current.IsBestAvailable(), current == domain.GradeAUser:
		return true
	case current == domain.GradeA:
		return !r.recheck.isUnchecked(track) && !stored.IsLowBitrate(r.cfg.LowBitrateFloorKbps)
	}
	return false
}
