package jobs_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"altune/api/shared/timingtest"
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

type recordingUpgrader struct{ ranTracks }

func (u *recordingUpgrader) ExecuteUpgrade(_ context.Context, job core.AcquisitionJob) error {
	u.record(job.TrackID)
	return nil
}

func TestScheduler_ABurstOfAddsStartsOnEveryIdleAcquireWorker(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		acquirer := &holdingAcquirer{release: make(chan struct{})}
		scheduler := newTestScheduler(t, acquirer, withTestWorkers(4))
		defer scheduler.Shutdown(t.Context())
		defer close(acquirer.release)
		user := ids.NewUserId(ids.Real())

		synctest.Wait()
		for range 4 {
			if outcome, err := scheduler.Schedule(t.Context(), user, ids.NewTrackId()); err != nil || outcome != core.ScheduleAccepted {
				t.Fatalf("Schedule = %v, %v, want ScheduleAccepted", outcome, err)
			}
		}
		synctest.Wait()

		if got := acquirer.count(); got != 4 {
			t.Fatalf("%d of 4 adds started before the poll interval, want every idle acquire worker to take one", got)
		}
	})
}

func TestScheduler_ResumeRunsAJobThatWaitedWhilePaused(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		acquirer := &holdingAcquirer{release: make(chan struct{})}
		scheduler := newTestScheduler(t, acquirer)
		defer scheduler.Shutdown(t.Context())
		user := ids.NewUserId(ids.Real())
		running, waiting := ids.NewTrackId(), ids.NewTrackId()

		synctest.Wait()
		for _, track := range []ids.TrackId{running, waiting} {
			if outcome, err := scheduler.Schedule(t.Context(), user, track); err != nil || outcome != core.ScheduleAccepted {
				t.Fatalf("Schedule(%s) = %v, %v, want ScheduleAccepted", track, outcome, err)
			}
			synctest.Wait()
		}
		scheduler.Pause()
		close(acquirer.release)
		synctest.Wait()
		if acquirer.has(waiting) {
			t.Fatalf("the waiting add of %s ran while the scheduler was paused", waiting)
		}

		scheduler.Resume()
		synctest.Wait()

		if !acquirer.has(waiting) {
			t.Fatalf("the waiting add of %s did not run before the poll interval after Resume", waiting)
		}
	})
}

func TestScheduler_ResumeStartsTheWholeBacklogOnEveryIdleWorker(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		acquirer := &holdingAcquirer{release: make(chan struct{})}
		scheduler := newTestScheduler(t, acquirer, withTestWorkers(4))
		defer scheduler.Shutdown(t.Context())
		defer close(acquirer.release)
		user := ids.NewUserId(ids.Real())

		synctest.Wait()
		for range 8 {
			if outcome, err := scheduler.Schedule(t.Context(), user, ids.NewTrackId()); err != nil || outcome != core.ScheduleAccepted {
				t.Fatalf("Schedule = %v, %v, want ScheduleAccepted", outcome, err)
			}
			synctest.Wait()
		}
		scheduler.Pause()
		for range 4 {
			acquirer.release <- struct{}{}
		}
		synctest.Wait()
		if got := acquirer.count(); got != 4 {
			t.Fatalf("%d of 8 adds started before Resume, want the 4 that held the workers and none while paused", got)
		}

		scheduler.Resume()
		synctest.Wait()

		if got := acquirer.count(); got != 8 {
			t.Fatalf("%d of 8 adds started after Resume, want the 4 backlogged adds on the 4 idle workers before the poll interval", got)
		}
	})
}

func TestScheduler_AnUpgradeRunsAtOnceWhileAcquireWorkersAreIdle(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		upgrader := &recordingUpgrader{}
		scheduler := newTestScheduler(t, &recordingAcquirer{}, withTestWorkers(4),
			withTestUpgrades(upgrader, 1))

		defer scheduler.Shutdown(t.Context())
		user := ids.NewUserId(ids.Real())

		for round := range 3 {
			synctest.Wait()
			track := ids.NewTrackId()
			if outcome, err := scheduler.ScheduleUpgrade(t.Context(), user, track); err != nil || outcome != core.ScheduleAccepted {
				t.Fatalf("round %d: ScheduleUpgrade = %v, %v, want ScheduleAccepted", round, outcome, err)
			}
			synctest.Wait()
			if !upgrader.has(track) {
				t.Fatalf("round %d: the upgrade of %s did not run before the poll interval; an idle acquire worker took its wake-up", round, track)
			}
		}
	})
}

