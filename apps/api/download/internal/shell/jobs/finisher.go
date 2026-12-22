package jobs

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"altune/api/shared/random"
	"altune/api/shared/redact"
	"altune/api/shared/resilience"
	"context"
	"errors"
	"log/slog"
	"net/url"
	"time"
)

const (
	jobRetryBase   = 30 * time.Second
	jobRetryFactor = 4
	jobRetrySpread = 0.2
)

var jobRetryBackoff = resilience.MustUncappedBackoff(jobRetryBase, resilience.BackoffSettings{Factor: jobRetryFactor, Spread: jobRetrySpread})

func retryBackoff(attempts int, unit random.Unit) time.Duration {
	return jobRetryBackoff.DelayAt(min(attempts, pipeline.MaxAcquisitionAttempts), unit())
}

type queueRefuser interface {
	RefuseQueued(ctx context.Context, job core.AcquisitionJob) error
}

type jobFinisher struct {
	queue          ports.DownloadQueue
	log            *jobLog
	refuser        queueRefuser
	outcomes       ports.OutcomeRecorder
	unit           random.Unit
	timeout        clock.TimeoutFunc
	outcomeRecords background.Tracker
}

func (f *jobFinisher) releaseWithin(ctx context.Context, job core.Job, delay time.Duration) error {
	queueCtx, cancel := background.DetachWith(ctx, f.timeout, queueCallBudget)
	defer cancel()
	return f.queue.Release(queueCtx, job.TrackID, job.ClaimNumber, delay)
}

func (f *jobFinisher) settleWithin(ctx context.Context, job core.Job) error {
	queueCtx, cancel := background.DetachWith(ctx, f.timeout, queueCallBudget)
	defer cancel()
	return f.queue.Settle(queueCtx, job.TrackID, job.ClaimNumber)
}

type jobEnd struct {
	err      error
	shutdown bool
	refusal  refusal
}

type refusal int

const (
	refusalNotDue refusal = iota
	refusalWritten
	refusalNotNeeded
	refusalLeaseLost
	refusalNotWritten
)

func (e jobEnd) releasedForRetry() bool {
	return errors.Is(e.err, errJobPanicked) || errors.Is(e.err, pipeline.ErrAcquisitionRetryable) || errors.Is(e.err, pipeline.ErrTrackUnreadable)
}

func (f *jobFinisher) refuseWhenDue(ctx context.Context, job core.Job, end jobEnd) refusal {
	due := job.Run >= pipeline.MaxAcquisitionAttempts || errors.Is(end.err, pipeline.ErrTrackUnreadable)
	if end.shutdown || !end.releasedForRetry() || !due {
		return refusalNotDue
	}
	return f.refuse(ctx, job)
}

const LeaseLostReason = "lease_lost"

type jobCompletion struct {
	state   core.JobState
	reason  string
	level   slog.Level
	message string
	attrs   []any
}

func (f *jobFinisher) completeClaimedJob(ctx context.Context, job jobKey, end jobEnd) {
	trackId := job.track
	defer background.RecoverContext(ctx, "acquisition.job_completion_panic", logging.KeyTrackID, trackId.String())
	done := f.classifyJob(ctx, end)
	record := f.log.complete(job, done.state, done.reason)
	if done.state != core.JobRetrying {
		f.recordOutcome(ctx, record)
	}
	if done.message != "" {
		slog.Log(ctx, done.level, done.message, append([]any{logging.KeyTrackID, trackId.String()}, done.attrs...)...)
	}
}

var leaseLost = jobCompletion{state: core.JobCancelled, reason: LeaseLostReason, level: slog.LevelWarn, message: "background acquisition cancelled after lease loss"}

