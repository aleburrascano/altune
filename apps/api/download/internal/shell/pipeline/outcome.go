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
	job := ac.Job
	return o.settle(ctx, job, err, WillRetry, func(err error) error {
		return o.reportAcquireError(ctx, job, err, ac)
	})
}

func (o outcomeReporter) settleReplace(ctx context.Context, err error, retry retryPolicy, ac *AcquisitionContext) error {
	job := ac.Job
	return o.settle(ctx, job, err, retry, func(err error) error {
		return o.reportReplaceError(ctx, job.UserID, job.TrackID, err, ac)
	})
}

func (o outcomeReporter) settle(ctx context.Context, job core.AcquisitionJob, err error, retry retryPolicy, reportTerminal func(error) error) error {
	timedOut := ownBudgetSpent(ctx)
	if errors.Is(err, core.ErrLeaseLost) || (!timedOut && job.CancelledByScheduler(ctx)) {
		return err
	}
	err = ownTimeout(ctx, err)
	if retry(job, err) {
		return fmt.Errorf("%w: %w", ErrAcquisitionRetryable, err)
	}
	return reportTerminal(err)
}

func (o outcomeReporter) reportReplaceError(ctx context.Context, userId ids.UserId, trackId ids.TrackId, err error, ac *AcquisitionContext) error {
	reason := rejectionAwareReason(ctx, trackId, err, ac)
	settleCtx, cancel := settleContext(ctx, o.timeout)
	defer cancel()
	o.events.Publish(settleCtx, userId, events.TrackReplaceFailed{
		TrackID: trackId.String(),
		Reason:  reason,
	})
	return err
}

func (o outcomeReporter) reportAcquireError(ctx context.Context, job core.AcquisitionJob, err error, ac *AcquisitionContext) error {
	userId, trackId := job.UserID, job.TrackID
	reason := rejectionAwareReason(ctx, trackId, err, ac)
	settleCtx, cancel := settleContext(ctx, o.timeout)
	defer cancel()
	if o.failTrack(settleCtx, job.Claim, trackId, userId, reason) == failLeaseLost {
		return errors.Join(err, core.ErrLeaseLost)
	}
	o.events.Publish(settleCtx, userId, events.TrackAcquisitionFailed{
		TrackID: trackId.String(),
		Reason:  reason,
	})
	return err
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

func (o outcomeReporter) completed(ctx context.Context, userId ids.UserId, trackId ids.TrackId, audioRef string) {
	slog.InfoContext(ctx, "track_acquisition_completed",
		logging.KeyTrackID, trackId.String(),
		"audio_ref", audioRef,
	)
	o.events.Publish(ctx, userId, events.TrackAcquisitionCompleted{
		TrackID: trackId.String(),
	})
}

func (o outcomeReporter) markFailed(ctx context.Context, claim core.ClaimNumber, trackId ids.TrackId, userId ids.UserId, reason string) bool {
	return o.failTrack(ctx, claim, trackId, userId, reason) == failPersisted
}

type failResult int

const (
	failPersisted failResult = iota + 1
	failAlreadySettled
	failLeaseLost
	failNotPersisted
)

func (o outcomeReporter) failTrack(ctx context.Context, claim core.ClaimNumber, trackId ids.TrackId, userId ids.UserId, reason string) failResult {
	err := o.ledger.Fail(ctx, trackId, userId, claim, reason)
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
	}
	slog.ErrorContext(ctx, "mark_failed: could not persist failure",
		logging.KeyTrackID, trackId.String(), logging.KeyError, redact.LogError(err))
	return failNotPersisted
}

func (o outcomeReporter) refuseQueued(ctx context.Context, job core.AcquisitionJob) {
	settleCtx, cancel := settleContext(ctx, o.timeout)
	defer cancel()
	if !o.markFailed(settleCtx, job.Claim, job.TrackID, job.UserID, string(music.FailureAcquisitionRefused)) {
		return
	}
	o.events.Publish(settleCtx, job.UserID, events.TrackAcquisitionFailed{
		TrackID: job.TrackID.String(),
		Reason:  string(music.FailureAcquisitionRefused),
	})
}