func TestScheduler_AnAddRunsAtOnceWhileUpgradeWorkersAreIdle(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		acquirer := &recordingAcquirer{}
		scheduler := newTestScheduler(t, acquirer,
			withTestUpgrades(&recordingUpgrader{}, 4))

		defer scheduler.Shutdown(t.Context())
		user := ids.NewUserId(ids.Real())

		for round := range 3 {
			synctest.Wait()
			track := ids.NewTrackId()
			if outcome, err := scheduler.Schedule(t.Context(), user, track); err != nil || outcome != core.ScheduleAccepted {
				t.Fatalf("round %d: Schedule = %v, %v, want ScheduleAccepted", round, outcome, err)
			}
			synctest.Wait()
			if !acquirer.has(track) {
				t.Fatalf("round %d: the add of %s did not run before the poll interval; an idle upgrade worker took its wake-up", round, track)
			}
		}
	})
}

func TestBackgroundScheduler_QueuedJobWaitsForAWorkerSlotAndRuns(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		acq := &startedAcquirer{started: make(chan struct{}), release: make(chan struct{})}
		scheduler := newTestScheduler(t, acq)
		defer scheduler.Shutdown(timingtest.CleanupContext(t))
		userId := ids.NewUserId(ids.Real())
		if outcome, err := scheduler.Schedule(t.Context(), userId, ids.NewTrackId()); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("first Schedule = %v, %v, want ScheduleAccepted", outcome, err)
		}
		<-acq.started
		queued := ids.NewTrackId()

		if outcome, err := scheduler.Schedule(t.Context(), userId, queued); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("second Schedule = %v, %v, want ScheduleAccepted (enqueued, waiting for a worker)", outcome, err)
		}

		if _, settled := settledJob(t, scheduler, queued.String()); settled {
			t.Fatal("queued job settled before the running job released its worker, want it still waiting")
		}

		close(acq.release)
		settled := awaitSettledJob(t, scheduler, queued.String())
		if settled.State != core.JobSucceeded {
			t.Errorf("queued job state = %q, want %q (it must run once a worker frees up)", settled.State, core.JobSucceeded)
		}
		if got := acq.calls.Load(); got != 2 {
			t.Errorf("acquirer executions = %d, want 2 (both jobs eventually run)", got)
		}
		awaitIdle(t, scheduler, time.Sleep)
	})
}

func TestBackgroundScheduler_ABurstQueuesButRunsNoMoreJobsThanWorkers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ledger := &burstLedger{started: make(chan struct{}), release: make(chan struct{})}
		svc := newTestAcquirer(ledger, pipeline.NewSourceRegistry(&downloadtest.FakeAudioSearcher{}))
		const workers = 1
		scheduler := newTestScheduler(t, svc, withTestWorkers(workers))
		defer scheduler.Shutdown(timingtest.CleanupContext(t))

		userId := ids.NewUserId(ids.Real())
		const burst = 60
		for i := 0; i < burst; i++ {
			if outcome, err := scheduler.Schedule(t.Context(), userId, ids.NewTrackId()); err != nil || outcome != core.ScheduleAccepted {
				t.Fatalf("schedule %d of %d = %v, %v, want ScheduleAccepted", i+1, burst, outcome, err)
			}
		}

		<-ledger.started

		if active := len(scheduler.Status(t.Context()).ActiveJobs); active != workers {
			t.Errorf("running jobs = %d under a burst of %d, want %d, one for each worker", active, burst, workers)
		}

		close(ledger.release)
		awaitIdle(t, scheduler, time.Sleep)
		if inFlight := scheduler.Status(t.Context()).InFlight; inFlight != 0 {
			t.Errorf("in flight = %d after every job completed, want 0", inFlight)
		}
	})
}

