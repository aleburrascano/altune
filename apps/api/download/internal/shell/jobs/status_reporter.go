package jobs

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"context"
	"log/slog"
	"time"
)

type statusReporterDeps struct {
	Gate                *intakeGate
	Log                 *jobLog
	Runner              *jobRunner
	Queue               ports.DownloadQueue
	Intake              *intake
	Verification        core.Verification
	VerifySkips         func() uint64
	FingerprintVerified func() bool
	Workers             int
}

type statusReporter struct {
	deps statusReporterDeps
}

func newStatusReporter(deps statusReporterDeps) *statusReporter {
	return &statusReporter{deps: deps}
}

func (r *statusReporter) Status(ctx context.Context) core.SchedulerStatus {
	d := r.deps
	jobs, recent := d.Log.snapshot()
	succeeded, failed := d.Log.counts()
	pending, oldestAge, depthKnown := r.pendingDepth(ctx)
	verification := d.Verification
	verification.FingerprintVerified = d.FingerprintVerified()
	return core.SchedulerStatus{
		InFlight:         d.Runner.inFlight(),
		Succeeded:        succeeded,
		Failed:           failed,
		Rejected:         d.Intake.rejections(),
		VerifySkipped:    d.VerifySkips(),
		Paused:           d.Gate.paused.Load(),
		QueueDepth:       pending,
		OldestPendingAge: oldestAge,
		QueueDepthKnown:  depthKnown,
		Workers:          d.Workers,
		Verification:     verification,
		ActiveJobs:       jobs,
		Recent:           recent,
	}
}

func (r *statusReporter) StageOf(trackID ids.TrackId, claimNumber core.ClaimNumber) string {
	return r.deps.Log.stageOf(jobKey{track: trackID, claim: claimNumber})
}

func (r *statusReporter) pendingDepth(ctx context.Context) (int, time.Duration, bool) {
	pending, oldestAge, err := r.deps.Queue.PendingDepth(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "acquisition.pending_depth_failed", logging.KeyError, err)
		return 0, 0, false
	}
	return pending, oldestAge, true
}
