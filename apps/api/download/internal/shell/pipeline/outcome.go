package pipeline

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/events"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"altune/api/shared/music"
	"altune/api/shared/redact"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

const settleBudget = 10 * time.Second

type outcomeReporter struct {
	ledger  ports.LibraryTracks
	events  events.Publisher
	timeout clock.TimeoutFunc
}

type retryPolicy func(job core.AcquisitionJob, err error) bool

func neverRetry(core.AcquisitionJob, error) bool { return false }

func WillRetry(job core.AcquisitionJob, err error) bool {
	return job.Attempt > 0 && job.Attempt < MaxAcquisitionAttempts && isTransientError(err)
}

func settleContext(ctx context.Context, timeout clock.TimeoutFunc) (context.Context, context.CancelFunc) {
	return background.DetachWith(ctx, timeout, settleBudget)
}

func (o outcomeReporter) settleExecute(ctx context.Context, err error, ac *AcquisitionContext) error {
	terminal, err := o.settledError(ctx, ac.Job, err, WillRetry)
	if !terminal {
		return err
	}
	return o.reportAcquireError(ctx, err, ac)
}

func (o outcomeReporter) settleReplace(ctx context.Context, err error, retry retryPolicy, ac *AcquisitionContext) error {
	terminal, err := o.settledError(ctx, ac.Job, err, retry)
	if !terminal {
		return err
	}
	return o.reportReplaceError(ctx, err, ac)
}

func (o outcomeReporter) settledError(ctx context.Context, job core.AcquisitionJob, err error, retry retryPolicy) (terminal bool, settled error) {
	timedOut := ownBudgetSpent(ctx)
	if errors.Is(err, core.ErrLeaseLost) || (!timedOut && job.CancelledByScheduler(ctx)) {
		return false, err
	}
	err = ownTimeout(ctx, err)
	if retry(job, err) {
		return false, o.retryUnlessDeleted(ctx, job, err)
	}
	return true, err
}

func (o outcomeReporter) retryUnlessDeleted(ctx context.Context, job core.AcquisitionJob, err error) error {
	settleCtx, cancel := settleContext(ctx, o.timeout)
	defer cancel()
	if trackIsGone(settleCtx, o.ledger, job) {
		return errors.Join(err, core.ErrLeaseLost)
	}
	return fmt.Errorf("%w: %w", ErrAcquisitionRetryable, err)
}

func (o outcomeReporter) reportReplaceError(ctx context.Context, err error, ac *AcquisitionContext) error {
	userId, trackId := ac.Job.UserID, ac.Job.TrackID
	reason := rejectionAwareReason(ctx, trackId, err, ac)
	settleCtx, cancel := settleContext(ctx, o.timeout)
	defer cancel()
	if trackIsGone(settleCtx, o.ledger, ac.Job) {
		return errors.Join(err, core.ErrLeaseLost)
	}
	o.events.Publish(settleCtx, userId, events.TrackReplaceFailed{
		TrackID: trackId.String(),
		Reason:  reason,
		Attempt: ac.Job.Claim.AttemptNumber(),
	})
	return err
}

func (o outcomeReporter) reportAcquireError(ctx context.Context, err error, ac *AcquisitionContext) error {
	userId, trackId := ac.Job.UserID, ac.Job.TrackID
	reason := rejectionAwareReason(ctx, trackId, err, ac)
	settleCtx, cancel := settleContext(ctx, o.timeout)
	defer cancel()
	switch o.failTrack(settleCtx, ac.Job, reason) {
	case failLeaseLost:
		return errors.Join(err, core.ErrLeaseLost)
	case failNotPersisted:
		return fmt.Errorf("%w: %w: %w", ErrAcquisitionRetryable, ErrLibraryUnavailable, err)
	case failPersisted, failAlreadySettled:
	}
	o.events.Publish(settleCtx, userId, events.TrackAcquisitionFailed{
		TrackID: trackId.String(),
		Reason:  reason,
		Attempt: ac.Job.Claim.AttemptNumber(),
	})
	return err
}

