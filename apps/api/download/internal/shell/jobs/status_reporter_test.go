package jobs_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/core"
	"altune/api/download/internal/shell/jobs"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/ids"
	"altune/api/shared/timingtest"
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestBackgroundScheduler_StatusQueueDrainsAndCountsShutdownRejections(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ledger := &burstLedger{started: make(chan struct{}), release: make(chan struct{})}
		close(ledger.release)
		svc := newTestAcquirer(ledger, pipeline.NewSourceRegistry(&downloadtest.FakeAudioSearcher{}))
		const workers = 1
		scheduler := newTestScheduler(t, svc, withTestWorkers(workers))

		userId := ids.NewUserId(ids.Real())
		if outcome, err := scheduler.Schedule(t.Context(), userId, ids.NewTrackId()); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("schedule: %v, %v", outcome, err)
		}
		awaitIdle(t, scheduler, time.Sleep)

		status := scheduler.Status(t.Context())
		if status.QueueDepth != 0 {
			t.Errorf("queue depth after drain = %d, want 0", status.QueueDepth)
		}
		if status.Workers != workers {
			t.Errorf("queue capacity = %d, want %d (worker count)", status.Workers, workers)
		}

		scheduler.Shutdown(timingtest.CleanupContext(t))
		outcome, err := scheduler.ScheduleReplace(t.Context(), userId, ids.NewTrackId())
		if err != nil || outcome != core.ScheduleShuttingDown {
			t.Fatalf("schedule after shutdown = %v, %v, want ScheduleShuttingDown", outcome, err)
		}
		if got := scheduler.Status(t.Context()).Rejected; got != 1 {
			t.Errorf("rejected after shutdown refusal = %d, want 1", got)
		}
	})
}

func TestAcquisitionStatus_CountsSucceededAndFailedJobsApart(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		succeeding := newOutcomeScheduler(t, nil)
		for range 5 {
			finishOneJob(t, succeeding, time.Sleep)
		}
		failing := newOutcomeScheduler(t, errors.New("yt-dlp exited 1"))
		finishOneJob(t, failing, time.Sleep)

		if got := succeeding.Status(t.Context()); got.Succeeded != 5 || got.Failed != 0 || len(got.Recent) != 5 {
			t.Errorf("succeeding scheduler status = succeeded %d, failed %d, recent %d, want 5, 0, 5", got.Succeeded, got.Failed, len(got.Recent))
		}
		got := failing.Status(t.Context())
		if got.Succeeded != 0 || got.Failed != 1 {
			t.Errorf("failing scheduler status = succeeded %d, failed %d, want 0, 1", got.Succeeded, got.Failed)
		}
		if len(got.Recent) != 1 || got.Recent[0].State != core.JobFailed || got.Recent[0].Reason == "" {
			t.Errorf("recent = %+v, want one failed entry with a reason", got.Recent)
		}
	})
}

func TestAcquisitionStatus_ReportsVerifySkipsAndFingerprintVerification(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		skips := &jobs.VerifySkipCounter{}
		fingerprinted := false
		s := newTestScheduler(t, outcomeAcquirer{}, withTestVerification(skips.Count, func() bool { return fingerprinted }))
		t.Cleanup(func() { s.Shutdown(timingtest.CleanupContext(t)) })

		before := s.Status(t.Context())
		skips.RecordVerifySkip("decode_timeout")
		skips.RecordVerifySkip("identify_failed")
		fingerprinted = true
		after := s.Status(t.Context())

		if before.VerifySkipped != 0 || before.Verification.FingerprintVerified {
			t.Errorf("before = %d skips, verified %v, want 0 and false", before.VerifySkipped, before.Verification.FingerprintVerified)
		}
		if after.VerifySkipped != 2 || !after.Verification.FingerprintVerified {
			t.Errorf("after = %d skips, verified %v, want 2 and true", after.VerifySkipped, after.Verification.FingerprintVerified)
		}
	})
}

type backlogQueue struct {
	*memJobQueue
	pending   int
	oldestAge time.Duration
}

func (q backlogQueue) PendingDepth(context.Context) (int, time.Duration, error) {
	return q.pending, q.oldestAge, nil
}

type gatedAcquirer struct {
	running chan struct{}
	release chan struct{}
}

func (a gatedAcquirer) Execute(context.Context, core.AcquisitionJob) error {
	a.running <- struct{}{}
	<-a.release
	return nil
}

func (a gatedAcquirer) ExecuteReplace(ctx context.Context, job core.AcquisitionJob) error {
	return a.Execute(ctx, core.AcquisitionJob{UserID: job.UserID, TrackID: job.TrackID})
}

func (gatedAcquirer) RefuseQueued(context.Context, core.AcquisitionJob) error { return nil }

func TestSchedulerStatus_QueueDepthIsThePendingBacklogNotInFlight(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		queue := backlogQueue{memJobQueue: newMemJobQueue(make(chan struct{}, 1)), pending: 5, oldestAge: 90 * time.Second}
		acq := gatedAcquirer{running: make(chan struct{}, 2), release: make(chan struct{})}
		s := newTestScheduler(t, acq, withTestWorkers(2), withTestQueue(queue), withTestPollInterval(time.Millisecond))
		t.Cleanup(func() { s.Shutdown(timingtest.CleanupContext(t)) })
		t.Cleanup(func() { close(acq.release) })
		userId := ids.NewUserId(ids.Real())
		for range 2 {
			if outcome, err := s.Schedule(t.Context(), userId, ids.NewTrackId()); err != nil || outcome != core.ScheduleAccepted {
				t.Fatalf("schedule: %v, %v", outcome, err)
			}
		}
		for range 2 {
			<-acq.running
		}

		got := s.Status(t.Context())
		if got.QueueDepth != 5 || !got.QueueDepthKnown {
			t.Errorf("QueueDepth = %d known %v, want 5 pending jobs, known", got.QueueDepth, got.QueueDepthKnown)
		}
		if got.InFlight != 2 {
			t.Errorf("InFlight = %d, want 2", got.InFlight)
		}
		if got.OldestPendingAge != 90*time.Second {
			t.Errorf("OldestPendingAge = %v, want 90s", got.OldestPendingAge)
		}
	})
}

type failingDepthQueue struct{ *memJobQueue }

func (failingDepthQueue) PendingDepth(context.Context) (int, time.Duration, error) {
	return 0, 0, errors.New("db down")
}

func TestSchedulerStatus_QueueDepthKnownFalseWhenDepthReadFails(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newTestScheduler(t, nil, withTestWorkers(2), withTestQueue(failingDepthQueue{newMemJobQueue(nil)}))
		t.Cleanup(func() { s.Shutdown(timingtest.CleanupContext(t)) })

		if got := s.Status(t.Context()); got.QueueDepthKnown {
			t.Errorf("QueueDepthKnown = true after a failed depth read, want false")
		}
	})
}