func TestBackgroundScheduler_ResumeClaimsWithoutWaitingAPollInterval(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		acq := &startedAcquirer{started: make(chan struct{}, 1), release: make(chan struct{})}
		scheduler := newTestScheduler(t, acq, withTestPollInterval(10*time.Second))
		defer scheduler.Shutdown(timingtest.CleanupContext(t))
		defer close(acq.release)

		scheduler.Pause()
		user := ids.NewUserId(ids.Real())
		if outcome, err := scheduler.Schedule(t.Context(), user, ids.NewTrackId()); err != nil || outcome != core.SchedulePaused {
			t.Fatalf("schedule while paused = %v, %v, want SchedulePaused", outcome, err)
		}
		time.Sleep(50 * time.Millisecond)
		select {
		case <-acq.started:
			t.Fatal("acquirer started while paused, want no execution")
		default:
		}

		scheduler.Resume()
		if outcome, err := scheduler.Schedule(t.Context(), user, ids.NewTrackId()); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("schedule after Resume = %v, %v, want ScheduleAccepted", outcome, err)
		}
		select {
		case <-acq.started:
		case <-timingtest.After(time.Second):
			t.Fatal("acquirer not started within 1s of Resume, want a wake well under the 10s poll interval")
		}
	})
}

func TestBackgroundScheduler_PauseLeavesInflightRunning(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tracks := memory.NewLedger()
		ledger := &burstLedger{tracks: tracks, started: make(chan struct{}), release: make(chan struct{})}
		svc := newTestAcquirer(ledger, pipeline.NewSourceRegistry(&downloadtest.FakeAudioSearcher{}), storingIn(storeHolding(t, keptRef)))
		scheduler := newTestScheduler(t, svc, withTestPollInterval(10*time.Millisecond))
		defer scheduler.Shutdown(timingtest.CleanupContext(t))

		user := ids.NewUserId(ids.Real())
		running := keptTrack(tracks, user)
		if outcome, err := scheduler.Schedule(t.Context(), user, running); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("schedule = %v, %v, want ScheduleAccepted", outcome, err)
		}
		<-ledger.started

		scheduler.Pause()
		queued := keptTrack(tracks, user)
		if outcome, err := scheduler.Schedule(t.Context(), user, queued); err != nil || outcome != core.SchedulePaused {
			t.Fatalf("schedule while paused = %v, %v, want SchedulePaused", outcome, err)
		}

		close(ledger.release)
		_ = awaitSettledJob(t, scheduler, running.String())
		synctest.Wait()
		if _, settled := settledJob(t, scheduler, queued.String()); settled {
			t.Fatal("job refused while paused settled, want it never admitted")
		}

		scheduler.Resume()
		if outcome, err := scheduler.Schedule(t.Context(), user, queued); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("schedule after Resume = %v, %v, want ScheduleAccepted", outcome, err)
		}
		settled := awaitSettledJob(t, scheduler, queued.String())
		if settled.State != core.JobSucceeded {
			t.Errorf("resumed job state = %q, want %q", settled.State, core.JobSucceeded)
		}
		awaitIdle(t, scheduler, time.Sleep)
	})
}

func TestBackgroundScheduler_Schedule_RunsTheJobWhenTheSchedulerClockIsAnHourAhead(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		acq := &startedAcquirer{started: make(chan struct{}), release: make(chan struct{})}
		close(acq.release)
		scheduler := newTestScheduler(t, acq, withTestNow(func() time.Time { return clock.Now().Add(time.Hour) }),
			withTestQueue(newMemJobQueue(make(chan struct{}, 1))),
			withTestPollInterval(time.Millisecond))

		defer scheduler.Shutdown(timingtest.CleanupContext(t))
		trackID := ids.NewTrackId()

		if outcome, err := scheduler.Schedule(t.Context(), ids.NewUserId(ids.Real()), trackID); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("Schedule = %v, %v, want ScheduleAccepted", outcome, err)
		}
		time.Sleep(time.Second)

		settled := awaitSettledJob(t, scheduler, trackID.String())
		if settled.State != core.JobSucceeded {
			t.Errorf("job state = %q, want %q (claimability follows the queue clock, not the scheduler's)", settled.State, core.JobSucceeded)
		}
	})
}

type claimSignalQueue struct {
	ports.DownloadQueue
	claims  atomic.Int64
	claimed chan struct{}
}

func (q *claimSignalQueue) Claim(ctx context.Context, lease time.Duration) (core.Job, error) {
	job, err := q.DownloadQueue.Claim(ctx, lease)
	if err == nil {
		q.claims.Add(1)
		close(q.claimed)
	}
	return job, err
}