func (f *jobFinisher) classifyJob(ctx context.Context, end jobEnd) jobCompletion {
	err := end.err
	switch {
	case errors.Is(err, errJobPanicked) && end.refusal == refusalLeaseLost:
		return leaseLost
	case errors.Is(err, errJobPanicked) && (end.refusal == refusalWritten || end.refusal == refusalNotNeeded):
		return jobCompletion{state: core.JobFailed, reason: "panic"}
	case errors.Is(err, errJobPanicked):
		return jobCompletion{state: core.JobRetrying, reason: "panic"}
	case err != nil && end.shutdown:
		return jobCompletion{state: core.JobCancelled, reason: "shutdown", level: slog.LevelWarn, message: "background acquisition cancelled for shutdown"}
	case errors.Is(err, pipeline.ErrKept):
		return jobCompletion{state: core.JobKept}
	case errors.Is(err, core.ErrLeaseLost):
		return leaseLost
	case end.refusal == refusalLeaseLost:
		return leaseLost
	case errors.Is(err, pipeline.ErrTrackUnreadable) && end.refusal == refusalNotNeeded:
		reason := redact.LogError(err)
		return jobCompletion{state: core.JobFailed, reason: reason, level: slog.LevelError, message: "background acquisition gave up on a track it cannot read and left it as it was: the track is not pending", attrs: []any{logging.KeyError, reason}}
	case errors.Is(err, pipeline.ErrTrackUnreadable) && end.refusal == refusalWritten:
		reason := redact.LogError(err)
		return jobCompletion{state: core.JobFailed, reason: reason, level: slog.LevelError, message: "background acquisition refused a track it cannot read", attrs: []any{logging.KeyError, reason}}
	case errors.Is(err, pipeline.ErrTrackUnreadable):
		reason := redact.LogError(err)
		return jobCompletion{state: core.JobRetrying, reason: reason, level: slog.LevelWarn, message: "background acquisition released: the refusal of a track it cannot read was not written", attrs: []any{logging.KeyError, reason}}
	case errors.Is(err, pipeline.ErrAcquisitionRetryable) && end.refusal == refusalNotNeeded:
		reason := redact.LogError(err)
		return jobCompletion{state: core.JobFailed, reason: reason, level: slog.LevelError, message: "background acquisition gave up after its last run and left the track as it was: the track is not pending", attrs: []any{logging.KeyError, reason}}
	case errors.Is(err, pipeline.ErrAcquisitionRetryable) && end.refusal == refusalWritten:
		reason := redact.LogError(err)
		return jobCompletion{state: core.JobFailed, reason: reason, level: slog.LevelError, message: "background acquisition gave up after its last run", attrs: []any{logging.KeyError, reason}}
	case errors.Is(err, pipeline.ErrLibraryUnavailable):
		reason := redact.LogError(err)
		return jobCompletion{state: core.JobRetrying, reason: reason, level: slog.LevelWarn, message: "background acquisition released: the library could not read or write the track", attrs: []any{logging.KeyError, reason}}
	case errors.Is(err, pipeline.ErrAcquisitionRetryable):
		reason := redact.LogError(err)
		return jobCompletion{state: core.JobRetrying, reason: reason, level: slog.LevelInfo, message: "background acquisition will retry", attrs: []any{"reason", reason}}
	case err != nil && ctx.Err() != nil:
		return leaseLost
	case err != nil:
		reason := redact.LogError(err)
		return jobCompletion{state: core.JobFailed, reason: reason, level: slog.LevelError, message: "background acquisition failed", attrs: []any{logging.KeyError, reason}}
	default:
		return jobCompletion{state: core.JobSucceeded}
	}
}

func (f *jobFinisher) recordOutcome(ctx context.Context, record core.JobRecord) {
	if record.TrackID.IsZero() {
		return
	}
	var sourceHost string
	if record.State == core.JobSucceeded {
		sourceHost = hostOf(record.ResolvedSource)
	}
	f.outcomeRecords.Track(func() {
		recordCtx, cancel := background.DetachWith(ctx, f.timeout, OutcomeRecordTimeout)
		defer cancel()
		err := f.outcomes.Record(recordCtx, core.AcquisitionOutcome{
			TrackID:    record.TrackID,
			Outcome:    record.State,
			Reason:     record.Reason,
			ElapsedMs:  record.ElapsedMs,
			StageMs:    record.StageMs,
			SourceHost: sourceHost,
			Source:     record.Source,
			Stored:     record.Stored,
			Kind:       record.Kind,
			Run:        record.Run,
			Provenance: record.Provenance,

			Confidence:      record.Confidence,
			SourceKey:       record.SourceKey,
			TargetSeconds:   record.TargetSeconds,
			MeasuredSeconds: record.MeasuredSeconds,
		})
		if err != nil {
			slog.WarnContext(ctx, "acquisition.outcome_record_failed",
				logging.KeyTrackID, record.TrackID.String(), logging.KeyError, redact.LogError(err))
		}
	})
}

func (f *jobFinisher) finishJob(ctx context.Context, job core.Job, end jobEnd) {
	if end.shutdown {
		f.logQueueOutcome(ctx, "release", job.TrackID, f.releaseWithin(ctx, job, 0))
		return
	}
	if end.releasedForRetry() && (end.refusal == refusalNotDue || end.refusal == refusalNotWritten) {
		f.logQueueOutcome(ctx, "release", job.TrackID, f.releaseWithin(ctx, job, retryBackoff(job.Run, f.unit)))
		return
	}
	f.logQueueOutcome(ctx, "settle", job.TrackID, f.settleWithin(ctx, job))
}

func (f *jobFinisher) refuse(ctx context.Context, job core.Job) refusal {
	var refused error
	panicked := background.SafeRun(ctx, "acquisition_panic_fail_track", func() {
		refused = f.refuser.RefuseQueued(ctx, core.AcquisitionJob{UserID: job.UserID, TrackID: job.TrackID, Claim: job.ClaimNumber, SchedulerOwned: true})
	}, logging.KeyTrackID, job.TrackID.String())
	switch {
	case panicked != nil:
		return refusalNotWritten
	case refused == nil:
		return refusalWritten
	case errors.Is(refused, core.ErrLeaseLost):
		return refusalLeaseLost
	case errors.Is(refused, pipeline.ErrNothingToRefuse):
		return refusalNotNeeded
	default:
		return refusalNotWritten
	}
}

func (f *jobFinisher) logQueueOutcome(ctx context.Context, op string, trackID ids.TrackId, err error) {
	if err == nil {
		return
	}
	if errors.Is(err, core.ErrLeaseLost) {
		slog.WarnContext(ctx, "acquisition."+op+"_lease_lost", logging.KeyTrackID, trackID.String())
		return
	}
	slog.ErrorContext(ctx, "acquisition."+op+"_failed", logging.KeyTrackID, trackID.String(), logging.KeyError, err)
}

func hostOf(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	return u.Hostname()
}
