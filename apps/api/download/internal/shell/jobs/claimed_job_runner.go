package jobs

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/events"
	"altune/api/shared/logging"
	"altune/api/shared/redact"
	"context"
	"errors"
	"log/slog"
	"sync/atomic"
	"time"
)

type jobRunner struct {
	svc               acquirer
	events            events.Publisher
	queue             ports.DownloadQueue
	log               *jobLog
	finisher          *jobFinisher
	pending           *pendingTracker
	upgrades          UpgradeLane
	ticker            clock.TickerFunc
	timeout           clock.TimeoutFunc
	now               clock.Func
	heartbeatInterval time.Duration
	leaseDuration     time.Duration
	inflightCount     atomic.Int64
}

func (r *jobRunner) inFlight() int { return int(r.inflightCount.Load()) }

func (r *jobRunner) commitCheckFor(job core.Job) func(context.Context) error {
	if job.Kind != core.JobKindUpgrade {
		return nil
	}
	return func(ctx context.Context) error {
		return r.queue.VerifyLease(ctx, job.TrackID, job.ClaimNumber)
	}
}

func (r *jobRunner) eventsFor(kind core.JobKind) events.Publisher {
	if kind == core.JobKindUpgrade {
		return events.NoopPublisher()
	}
	return r.events
}

func (r *jobRunner) runClaimedJob(ctx context.Context, job core.Job) {
	run := r.acquisitionRunFor(job.Kind)

	jobCtx, cancelJob := r.jobContextFor(ctx, job)
	defer cancelJob()

	heartbeatDone := make(chan struct{})
	background.Go(jobCtx, "acquisition.heartbeat_panic", func() { r.heartbeatLoop(jobCtx, job, cancelJob, heartbeatDone) })

	work := r.startClaimedJob(job)
	jobErr := r.executeClaimedJob(jobCtx, run, work)
	if jobErr != nil && !errors.Is(jobErr, errJobPanicked) {
		slog.WarnContext(jobCtx, "acquisition.job_ended_with_error", logging.KeyTrackID, job.TrackID.String(), "kind", string(job.Kind), logging.KeyError, redact.LogError(jobErr))
	}
	end := jobEnd{err: jobErr, shutdown: ctx.Err() != nil}
	r.finisher.completeClaimedJob(jobCtx, keyOf(job), end)
	r.stopClaimedJob(cancelJob, heartbeatDone)

	finishCtx, cancelFinish := background.DetachCancelable(jobCtx)
	defer cancelFinish()
	r.finisher.finishJob(finishCtx, job, end)
}

func (r *jobRunner) startClaimedJob(job core.Job) core.AcquisitionJob {
	key := keyOf(job)
	r.inflightCount.Add(1)
	r.pending.claim(job.TrackID.String(), job.Kind, job.ClaimNumber)
	r.log.register(key, "")
	r.log.markRunning(key)
	r.log.update(key, func(rec *core.JobRecord) {
		rec.Kind = job.Kind
		rec.Run = job.Run
	})
	reporter := schedulerJobReporter{log: r.log, events: r.eventsFor(job.Kind), job: key, userId: job.UserID}
	reporter.Timing("queue", job.Waited)
	return core.AcquisitionJob{
		UserID:         job.UserID,
		TrackID:        job.TrackID,
		Attempt:        job.Run,
		Claim:          job.ClaimNumber,
		SchedulerOwned: true,
		Reporter:       reporter,
		CommitCheck:    r.commitCheckFor(job),
	}
}

func (r *jobRunner) stopClaimedJob(cancelJob context.CancelFunc, heartbeatDone <-chan struct{}) {
	cancelJob()
	<-heartbeatDone
	r.inflightCount.Add(-1)
}

func (r *jobRunner) acquisitionRunFor(kind core.JobKind) acquisitionRun {
	switch kind {
	case core.JobKindReplace:
		return r.svc.ExecuteReplace
	case core.JobKindUpgrade:
		return r.upgrades.runner.ExecuteUpgrade
	case core.JobKindAcquire:
		return r.svc.Execute
	}
	return r.svc.Execute
}

func (r *jobRunner) jobContextFor(ctx context.Context, job core.Job) (context.Context, context.CancelFunc) {
	jobCtx, cancelJob := context.WithCancel(ctx)
	if !job.CorrelationID.IsZero() {
		jobCtx = logging.ContextWithCorrelationID(jobCtx, job.CorrelationID)
	}
	return jobCtx, cancelJob
}

func (r *jobRunner) executeClaimedJob(ctx context.Context, run acquisitionRun, job core.AcquisitionJob) error {
	trackId := job.TrackID
	var err error
	if panicked := background.SafeRun(ctx, "acquisition_panic", func() { err = run(ctx, job) }, logging.KeyTrackID, trackId.String()); panicked != nil {
		err = errJobPanicked
	}
	return err
}

var errJobPanicked = errors.New("acquisition job panicked")

type acquisitionRun func(ctx context.Context, job core.AcquisitionJob) error

func (r *jobRunner) heartbeatLoop(ctx context.Context, job core.Job, cancelJob context.CancelFunc, done chan<- struct{}) {
	defer close(done)
	ticks, stop := r.ticker(r.heartbeatInterval)
	defer stop()
	lastSuccess := r.now()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticks:
			if !r.sendHeartbeat(ctx, job, &lastSuccess) {
				cancelJob()
				return
			}
		}
	}
}

func (r *jobRunner) sendHeartbeat(jobCtx context.Context, job core.Job, lastSuccess *time.Time) bool {
	ctx, cancel := background.DetachWith(jobCtx, r.timeout, queueCallBudget)
	defer cancel()
	err := r.queue.Heartbeat(ctx, job.TrackID, job.ClaimNumber, r.leaseDuration)
	if err == nil {
		*lastSuccess = r.now()
		return true
	}
	if errors.Is(err, core.ErrLeaseLost) {
		slog.WarnContext(ctx, "acquisition.lease_lost", logging.KeyTrackID, job.TrackID.String())
		return false
	}
	if r.now().Sub(*lastSuccess) >= r.leaseDuration {
		slog.ErrorContext(ctx, "acquisition.heartbeat_lease_expired", logging.KeyTrackID, job.TrackID.String(), logging.KeyError, err)
		return false
	}
	slog.ErrorContext(ctx, "acquisition.heartbeat_failed", logging.KeyTrackID, job.TrackID.String(), logging.KeyError, err)
	return true
}