func seededPendingQueue(t *testing.T) *claimSignalQueue {
	t.Helper()
	mem := newMemJobQueue(nil)
	trackID := ids.NewTrackId()
	mem.RememberUser(trackID, ids.NewUserId(ids.Real()))
	if err := mem.Enqueue(t.Context(), trackID, core.JobKindAcquire, 0); err != nil {
		t.Fatalf("seed pending job: %v", err)
	}
	return &claimSignalQueue{DownloadQueue: mem, claimed: make(chan struct{})}
}

type wakeProbe struct{ wake chan chan<- struct{} }

func newWakeProbe() *wakeProbe { return &wakeProbe{wake: make(chan chan<- struct{}, 1)} }

func (p *wakeProbe) Listen(ctx context.Context, wake chan<- struct{}) {
	p.wake <- wake
	<-ctx.Done()
}

func (p *wakeProbe) driveWorkerLoops(t *testing.T, loops int) {
	t.Helper()
	var wake chan<- struct{}
	select {
	case wake = <-p.wake:
	case <-timingtest.After(jobSettleTimeout):
		t.Fatal("the scheduler never handed its wake channel to the notifier")
	}
	for range loops + 3 {
		wake <- struct{}{}
	}
}

func TestBackgroundScheduler_StartedPausedNeverClaimsASeededJobUntilResume(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		queue := seededPendingQueue(t)
		probe := newWakeProbe()
		acq := &stubAcquirer{}
		scheduler := newTestScheduler(t, acq,
			withTestQueue(queue),
			withTestPollInterval(time.Hour),
			withTestNotifier(probe),
			withTestSchedulerPaused(true))
		t.Cleanup(func() { scheduler.Shutdown(timingtest.CleanupContext(t)) })

		if !scheduler.Status(t.Context()).Paused {
			t.Fatal("Status().Paused = false right after construction, want true")
		}
		probe.driveWorkerLoops(t, 3)
		if n := queue.claims.Load(); n != 0 {
			t.Fatalf("paused scheduler claimed %d job(s) before Resume, want 0", n)
		}

		scheduler.Resume()
		select {
		case <-queue.claimed:
		case <-timingtest.After(5 * time.Second):
			t.Fatal("seeded job was not claimed after Resume")
		}
	})
}

type orderedAcquirer struct {
	stubAcquirer
	releaseFirst chan struct{}
	firstStarted chan struct{}
	firstOnce    sync.Once
}

func (a *orderedAcquirer) Execute(context.Context, core.AcquisitionJob) error {
	a.firstOnce.Do(func() {
		close(a.firstStarted)
		<-a.releaseFirst
	})
	a.record("Execute")
	return nil
}

func (a *orderedAcquirer) ExecuteUpgrade(context.Context, core.AcquisitionJob) error {
	a.record("ExecuteUpgrade")
	return nil
}

func TestBackgroundScheduler_UpgradeJobsRunOnTheUpgradeLaneAfterEveryWaitingUserAdd(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		acq := &orderedAcquirer{releaseFirst: make(chan struct{}), firstStarted: make(chan struct{})}
		scheduler := newTestScheduler(t, acq,
			withTestPollInterval(5*time.Millisecond),
			withTestUpgrades(acq, 1))

		var releaseOnce sync.Once
		release := func() { releaseOnce.Do(func() { close(acq.releaseFirst) }) }
		t.Cleanup(func() {
			release()
			scheduler.Shutdown(timingtest.CleanupContext(t))
		})
		ctx := t.Context()
		user := ids.NewUserId(ids.Real())

		if outcome, err := scheduler.Schedule(ctx, user, ids.NewTrackId()); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("Schedule: %v, %v", outcome, err)
		}
		<-acq.firstStarted
		if outcome, err := scheduler.Schedule(ctx, user, ids.NewTrackId()); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("Schedule: %v, %v", outcome, err)
		}
		if outcome, err := scheduler.ScheduleUpgrade(ctx, user, ids.NewTrackId()); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("ScheduleUpgrade: %v, %v", outcome, err)
		}
		synctest.Wait()
		if ran := acq.entryPointsRun(); len(ran) != 0 {
			t.Fatalf("ran %v while the user's add was still waiting, want the upgrade held back", ran)
		}
		release()
		awaitUntil(t, time.Sleep, "both adds and the upgrade to run", func() bool { return len(acq.entryPointsRun()) == 3 })

		got := acq.entryPointsRun()
		want := []string{"Execute", "Execute", "ExecuteUpgrade"}
		if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
			t.Errorf("entry points run = %v, want %v: user adds first, the upgrade last", got, want)
		}
	})
}