func trackIsGone(ctx context.Context, ledger ports.LibraryTracks, job core.AcquisitionJob) bool {
	_, err := ledger.Get(ctx, job.TrackID, job.UserID)
	if !errors.Is(err, core.ErrTrackNotFound) {
		return false
	}
	slog.InfoContext(ctx, "acquisition.track_missing", logging.KeyTrackID, job.TrackID.String())
	return true
}

func rejectionAwareReason(ctx context.Context, trackId ids.TrackId, err error, ac *AcquisitionContext) string {
	summary := SummarizeRejections(ac.Rejections)
	if summary == "" {
		return failureReason(err)
	}
	slog.InfoContext(ctx, "acquisition.rejection_summary",
		logging.KeyTrackID, trackId.String(), "summary", summary)
	return music.JoinFailureReason(failureCode(err), summary)
}

func (o outcomeReporter) completed(ctx context.Context, job core.AcquisitionJob, audioRef core.AudioRef) {
	slog.InfoContext(ctx, "track_acquisition_completed",
		logging.KeyTrackID, job.TrackID.String(),
		"audio_ref", audioRef,
	)
	o.events.Publish(ctx, job.UserID, events.TrackAcquisitionCompleted{
		TrackID: job.TrackID.String(),
		Attempt: job.Claim.AttemptNumber(),
	})
}

type failResult int

const (
	failPersisted failResult = iota + 1
	failAlreadySettled
	failLeaseLost
	failNotPersisted
)

func (o outcomeReporter) failTrack(ctx context.Context, job core.AcquisitionJob, reason string) failResult {
	return failResultOf(ctx, job.TrackID, o.ledger.Fail(ctx, job.TrackClaim(), reason))
}

func failResultOf(ctx context.Context, trackId ids.TrackId, err error) failResult {
	switch {
	case err == nil:
		return failPersisted
	case errors.Is(err, core.ErrIllegalTransition):
		slog.InfoContext(ctx, "mark_failed: track already settled, failure ignored",
			logging.KeyTrackID, trackId.String(), logging.KeyError, redact.LogError(err))
		return failAlreadySettled
	case errors.Is(err, core.ErrLeaseLost):
		slog.InfoContext(ctx, "mark_failed: lease lost, failure not persisted",
			logging.KeyTrackID, trackId.String(), logging.KeyError, redact.LogError(err))
		return failLeaseLost
	case errors.Is(err, core.ErrTrackNotFound):
		slog.InfoContext(ctx, "acquisition.track_missing", logging.KeyTrackID, trackId.String())
		return failLeaseLost
	}
	slog.ErrorContext(ctx, "mark_failed: could not persist failure",
		logging.KeyTrackID, trackId.String(), logging.KeyError, redact.LogError(err))
	return failNotPersisted
}

func (o outcomeReporter) refuseQueued(ctx context.Context, job core.AcquisitionJob) error {
	settleCtx, cancel := settleContext(ctx, o.timeout)
	defer cancel()
	switch failResultOf(settleCtx, job.TrackID, o.ledger.Refuse(settleCtx, job.TrackClaim())) {
	case failNotPersisted:
		return fmt.Errorf("%w: %w: the refusal was not written", ErrAcquisitionRetryable, ErrLibraryUnavailable)
	case failLeaseLost:
		return fmt.Errorf("the refusal found the track claimed again or deleted: %w", core.ErrLeaseLost)
	case failAlreadySettled:
		return ErrNothingToRefuse
	case failPersisted:
	}
	o.events.Publish(settleCtx, job.UserID, events.TrackAcquisitionFailed{
		TrackID: job.TrackID.String(),
		Reason:  string(music.FailureAcquisitionRefused),
		Attempt: job.Claim.AttemptNumber(),
	})
	return nil
}
