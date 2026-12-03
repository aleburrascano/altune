package service

import (
	"altune/go-api/internal/download/internal/domain"
	"altune/go-api/internal/download/internal/ports"
	"altune/go-api/internal/shared/logging"
	"context"
	"log/slog"
	"time"
)

type statusReporterDeps struct {
	Gate                *admission
	Log                 *jobLog
	Pending             *pendingTracker
	Runner              *jobRunner
	Queue               ports.DownloadQueue
	Intake              *intake
	Verification        domain.Verification
	SkipCount           func() uint64
	FingerprintVerified func() bool
	Workers             int
}

type statusReporter struct {
	deps statusReporterDeps
}

func newStatusReporter(deps statusReporterDeps) *statusReporter {
	return &statusReporter{deps: deps}
}

func (r *statusReporter) Status(ctx context.Context) domain.SchedulerStatus {
	d := r.deps
	jobs, recent := d.Log.snapshot()
	succeeded, failed := d.Log.counts()
	pending, oldestAge, depthKnown := r.pendingDepth(ctx)
	verification := d.Verification
	verification.FingerprintVerified = d.FingerprintVerified()
	return domain.SchedulerStatus{
		InFlight:         d.Runner.inFlight(),
		Pending:          d.Pending.size(),
		Succeeded:        succeeded,
		Failed:           failed,
		Rejected:         d.Intake.rejections(),
		VerifySkipped:    d.SkipCount(),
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

func (r *statusReporter) pendingDepth(ctx context.Context) (int, time.Duration, bool) {
	pending, oldestAge, err := r.deps.Queue.PendingDepth(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "acquisition.pending_depth_failed", logging.KeyError, err)
		return 0, 0, false
	}
	return pending, oldestAge, true
}
