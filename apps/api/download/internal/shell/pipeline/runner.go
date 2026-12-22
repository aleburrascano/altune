package pipeline

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/shell/matching"
	"altune/api/shared/clock"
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
	SourceKey core.SourceKey
	Grade     core.Grade
	NoSource  bool
}

type Replacer interface {
	ReplaceGated(ctx context.Context, job core.AcquisitionJob, track *core.TrackSnapshot, gate matching.ReplacementGate) (ReplaceAttempt, error)
}

type RunnerPorts struct {
	Ledger   ports.LibraryTracks
	Replacer Replacer
	Store    ports.UpgradeStore
	Evidence ports.EvidenceCodec
	InPlace  InPlace
	Timeout  clock.TimeoutFunc
}

type Runner struct {
	ledger   ports.LibraryTracks
	replacer Replacer
	store    ports.UpgradeStore
	timeout  clock.TimeoutFunc
	cfg      RunnerConfig
	recheck  inPlaceRechecker
}

var ErrMissingRunnerPort = errors.New("upgrade runner: a required port is missing")

func NewRunner(p RunnerPorts, cfg RunnerConfig) (*Runner, error) {
	missing := []struct {
		name string
		gone bool
	}{
		{"ledger", p.Ledger == nil},
		{"replacer", p.Replacer == nil},
		{"store", p.Store == nil},
		{"evidence", p.Evidence == nil},
		{"in-place check", !p.InPlace.chosen},
		{"timeout clock", p.Timeout == nil},
	}
	for _, port := range missing {
		if port.gone {
			return nil, fmt.Errorf("%w: %s", ErrMissingRunnerPort, port.name)
		}
	}
	return &Runner{ledger: p.Ledger, replacer: p.Replacer, store: p.Store, timeout: p.Timeout, cfg: cfg, recheck: inPlaceRechecker{ledger: p.Ledger, evidence: p.Evidence, inPlace: p.InPlace}}, nil
}

func MustNewRunner(p RunnerPorts, cfg RunnerConfig) *Runner {
	r, err := NewRunner(p, cfg)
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

func (r *Runner) ExecuteUpgrade(ctx context.Context, job core.AcquisitionJob) error {
	track, err := r.ledger.Get(ctx, job.TrackID, job.UserID)
	if errors.Is(err, core.ErrTrackNotFound) {
		slog.WarnContext(ctx, "acquisition.upgrade_track_not_found", logging.KeyTrackID, job.TrackID.String())
		return errDeletedBeforeTheRun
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
	return r.settle(ctx, upgradeTry{trackId: job.TrackID, from: gate.Current, attempt: attempt}, err)
}

type upgradeTry struct {
	trackId ids.TrackId
	from    core.Grade
	attempt ReplaceAttempt
}

func (r *Runner) settle(ctx context.Context, try upgradeTry, runErr error) error {
	result := outcomeOf(try.attempt, runErr)
	slog.InfoContext(ctx, "acquisition.upgrade_outcome",
		logging.KeyTrackID, try.trackId.String(),
		"outcome", string(result),
		"from", string(try.from),
		"to", string(try.attempt.Grade))
	if result == upgraded || ctx.Err() != nil {
		return runErr
	}
	settleCtx, cancel := settleContext(ctx, r.timeout)
	defer cancel()
	if err := r.record(settleCtx, try, result); err != nil {
		return err
	}
	if result == failed {
		return runErr
	}
	return fmt.Errorf("%w: %s", ErrKept, result)
}

func (r *Runner) record(ctx context.Context, try upgradeTry, result outcome) error {
	note := core.UpgradeAttempt{CountsAsTry: result.countsAsTry(), Outcome: string(result)}
	if result == keptCurrent {
		note.RejectedSourceKey = try.attempt.SourceKey
	}
	tries, err := r.store.NoteAttempt(ctx, try.trackId, note)
	if errors.Is(err, core.ErrTrackMissing) {
		slog.InfoContext(ctx, "acquisition.track_missing", logging.KeyTrackID, try.trackId.String())
		return fmt.Errorf("the track was deleted during its upgrade: %w", core.ErrLeaseLost)
	}
	if err != nil {
		slog.ErrorContext(ctx, "acquisition.upgrade_attempt_unrecorded",
			logging.KeyTrackID, try.trackId.String(), logging.KeyError, redact.LogError(err))
		return nil
	}
	if note.CountsAsTry && tries >= r.cfg.MaxTries {
		r.giveUp(ctx, try.trackId, try.from, tries)
	}
	return nil
}

func (r *Runner) giveUp(ctx context.Context, trackId ids.TrackId, current core.Grade, tries int) {
	reason := fmt.Sprintf("no source graded above %s after %d tries", current, tries)
	if err := r.store.GiveUp(ctx, trackId, core.PipelineGeneration, reason); err != nil {
		slog.ErrorContext(ctx, "acquisition.upgrade_give_up_unrecorded",
			logging.KeyTrackID, trackId.String(), logging.KeyError, redact.LogError(err))
		return
	}
	slog.InfoContext(ctx, "acquisition.upgrade_gave_up",
		logging.KeyTrackID, trackId.String(), "grade", string(current), "tries", tries, "reason", reason)
}

func (r *Runner) isSettled(track *core.TrackSnapshot, current core.Grade, stored core.SourceFormat) bool {
	switch {
	case current.IsBestAvailable(), current == core.GradeAUser:
		return true
	case current == core.GradeA:
		return !r.recheck.isUnchecked(track) && !stored.IsLowBitrate(r.cfg.LowBitrateFloorKbps)
	}
	return false
}
