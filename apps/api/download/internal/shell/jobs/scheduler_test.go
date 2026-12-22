package jobs_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/adapters/sourcekey"
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/shell/jobs"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/errtest"
	"altune/api/shared/events"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"altune/api/shared/music"
	"altune/api/shared/random/randomtest"
	"altune/api/shared/timingtest"
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

const cookieJarPath = "/home/x/cookies.txt"

func TestBackgroundScheduler_FailedJob_KeepsTheCookiePathOutOfTheReasonAndTheLog(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		logs := logging.CaptureJSON(t, slog.LevelDebug)
		userId := ids.NewUserId(ids.Real())
		track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Song", Artist: "Artist", Album: "Album"})
		ledger := memory.NewLedger()
		ledger.Seed(track)
		leaking := &downloadtest.FakeAudioSearcher{SearchErr: errors.New("yt-dlp exited 1: --cookies " + cookieJarPath + ": permission denied")}
		svc := newTestAcquirer(ledger, pipeline.NewSourceRegistry(leaking))
		recorder := memory.NewOutcomeRepo(clock.Now)
		scheduler := newTestScheduler(t, svc, withTestOutcomes(recorder))
		defer scheduler.Shutdown(timingtest.CleanupContext(t))

		if outcome, err := scheduler.Schedule(t.Context(), userId, track.ID); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("schedule: %v, %v", outcome, err)
		}
		awaitIdle(t, scheduler, time.Sleep)

		recent := scheduler.Status(t.Context()).Recent
		if len(recent) != 1 || recent[0].State != core.JobFailed {
			t.Fatalf("recent jobs = %+v, want exactly one %s job", recent, core.JobFailed)
		}
		if strings.Contains(recent[0].Reason, cookieJarPath) {
			t.Errorf("job reason = %q, still names the cookie file %q", recent[0].Reason, cookieJarPath)
		}
		if recorded := assertExactlyOneOutcome(t, recorder.Calls()); recorded.Outcome != core.JobFailed || strings.Contains(recorded.Reason, cookieJarPath) {
			t.Errorf("recorded outcome = %q with reason %q, want %q without the cookie file", recorded.Outcome, recorded.Reason, core.JobFailed)
		}
		if strings.Contains(logs.String(), cookieJarPath) {
			t.Errorf("scheduler log names the cookie file %q:\n%s", cookieJarPath, logs.String())
		}
		if failed := scheduler.Status(t.Context()).Failed; failed != 1 {
			t.Errorf("failed count = %d, want 1 (redaction must not change failure counting)", failed)
		}
	})
}

type panicLedger struct{ emptyLedger }

func (r *panicLedger) enter() {
	panic("boom")
}

func (r *panicLedger) Get(ctx context.Context, id ids.TrackId, userId ids.UserId) (*core.TrackSnapshot, error) {
	r.enter()
	return r.emptyLedger.Get(ctx, id, userId)
}

func (r *panicLedger) Complete(ctx context.Context, claim core.TrackClaim, c core.Completion) error {
	r.enter()
	return r.emptyLedger.Complete(ctx, claim, c)
}

func (r *panicLedger) Fail(ctx context.Context, claim core.TrackClaim, reason string) error {
	r.enter()
	return r.emptyLedger.Fail(ctx, claim, reason)
}

func (r *panicLedger) RevertAt(ctx context.Context, track core.TrackSnapshot) error {
	r.enter()
	return r.emptyLedger.RevertAt(ctx, track)
}

type panickingAcquirer struct {
	runs    atomic.Int32
	refused atomic.Int32
}

func (a *panickingAcquirer) Execute(context.Context, core.AcquisitionJob) error {
	a.runs.Add(1)
	panic("boom")
}

func (a *panickingAcquirer) ExecuteReplace(ctx context.Context, job core.AcquisitionJob) error {
	return a.Execute(ctx, core.AcquisitionJob{UserID: job.UserID, TrackID: job.TrackID})
}

func (a *panickingAcquirer) RefuseQueued(context.Context, core.AcquisitionJob) error {
	a.refused.Add(1)
	return nil
}

type panickingUpgrader struct{}

func (panickingUpgrader) ExecuteUpgrade(context.Context, core.AcquisitionJob) error {
	panic("boom")
}

type panicsAfterClaim struct {
	jobRunner
	panickingUpgrader
}

func (panicsAfterClaim) Execute(context.Context, core.AcquisitionJob) error {
	panic("boom")
}

func (panicsAfterClaim) ExecuteReplace(context.Context, core.AcquisitionJob) error {
	panic("boom")
}

func panicOnClaim(t *testing.T, acq jobRunner, job core.Job) *scriptedClaimQueue {
	t.Helper()
	queue := newScriptedClaimQueue(job)
	scheduler := newTestScheduler(t, panicsAfterClaim{jobRunner: acq},
		withTestQueue(queue),
		withTestPollInterval(time.Millisecond),
		withTestUpgrades(panickingUpgrader{}, 1))

	t.Cleanup(func() { scheduler.Shutdown(timingtest.CleanupContext(t)) })
	queue.awaitLeaving(t)
	return queue
}

type settleKeepsPendingQueue struct{ *memJobQueue }

func (q settleKeepsPendingQueue) Settle(ctx context.Context, trackID ids.TrackId, claimNumber core.ClaimNumber) error {
	return errtest.Surface(q.Release(ctx, trackID, claimNumber, 0))
}

func TestBackgroundScheduler_Schedule_PanickingJobIsNotReclaimedWithinAPoll(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		acq := &panickingAcquirer{}
		wake := make(chan struct{}, 1)
		queue := settleKeepsPendingQueue{newMemJobQueue(wake)}
		scheduler := newTestScheduler(t, acq,
			withTestQueue(queue), withTestPollInterval(5*time.Millisecond))

		defer scheduler.Shutdown(timingtest.CleanupContext(t))

		if outcome, err := scheduler.Schedule(t.Context(), ids.NewUserId(ids.Real()), ids.NewTrackId()); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("schedule: %v, %v", outcome, err)
		}
		time.Sleep(300 * time.Millisecond)

		if got := acq.runs.Load(); got != 1 {
			t.Errorf("runs = %d, want 1 (a panicked job must back off, not be re-claimed on the next poll)", got)
		}
	})
}

func TestBackgroundScheduler_Schedule_PanickingJobWithOldClaimsButFreshRunIsRetried(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		acq := &panickingAcquirer{}
		job := core.Job{TrackID: ids.NewTrackId(), UserID: ids.NewUserId(ids.Real()), ClaimNumber: core.ClaimNumber(pipeline.MaxAcquisitionAttempts + 4), Run: 1}

		panicOnClaim(t, acq, job)

		if got := acq.refused.Load(); got != 0 {
			t.Errorf("track failed %d times, want 0 (first panic of a fresh run keeps its budget)", got)
		}
	})
}

func TestSchedulerJobReporter_AStageIsRecordedOnTheJobWhenNoEventIsPublished(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		userId := ids.NewUserId(ids.Real())
		ledger := memory.NewLedger()
		track := newPendingTrack(t, userId, ledger)
		svc := newTestAcquirer(ledger, pipeline.NewSourceRegistry(downloadtest.FreshAudioSource{}))
		s := newTestScheduler(t, svc, withTestSchedulerEvents(events.NoopPublisher()))
		defer s.Shutdown(timingtest.CleanupContext(t))
		if outcome, err := s.Schedule(t.Context(), userId, track.ID); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("schedule: %v, %v", outcome, err)
		}

		recent := awaitRecent(t, s)

		if recent[0].Stage == "" {
			t.Fatalf("stage not recorded on job record: %+v", recent[0])
		}
	})
}

func replaceThroughTheScheduler(t *testing.T, pub *downloadtest.RecordingPublisher) {
	synctest.Test(t, func(t *testing.T) {
		t.Helper()
		const originalRef = "u/original.mp3"
		track := readyBlindingLights(ids.NewUserId(ids.Real()), originalRef)
		ledger, store := memory.NewLedger(track), storeHolding(t, originalRef)
		svc := newTestAcquirer(ledger, pipeline.NewSourceRegistry(downloadtest.FreshAudioSource{}), storingIn(store), publishingTo(pub))
		scheduler := newTestScheduler(t, svc,
			withTestPollInterval(5*time.Millisecond), withTestSchedulerEvents(pub))

		defer scheduler.Shutdown(timingtest.CleanupContext(t))

		if outcome, err := scheduler.ScheduleReplace(t.Context(), track.UserId, track.ID); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("ScheduleReplace: %v, %v", outcome, err)
		}

		awaitRecent(t, scheduler)
	})
}

func TestBackgroundScheduler_AUserReplaceStartsWithTheTrackTitle(t *testing.T) {
	pub := downloadtest.NewRecordingPublisher()

	replaceThroughTheScheduler(t, pub)

	started := pub.Last[events.TypeTrackAcquisitionStarted]
	if started["title"] != "Blinding Lights" || started["artist"] != "The Weeknd" {
		t.Errorf("started payload = %v, want the track's title and artist", started)
	}
	progress := pub.Last[events.TypeTrackAcquisitionProgress]
	if progress["title"] != "Blinding Lights" {
		t.Errorf("progress payload = %v, want the track's title", progress)
	}
}

func TestAcquisitionStatus_KeepsOnlyTheNewestJobsUpToTheCap(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newOutcomeScheduler(t, errors.New("boom"))
		for range jobs.RecentJobCap + 10 {
			finishOneJob(t, s, time.Sleep)
		}

		if got := len(s.Status(t.Context()).Recent); got != jobs.RecentJobCap {
			t.Errorf("recent = %d, want capped at %d", got, jobs.RecentJobCap)
		}
	})
}

func TestAcquisitionStatus_SnapshotIsACopy(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newOutcomeScheduler(t, errors.New("boom"))
		finishOneJob(t, s, time.Sleep)
		snap := s.Status(t.Context())
		reason := snap.Recent[0].Reason
		snap.Recent[0].Reason = "mutated"
		if s.Status(t.Context()).Recent[0].Reason != reason {
			t.Error("Status() returned a shared slice; callers can corrupt internal state")
		}
	})
}

func TestBackgroundScheduler_RecordsOutcome_OnJobCompletion(t *testing.T) {
	t.Run("succeeded", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) { recordsTheSucceededOutcome(t, time.Sleep) })
	})
	t.Run("failed", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) { recordsTheFailedOutcome(t, time.Sleep) })
	})
	t.Run("panicked", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) { recordsThePanickedOutcome(t, time.Sleep) })
	})
	t.Run("queued job runs and records its own outcome once a worker frees up", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) { recordsTheQueuedJobsOwnOutcome(t, time.Sleep) })
	})
}

func recordsTheSucceededOutcome(t *testing.T, sleep func(time.Duration)) {
	recorder := memory.NewOutcomeRepo(clock.Now)
	ledger, userId := memory.NewLedger(), ids.NewUserId(ids.Real())
	svc := newTestAcquirer(ledger, pipeline.NewSourceRegistry(&downloadtest.FakeAudioSearcher{}), storingIn(storeHolding(t, keptRef)))
	scheduler := newTestScheduler(t, svc, withTestOutcomes(recorder))
	defer scheduler.Shutdown(timingtest.CleanupContext(t))
	trackId := keptTrack(ledger, userId)

	if outcome, err := scheduler.Schedule(t.Context(), userId, trackId); err != nil || outcome != core.ScheduleAccepted {
		t.Fatalf("schedule: %v, %v", outcome, err)
	}

	outcome := assertExactlyOneOutcome(t, recorder.Calls())
	awaitIdle(t, scheduler, sleep)
	if outcome.TrackID != trackId {
		t.Errorf("track id = %q, want %q", outcome.TrackID, trackId.String())
	}
	if outcome.Outcome != core.JobSucceeded {
		t.Errorf("outcome = %q, want %q", outcome.Outcome, core.JobSucceeded)
	}
	if outcome.ElapsedMs < 0 {
		t.Errorf("elapsed ms = %d, want >= 0", outcome.ElapsedMs)
	}
}

func recordsTheFailedOutcome(t *testing.T, sleep func(time.Duration)) {
	recorder := memory.NewOutcomeRepo(clock.Now)
	userId := ids.NewUserId(ids.Real())
	track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Song", Artist: "Artist", Album: "Album"})
	ledger := memory.NewLedger()
	ledger.Seed(track)
	leaking := &downloadtest.FakeAudioSearcher{SearchErr: errors.New("boom")}
	svc := newTestAcquirer(ledger, pipeline.NewSourceRegistry(leaking))
	scheduler := newTestScheduler(t, svc, withTestOutcomes(recorder))
	defer scheduler.Shutdown(timingtest.CleanupContext(t))

	if outcome, err := scheduler.Schedule(t.Context(), userId, track.ID); err != nil || outcome != core.ScheduleAccepted {
		t.Fatalf("schedule: %v, %v", outcome, err)
	}

	outcome := assertExactlyOneOutcome(t, recorder.Calls())
	awaitIdle(t, scheduler, sleep)
	if outcome.TrackID != track.ID {
		t.Errorf("track id = %q, want %q", outcome.TrackID, track.ID.String())
	}
	if outcome.Outcome != core.JobFailed {
		t.Errorf("outcome = %q, want %q", outcome.Outcome, core.JobFailed)
	}
	if outcome.Reason == "" {
		t.Error("reason is empty, want the acquisition failure reason")
	}
	if outcome.ElapsedMs < 0 {
		t.Errorf("elapsed ms = %d, want >= 0", outcome.ElapsedMs)
	}
}

func recordsThePanickedOutcome(t *testing.T, sleep func(time.Duration)) {
	recorder := memory.NewOutcomeRepo(clock.Now)
	svc := newTestAcquirer(&panicLedger{}, pipeline.NewSourceRegistry(&downloadtest.FakeAudioSearcher{}))
	scheduler := newTestScheduler(t, svc, withTestOutcomes(recorder))
	defer scheduler.Shutdown(timingtest.CleanupContext(t))
	trackId := ids.NewTrackId()

	if outcome, err := scheduler.Schedule(t.Context(), ids.NewUserId(ids.Real()), trackId); err != nil || outcome != core.ScheduleAccepted {
		t.Fatalf("schedule: %v, %v", outcome, err)
	}

	outcome := assertExactlyOneOutcome(t, recorder.Calls())
	awaitNothingInFlight(t, scheduler, sleep)
	if outcome.Outcome != core.JobFailed {
		t.Errorf("outcome = %q, want %q", outcome.Outcome, core.JobFailed)
	}
	if outcome.Reason != "panic" {
		t.Errorf("reason = %q, want %q", outcome.Reason, "panic")
	}
	if outcome.ElapsedMs < 0 {
		t.Errorf("elapsed ms = %d, want >= 0", outcome.ElapsedMs)
	}
}

func recordsTheQueuedJobsOwnOutcome(t *testing.T, sleep func(time.Duration)) {
	recorder := memory.NewOutcomeRepo(clock.Now)
	acq := &startedAcquirer{started: make(chan struct{}), release: make(chan struct{})}
	scheduler := newTestScheduler(t, acq, withTestOutcomes(recorder))
	defer scheduler.Shutdown(timingtest.CleanupContext(t))
	userId := ids.NewUserId(ids.Real())
	running := ids.NewTrackId()
	if outcome, err := scheduler.Schedule(t.Context(), userId, running); err != nil || outcome != core.ScheduleAccepted {
		t.Fatalf("first schedule: %v, %v", outcome, err)
	}
	<-acq.started
	queued := ids.NewTrackId()

	if outcome, err := scheduler.Schedule(t.Context(), userId, queued); err != nil || outcome != core.ScheduleAccepted {
		t.Fatalf("second schedule: %v, %v", outcome, err)
	}

	if got := len(recorder.Calls()); got != 0 {
		t.Fatalf("recorded outcomes while the queued job still waits for a slot = %d, want 0", got)
	}
	close(acq.release)

	byTrackID := make(map[string]core.AcquisitionOutcome, 2)
	for i := 0; i < 2; i++ {
		o := awaitOutcome(t, recorder.Calls())
		byTrackID[o.TrackID.String()] = o
	}
	awaitIdle(t, scheduler, sleep)

	runningOutcome, ok := byTrackID[running.String()]
	if !ok {
		t.Fatalf("no outcome recorded for the running track %q, got %v", running.String(), byTrackID)
	}
	if runningOutcome.Outcome != core.JobSucceeded {
		t.Errorf("running track outcome = %q, want %q", runningOutcome.Outcome, core.JobSucceeded)
	}

	outcome, ok := byTrackID[queued.String()]
	if !ok {
		t.Fatalf("no outcome recorded for the queued track %q, got %v", queued.String(), byTrackID)
	}
	if outcome.Outcome != core.JobSucceeded {
		t.Errorf("outcome = %q, want %q", outcome.Outcome, core.JobSucceeded)
	}
	if outcome.ElapsedMs < 0 {
		t.Errorf("elapsed ms = %d, want >= 0", outcome.ElapsedMs)
	}
}

func TestBackgroundScheduler_OutcomeRecorderFailure_DoesNotAffectTheJob(t *testing.T) {
	t.Run("erroring recorder leaves the job succeeded", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) { anErroringRecorderLeavesTheJobSucceeded(t, time.Sleep) })
	})
	t.Run("hanging recorder does not delay the next job", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) { aHangingRecorderDoesNotDelayTheNextJob(t, time.Sleep) })
	})
}

func anErroringRecorderLeavesTheJobSucceeded(t *testing.T, sleep func(time.Duration)) {
	recorder := memory.NewOutcomeRepo(clock.Now)
	recorder.FailWith(errors.New("outcome store unavailable"))
	ledger, userId := memory.NewLedger(), ids.NewUserId(ids.Real())
	svc := newTestAcquirer(ledger, pipeline.NewSourceRegistry(&downloadtest.FakeAudioSearcher{}), storingIn(storeHolding(t, keptRef)))
	scheduler := newTestScheduler(t, svc, withTestOutcomes(recorder))
	defer scheduler.Shutdown(timingtest.CleanupContext(t))
	trackId := keptTrack(ledger, userId)

	if outcome, err := scheduler.Schedule(t.Context(), userId, trackId); err != nil || outcome != core.ScheduleAccepted {
		t.Fatalf("schedule: %v, %v", outcome, err)
	}
	awaitOutcome(t, recorder.Calls())
	awaitIdle(t, scheduler, sleep)

	recent := scheduler.Status(t.Context()).Recent
	if len(recent) != 1 || recent[0].State != core.JobSucceeded {
		t.Fatalf("recent jobs = %+v, want exactly one %s job (a Record error must not change the job's result)", recent, core.JobSucceeded)
	}
}

func aHangingRecorderDoesNotDelayTheNextJob(t *testing.T, sleep func(time.Duration)) {
	recorder := memory.NewOutcomeRepo(clock.Now)
	hang := jobs.OutcomeRecordTimeout * 3
	recorder.HangFor(hang, timingtest.After)
	acq := &startedAcquirer{started: make(chan struct{}), release: make(chan struct{})}
	scheduler := newTestScheduler(t, acq, withTestOutcomes(recorder))
	defer scheduler.Shutdown(timingtest.CleanupContext(t))
	userId := ids.NewUserId(ids.Real())

	if outcome, err := scheduler.Schedule(t.Context(), userId, ids.NewTrackId()); err != nil || outcome != core.ScheduleAccepted {
		t.Fatalf("first schedule: %v, %v", outcome, err)
	}
	<-acq.started
	close(acq.release)
	awaitIdle(t, scheduler, sleep)

	start := clock.Now()
	if outcome, err := scheduler.Schedule(t.Context(), userId, ids.NewTrackId()); err != nil || outcome != core.ScheduleAccepted {
		t.Fatalf("second schedule: %v, %v", outcome, err)
	}
	awaitIdle(t, scheduler, sleep)
	if elapsed := clock.Now().Sub(start); elapsed > 500*time.Millisecond {
		t.Errorf("second job took %s to run, want well under the recorder's %s hang (outcome recording must not block the next job)", elapsed, hang)
	}
	if got := acq.calls.Load(); got != 2 {
		t.Errorf("acquirer executions = %d, want 2", got)
	}
	requireTwoOutcomeCallsSettle(t, recorder, hang)
}

func requireTwoOutcomeCallsSettle(t *testing.T, recorder *memory.OutcomeRepo, hang time.Duration) {
	t.Helper()
	for i := 0; i < 2; i++ {
		select {
		case <-recorder.Calls():
		case <-timingtest.After(hang + jobSettleTimeout):
			t.Fatalf("outcome recorder call %d never settled", i+1)
		}
	}
}

func TestBackgroundScheduler_RecordOutcome_GivesTheRecorderAWorkingMargin(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		recorder := memory.NewOutcomeRepo(clock.Now)
		svc := newTestAcquirer(memory.NewLedger(), pipeline.NewSourceRegistry(&downloadtest.FakeAudioSearcher{}))
		scheduler := newTestScheduler(t, svc, withTestOutcomes(recorder))
		defer scheduler.Shutdown(timingtest.CleanupContext(t))

		if outcome, err := scheduler.Schedule(t.Context(), ids.NewUserId(ids.Real()), ids.NewTrackId()); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("schedule: %v, %v", outcome, err)
		}
		assertExactlyOneOutcome(t, recorder.Calls())
		awaitIdle(t, scheduler, time.Sleep)

		select {
		case margin := <-recorder.Deadlines():
			if margin < time.Second {
				t.Errorf("recorder's context deadline was %s away, want at least 1s of working margin", margin)
			}
		case <-timingtest.After(jobSettleTimeout):
			t.Fatal("recorder never observed a context deadline")
		}
	})
}

func TestBackgroundScheduler_RecordOutcome_LogsWarnOnlyWhenRecordFails(t *testing.T) {
	t.Run("failure logs the warning", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			logs := logging.CaptureJSON(t, slog.LevelDebug)
			recorder := memory.NewOutcomeRepo(clock.Now)
			recorder.FailWith(errors.New("outcome store unavailable"))
			svc := newTestAcquirer(memory.NewLedger(), pipeline.NewSourceRegistry(&downloadtest.FakeAudioSearcher{}))
			scheduler := newTestScheduler(t, svc, withTestOutcomes(recorder))
			defer scheduler.Shutdown(timingtest.CleanupContext(t))

			if outcome, err := scheduler.Schedule(t.Context(), ids.NewUserId(ids.Real()), ids.NewTrackId()); err != nil || outcome != core.ScheduleAccepted {
				t.Fatalf("schedule: %v, %v", outcome, err)
			}
			assertExactlyOneOutcome(t, recorder.Calls())
			awaitIdle(t, scheduler, time.Sleep)
			synctest.Wait()

			if !strings.Contains(logs.String(), "acquisition.outcome_record_failed") {
				t.Fatalf("scheduler log missing acquisition.outcome_record_failed after a Record error:\n%s", logs.String())
			}
		})
	})

	t.Run("success logs no warning", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			logs := logging.CaptureJSON(t, slog.LevelDebug)
			recorder := memory.NewOutcomeRepo(clock.Now)
			svc := newTestAcquirer(memory.NewLedger(), pipeline.NewSourceRegistry(&downloadtest.FakeAudioSearcher{}))
			scheduler := newTestScheduler(t, svc, withTestOutcomes(recorder))
			defer scheduler.Shutdown(timingtest.CleanupContext(t))

			if outcome, err := scheduler.Schedule(t.Context(), ids.NewUserId(ids.Real()), ids.NewTrackId()); err != nil || outcome != core.ScheduleAccepted {
				t.Fatalf("schedule: %v, %v", outcome, err)
			}
			assertExactlyOneOutcome(t, recorder.Calls())
			awaitIdle(t, scheduler, time.Sleep)
			synctest.Wait()

			if strings.Contains(logs.String(), "acquisition.outcome_record_failed") {
				t.Errorf("scheduler logged acquisition.outcome_record_failed after a successful Record:\n%s", logs.String())
			}
		})
	})
}

func TestBackgroundScheduler_RecordedOutcome_MatchesWhatTheJobLogShows(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		recorder := memory.NewOutcomeRepo(clock.Now)
		acq := &startedAcquirer{started: make(chan struct{}), release: make(chan struct{})}
		scheduler := newTestScheduler(t, acq, withTestOutcomes(recorder))
		defer scheduler.Shutdown(timingtest.CleanupContext(t))
		trackId := ids.NewTrackId()
		if outcome, err := scheduler.Schedule(t.Context(), ids.NewUserId(ids.Real()), trackId); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("schedule: %v, %v", outcome, err)
		}
		<-acq.started
		time.Sleep(30 * time.Millisecond)
		close(acq.release)

		outcome := assertExactlyOneOutcome(t, recorder.Calls())
		awaitIdle(t, scheduler, time.Sleep)
		recent := scheduler.Status(t.Context()).Recent
		if len(recent) != 1 {
			t.Fatalf("Status().Recent = %+v, want exactly one job", recent)
		}
		shown := recent[0]
		if outcome.ElapsedMs != shown.ElapsedMs {
			t.Errorf("recorded elapsed ms = %d, job log shows %d, want the same value", outcome.ElapsedMs, shown.ElapsedMs)
		}
		if outcome.ElapsedMs < 30 {
			t.Errorf("recorded elapsed ms = %d, want >= 30 (the job ran at least 30ms)", outcome.ElapsedMs)
		}
		if outcome.Outcome != shown.State || outcome.Reason != shown.Reason {
			t.Errorf("recorded (%q, %q), job log shows (%q, %q), want the same", outcome.Outcome, outcome.Reason, shown.State, shown.Reason)
		}
	})
}

func TestBackgroundScheduler_FailedOutcomeWrite_LogsOneWarnWithoutTheCookiePath(t *testing.T) {
	synctest.Test(t, func(t *testing.T) { logsOneWarnWithoutTheCookiePath(t, time.Sleep) })
}

func logsOneWarnWithoutTheCookiePath(t *testing.T, sleep func(time.Duration)) {
	logs := logging.CaptureJSON(t, slog.LevelDebug)
	recorder := memory.NewOutcomeRepo(clock.Now)
	recorder.FailWith(errors.New("pg write: --cookies " + cookieJarPath + ": permission denied"))
	scheduler := newTestScheduler(t, &stubAcquirer{}, withTestOutcomes(recorder))
	defer scheduler.Shutdown(timingtest.CleanupContext(t))

	if outcome, err := scheduler.Schedule(t.Context(), ids.NewUserId(ids.Real()), ids.NewTrackId()); err != nil || outcome != core.ScheduleAccepted {
		t.Fatalf("schedule: %v, %v", outcome, err)
	}
	assertExactlyOneOutcome(t, recorder.Calls())
	awaitIdle(t, scheduler, sleep)

	var warnLines []string
	deadline := clock.Now().Add(jobSettleTimeout)
	for {
		warnLines = warnLines[:0]
		for _, line := range strings.Split(logs.String(), "\n") {
			if strings.Contains(line, "acquisition.outcome_record_failed") {
				warnLines = append(warnLines, line)
			}
		}
		if len(warnLines) > 0 || clock.Now().After(deadline) {
			break
		}
		sleep(time.Millisecond)
	}
	if len(warnLines) != 1 {
		t.Fatalf("acquisition.outcome_record_failed lines = %d, want exactly 1:\n%s", len(warnLines), logs.String())
	}
	if !strings.Contains(warnLines[0], `"level":"WARN"`) {
		t.Errorf("outcome write error logged as %s, want level WARN", warnLines[0])
	}
	if strings.Contains(logs.String(), cookieJarPath) {
		t.Errorf("log names the cookie file %q from the Record error:\n%s", cookieJarPath, logs.String())
	}
}

func TestBackgroundScheduler_RecordOutcome_BoundsTheWriteToTwoSeconds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		recorder := memory.NewOutcomeRepo(clock.Now)
		scheduler := newTestScheduler(t, &stubAcquirer{}, withTestOutcomes(recorder))
		defer scheduler.Shutdown(timingtest.CleanupContext(t))

		if outcome, err := scheduler.Schedule(t.Context(), ids.NewUserId(ids.Real()), ids.NewTrackId()); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("schedule: %v, %v", outcome, err)
		}
		assertExactlyOneOutcome(t, recorder.Calls())
		awaitIdle(t, scheduler, time.Sleep)

		select {
		case margin := <-recorder.Deadlines():
			if margin > 2*time.Second {
				t.Errorf("recorder's context deadline was %s away, want at most 2s", margin)
			}
		case <-timingtest.After(jobSettleTimeout):
			t.Fatal("recorder never observed a context deadline, want the write bounded at 2s")
		}
	})
}

func TestBackgroundScheduler_ReplaceJob_RecordsItsOutcome(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		recorder := memory.NewOutcomeRepo(clock.Now)
		scheduler := newTestScheduler(t, &stubAcquirer{}, withTestOutcomes(recorder))
		defer scheduler.Shutdown(timingtest.CleanupContext(t))
		trackId := ids.NewTrackId()

		if outcome, err := scheduler.ScheduleReplace(t.Context(), ids.NewUserId(ids.Real()), trackId); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("schedule replace: %v, %v", outcome, err)
		}
		outcome := assertExactlyOneOutcome(t, recorder.Calls())
		awaitIdle(t, scheduler, time.Sleep)
		if outcome.TrackID != trackId || outcome.Outcome != core.JobSucceeded {
			t.Errorf("recorded (%q, %q), want (%q, %q)", outcome.TrackID, outcome.Outcome, trackId.String(), core.JobSucceeded)
		}
	})
}

func TestBackgroundScheduler_DedupedSchedule_ReplaysAndRecordsBothOutcomes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		recorder := memory.NewOutcomeRepo(clock.Now)
		acq := &startedAcquirer{started: make(chan struct{}), release: make(chan struct{})}
		scheduler := newTestScheduler(t, acq, withTestWorkers(2), withTestOutcomes(recorder))
		defer scheduler.Shutdown(timingtest.CleanupContext(t))
		userId := ids.NewUserId(ids.Real())
		trackId := ids.NewTrackId()
		if outcome, err := scheduler.Schedule(t.Context(), userId, trackId); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("first schedule: %v, %v", outcome, err)
		}
		<-acq.started

		if outcome, err := scheduler.Schedule(t.Context(), userId, trackId); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("duplicate schedule = %v, %v, want ScheduleAccepted (already in flight)", outcome, err)
		}
		if got := acq.calls.Load(); got != 1 {
			t.Errorf("acquirer calls while the first run is in flight = %d, want 1", got)
		}
		close(acq.release)

		first := awaitOutcome(t, recorder.Calls())
		second := awaitOutcome(t, recorder.Calls())
		awaitIdle(t, scheduler, time.Sleep)
		if first.TrackID != trackId || second.TrackID != trackId {
			t.Errorf("track ids = %q, %q, want both %q", first.TrackID, second.TrackID, trackId.String())
		}
		if got := acq.calls.Load(); got != 2 {
			t.Errorf("acquirer calls = %d, want 2 (the deduped request replays once the first run settles)", got)
		}
	})
}

func TestBackgroundScheduler_WithoutAnOutcomeRecorder_LeavesTheJobUntouched(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		scheduler := newTestScheduler(t, &stubAcquirer{})
		defer scheduler.Shutdown(timingtest.CleanupContext(t))

		if outcome, err := scheduler.Schedule(t.Context(), ids.NewUserId(ids.Real()), ids.NewTrackId()); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("schedule: %v, %v", outcome, err)
		}
		awaitIdle(t, scheduler, time.Sleep)

		status := scheduler.Status(t.Context())
		if status.Succeeded != 1 || len(status.Recent) != 1 || status.Recent[0].State != core.JobSucceeded {
			t.Errorf("status = succeeded %d, recent %+v, want one %s job", status.Succeeded, status.Recent, core.JobSucceeded)
		}
	})
}

type releaseRecord struct {
	claimNumber core.ClaimNumber
	delay       time.Duration
}

type releaseRecordingQueue struct {
	*memJobQueue
	releases chan releaseRecord
}

func (q *releaseRecordingQueue) Release(ctx context.Context, trackID ids.TrackId, claimNumber core.ClaimNumber, delay time.Duration) error {
	q.releases <- releaseRecord{claimNumber: claimNumber, delay: delay}
	return errtest.Surface(q.memJobQueue.Release(ctx, trackID, claimNumber, delay))
}

func TestBackgroundScheduler_TransientFailure_ReleasesTheJobWithBackoffAndKeepsTheTrackPending(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		userId := ids.NewUserId(ids.Real())
		ledger := memory.NewLedger()
		track := newPendingTrack(t, userId, ledger)
		searcher := &downloadtest.FakeAudioSearcher{SearchErr: &core.SourceUnavailableError{Source: "fake", Err: errors.New("http error 503")}}
		pub := downloadtest.NewRecordingPublisher()
		svc := newTestAcquirer(ledger, pipeline.NewSourceRegistry(searcher), publishingTo(pub))
		wake := make(chan struct{}, 1)
		queue := &releaseRecordingQueue{memJobQueue: newMemJobQueue(wake), releases: make(chan releaseRecord, 1)}
		queue.RememberUser(track.ID, userId)
		scheduler := newTestScheduler(t, svc,
			withTestQueue(queue), withTestPollInterval(5*time.Millisecond))

		t.Cleanup(func() { scheduler.Shutdown(timingtest.CleanupContext(t)) })

		if outcome, err := scheduler.Schedule(t.Context(), userId, track.ID); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("schedule: %v, %v", outcome, err)
		}

		var released releaseRecord
		select {
		case released = <-queue.releases:
		case <-timingtest.After(5 * time.Second):
			t.Fatal("job was never released for retry")
		}
		if released.claimNumber != 1 {
			t.Errorf("released claim number = %d, want 1", released.claimNumber)
		}
		if released.delay != 30*time.Second {
			t.Errorf("released delay = %v, want %v", released.delay, 30*time.Second)
		}
		stored := downloadtest.CommittedTrack(t, ledger, track.ID)
		if stored.Status != core.TrackPending {
			t.Errorf("status = %v, want %v", stored.Status, core.TrackPending)
		}
		if got := pub.Count(events.TypeTrackAcquisitionFailed); got != 0 {
			t.Errorf("track_acquisition_failed publishes = %d, want 0", got)
		}
	})
}

func scheduledOutcome(t *testing.T, source ports.AudioSource) core.AcquisitionOutcome {
	t.Helper()
	recorder := memory.NewOutcomeRepo(clock.Now)
	track := pendingBlindingLightsOfKnownLength()
	ledger := memory.NewLedger(track)
	svc := newTestAcquirer(ledger, pipeline.NewSourceRegistry(source))
	scheduler := newTestScheduler(t, svc, withTestOutcomes(recorder))
	t.Cleanup(func() { scheduler.Shutdown(timingtest.CleanupContext(t)) })
	if outcome, err := scheduler.Schedule(t.Context(), track.UserId, track.ID); err != nil || outcome != core.ScheduleAccepted {
		t.Fatalf("schedule: %v, %v", outcome, err)
	}
	return assertExactlyOneOutcome(t, recorder.Calls())
}

func TestBackgroundScheduler_OutcomeCarriesStageTimesSourceHostAndFileFacts(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		got := scheduledOutcome(t, downloadtest.FreshAudioSource{})

		if got.Outcome != core.JobSucceeded || got.SourceHost != "www.youtube.com" {
			t.Errorf("outcome = %q from host %q, want succeeded from www.youtube.com", got.Outcome, got.SourceHost)
		}
		if _, timed := got.StageMs["search"]; !timed || got.Stored.Codec != "mp3" || got.Stored.Bytes == 0 {
			t.Errorf("outcome = %+v, want the job's stage times and stored file facts", got)
		}
		if got.Provenance == "" {
			t.Error("outcome provenance is empty, want the acquisition's provenance")
		}
	})
}

func TestBackgroundScheduler_AFailedOutcomeNamesNoSourceHost(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		source := downloadtest.PerURLSource{Found: downloadtest.BlindingLightsAt(failingRank1URL), Broken: map[string]bool{failingRank1URL: true}}

		got := scheduledOutcome(t, source)

		if got.Outcome != core.JobFailed {
			t.Fatalf("outcome = %q, want failed", got.Outcome)
		}
		if got.SourceHost != "" {
			t.Errorf("source host = %q, want empty: a failed job stored nothing", got.SourceHost)
		}
	})
}

type keptUpgrader struct{ stubAcquirer }

func (*keptUpgrader) ExecuteUpgrade(context.Context, core.AcquisitionJob) error {
	return pipeline.ErrKept
}

func TestBackgroundScheduler_AKeptUpgradeIsRecordedAsKeptNotAsSuccessOrFailure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		recorder := memory.NewOutcomeRepo(clock.Now)
		acq := &keptUpgrader{}
		scheduler := newTestScheduler(t, acq,
			withTestPollInterval(5*time.Millisecond),
			withTestOutcomes(recorder),
			withTestUpgrades(acq, 1))

		defer scheduler.Shutdown(timingtest.CleanupContext(t))

		if outcome, err := scheduler.ScheduleUpgrade(t.Context(), ids.NewUserId(ids.Real()), ids.NewTrackId()); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("ScheduleUpgrade: %v, %v", outcome, err)
		}
		awaitIdle(t, scheduler, time.Sleep)

		got := assertExactlyOneOutcome(t, recorder.Calls())
		if got.Outcome != core.JobKept {
			t.Errorf("outcome = %q, want %q", got.Outcome, core.JobKept)
		}
		if status := scheduler.Status(t.Context()); status.Succeeded != 0 || status.Failed != 0 {
			t.Errorf("succeeded = %d, failed = %d, want a kept file to move neither", status.Succeeded, status.Failed)
		}
	})
}

func panickedJobOutcome(t *testing.T, job core.Job) (*panickingAcquirer, *scriptedClaimQueue) {
	t.Helper()
	acq := &panickingAcquirer{}
	job.TrackID = ids.NewTrackId()
	job.UserID = ids.NewUserId(ids.Real())
	return acq, panicOnClaim(t, acq, job)
}

func TestBackgroundScheduler_APanickedJobAtOrPastTheRunCapLeavesTheQueueWhateverItsKind(t *testing.T) {
	kinds := []core.JobKind{core.JobKindAcquire, core.JobKindReplace, core.JobKindUpgrade}
	runs := []struct {
		name string
		run  int
	}{{"at the cap", 3}, {"one past the cap", 4}, {"past the shift overflow", 17}, {"far past the cap", 1000}}
	for _, kind := range kinds {
		for _, r := range runs {
			run := r.run
			t.Run(string(kind)+"/"+r.name, func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) { wantPanickedJobSettledAndRefused(t, core.Job{Kind: kind, Run: run}) })
			})
		}
	}
}

func wantPanickedJobSettledAndRefused(t *testing.T, job core.Job) {
	t.Helper()
	acq, queue := panickedJobOutcome(t, job)

	if got := queue.releaseDelays(); len(got) != 0 {
		t.Errorf("released with %v, want no Release: a released job at the cap stays claimable", got)
	}
	if got := queue.settled.Load(); got != 1 {
		t.Errorf("settled %d times, want 1", got)
	}
	if got := acq.refused.Load(); got != 1 {
		t.Errorf("refused %d times, want 1", got)
	}
}

func TestBackgroundScheduler_APanickedJobBelowTheRunCapIsRetriedAfterItsBackoff(t *testing.T) {
	cases := []struct {
		name string
		kind core.JobKind
		run  int
		want time.Duration
	}{
		{"acquire/first run", core.JobKindAcquire, 1, 30 * time.Second},
		{"acquire/second run", core.JobKindAcquire, 2, 2 * time.Minute},
		{"replace/first run", core.JobKindReplace, 1, 30 * time.Second},
		{"replace/second run", core.JobKindReplace, 2, 2 * time.Minute},
		{"upgrade/first run", core.JobKindUpgrade, 1, 30 * time.Second},
		{"upgrade/second run", core.JobKindUpgrade, 2, 2 * time.Minute},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				acq, queue := panickedJobOutcome(t, core.Job{Kind: tc.kind, Run: tc.run})

				if got := queue.releaseDelays(); len(got) != 1 || got[0] != tc.want {
					t.Errorf("release delays = %v, want exactly [%v]", got, tc.want)
				}
				if got := queue.settled.Load(); got != 0 {
					t.Errorf("settled %d times, want 0: below the cap the job keeps its retry", got)
				}
				if got := acq.refused.Load(); got != 0 {
					t.Errorf("refused %d times, want 0", got)
				}
			})
		})
	}
}

func TestBackgroundScheduler_APanickedJobsRetryDelayIsSpreadByTheInjectedUnit(t *testing.T) {
	cases := []struct {
		name string
		unit float64
		want time.Duration
	}{
		{"unit at the low end", 0, 24 * time.Second},
		{"unit in the middle", 0.5, 30 * time.Second},
		{"unit above the middle", 0.75, 33 * time.Second},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				job := core.Job{Kind: core.JobKindAcquire, Run: 1, TrackID: ids.NewTrackId(), UserID: ids.NewUserId(ids.Real())}
				queue := newScriptedClaimQueue(job)
				scheduler := newTestScheduler(t, panicsAfterClaim{jobRunner: &panickingAcquirer{}},
					withTestQueue(queue),
					withTestPollInterval(time.Millisecond),
					withTestUpgrades(panickingUpgrader{}, 1),
					withTestUnit(randomtest.Fixed(tc.unit)))
				t.Cleanup(func() { scheduler.Shutdown(timingtest.CleanupContext(t)) })
				queue.awaitLeaving(t)

				if got := queue.releaseDelays(); len(got) != 1 || got[0] != tc.want {
					t.Errorf("release delays = %v, want exactly [%v]", got, tc.want)
				}
			})
		})
	}
}

func TestBackgroundScheduler_ARetryableJobIsRetryingNotFailed(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		recorder := memory.NewOutcomeRepo(clock.Now)
		scheduler := newTestScheduler(t, retryingAcquirer{}, withTestOutcomes(recorder))
		defer scheduler.Shutdown(timingtest.CleanupContext(t))

		if outcome, err := scheduler.Schedule(t.Context(), ids.NewUserId(ids.Real()), ids.NewTrackId()); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("schedule: %v, %v", outcome, err)
		}

		synctest.Wait()
		status := scheduler.Status(t.Context())
		if len(status.Recent) == 0 || status.Recent[0].State != core.JobRetrying {
			t.Fatalf("recent = %+v, want one %s job", status.Recent, core.JobRetrying)
		}
		if status.Failed != 0 {
			t.Errorf("failed = %d, want 0", status.Failed)
		}
		select {
		case o := <-recorder.Calls():
			t.Errorf("recorder received %+v, want no outcome row for a retrying job", o)
		case <-timingtest.After(50 * time.Millisecond):
		}
	})
}

func TestBackgroundScheduler_ALeaseLostJobRecordsCancelled(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		recorder := memory.NewOutcomeRepo(clock.Now)
		acq := &ctxCapturingAcquirer{started: make(chan struct{}), release: make(chan struct{})}
		queue := &flakyHeartbeatQueue{memJobQueue: newMemJobQueue(make(chan struct{}, 1)), heartbeatErr: core.ErrLeaseLost}
		scheduler := newTestScheduler(t, acq,
			withTestQueue(queue),
			withTestHeartbeatInterval(5*time.Millisecond),
			withTestPollInterval(5*time.Millisecond),
			withTestOutcomes(recorder),
		)
		t.Cleanup(func() {
			close(acq.release)
			scheduler.Shutdown(timingtest.CleanupContext(t))
		})

		if outcome, err := scheduler.Schedule(t.Context(), ids.NewUserId(ids.Real()), ids.NewTrackId()); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("schedule: %v, %v", outcome, err)
		}

		outcome := awaitOutcome(t, recorder.Calls())
		if outcome.Outcome != core.JobCancelled || outcome.Reason != "lease_lost" {
			t.Errorf("outcome = %q reason %q, want %q reason lease_lost", outcome.Outcome, outcome.Reason, core.JobCancelled)
		}
		if failed := scheduler.Status(t.Context()).Failed; failed != 0 {
			t.Errorf("failed = %d, want 0", failed)
		}
	})
}

func TestScheduler_OutcomeCarriesJobKindAndRun(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		recorder := memory.NewOutcomeRepo(clock.Now)
		job := core.Job{TrackID: ids.NewTrackId(), UserID: ids.NewUserId(ids.Real()), Kind: core.JobKindReplace, Run: 2}
		queue := newScriptedClaimQueue(job)
		scheduler := newTestScheduler(t, outcomeAcquirer{},
			withTestQueue(queue), withTestPollInterval(time.Millisecond), withTestOutcomes(recorder))

		t.Cleanup(func() { scheduler.Shutdown(timingtest.CleanupContext(t)) })

		got := assertExactlyOneOutcome(t, recorder.Calls())

		if got.Kind != core.JobKindReplace || got.Run != 2 {
			t.Errorf("outcome kind/run = %q/%d, want replace/2", got.Kind, got.Run)
		}
	})
}

func TestBackgroundScheduler_AJobWhoseLeaseWasReclaimedLeavesTheTrackPending(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		recorder := memory.NewOutcomeRepo(clock.Now)
		userId := ids.NewUserId(ids.Real())
		track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Song", Artist: "Artist", Album: "Album"})
		track.ClaimNumber = 1000
		ledger := memory.NewLedger()
		ledger.Seed(track)
		svc := newTestAcquirer(ledger, pipeline.NewSourceRegistry(&downloadtest.FakeAudioSearcher{SearchErr: errors.New("boom")}))
		scheduler := newTestScheduler(t, svc, withTestOutcomes(recorder))
		defer scheduler.Shutdown(timingtest.CleanupContext(t))

		if outcome, err := scheduler.Schedule(t.Context(), userId, track.ID); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("schedule: %v, %v", outcome, err)
		}

		assertExactlyOneOutcome(t, recorder.Calls())
		awaitIdle(t, scheduler, time.Sleep)
		if got := downloadtest.CommittedTrack(t, ledger, track.ID).Status; got != core.TrackPending {
			t.Errorf("status = %v, want pending: the job ran on a claim number the track no longer carries", got)
		}
		if got := downloadtest.CommittedTrack(t, ledger, track.ID).FailureReason; got != "" {
			t.Errorf("failure_reason = %q, want none", got)
		}
	})
}

func TestBackgroundScheduler_ALedgerRefusalForAStaleClaimRecordsCancelledNotFailedAndWarns(t *testing.T) {
	logs := logging.CaptureText(t, slog.LevelDebug)
	synctest.Test(t, func(t *testing.T) {
		recorder := memory.NewOutcomeRepo(clock.Now)
		userId := ids.NewUserId(ids.Real())
		track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Song", Artist: "Artist", Album: "Album"})
		track.ClaimNumber = 1000
		ledger := memory.NewLedger()
		ledger.Seed(track)
		svc := newTestAcquirer(ledger, pipeline.NewSourceRegistry(&downloadtest.FakeAudioSearcher{SearchErr: errors.New("boom")}))
		scheduler := newTestScheduler(t, svc, withTestOutcomes(recorder))
		defer scheduler.Shutdown(timingtest.CleanupContext(t))

		if outcome, err := scheduler.Schedule(t.Context(), userId, track.ID); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("schedule: %v, %v", outcome, err)
		}

		outcome := assertExactlyOneOutcome(t, recorder.Calls())
		awaitIdle(t, scheduler, time.Sleep)
		if outcome.Outcome != core.JobCancelled || outcome.Reason != jobs.LeaseLostReason {
			t.Errorf("outcome = %q/%q, want %q/%q", outcome.Outcome, outcome.Reason, core.JobCancelled, jobs.LeaseLostReason)
		}
		if want := `level=WARN msg="background acquisition cancelled after lease loss" track_id=` + track.ID.String(); !strings.Contains(logs.String(), want) {
			t.Errorf("logged %s\nwant %q", logs.String(), want)
		}
	})
}

func TestBackgroundScheduler_ATrackDeletedBeforeItsRunReadsItRecordsCancelledAndWarns(t *testing.T) {
	logs := logging.CaptureText(t, slog.LevelDebug)
	synctest.Test(t, func(t *testing.T) {
		recorder := memory.NewOutcomeRepo(clock.Now)
		svc := newTestAcquirer(memory.NewLedger(), pipeline.NewSourceRegistry(&downloadtest.FakeAudioSearcher{}))
		scheduler := newTestScheduler(t, svc, withTestOutcomes(recorder))
		defer scheduler.Shutdown(timingtest.CleanupContext(t))
		gone := ids.NewTrackId()

		if outcome, err := scheduler.Schedule(t.Context(), ids.NewUserId(ids.Real()), gone); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("schedule: %v, %v", outcome, err)
		}

		outcome := assertExactlyOneOutcome(t, recorder.Calls())
		awaitIdle(t, scheduler, time.Sleep)
		if outcome.Outcome != core.JobCancelled || outcome.Reason != jobs.LeaseLostReason {
			t.Errorf("outcome = %q/%q, want %q/%q", outcome.Outcome, outcome.Reason, core.JobCancelled, jobs.LeaseLostReason)
		}
		if want := `level=WARN msg="background acquisition cancelled after lease loss" track_id=` + gone.String(); !strings.Contains(logs.String(), want) {
			t.Errorf("logged %s\nwant %q", logs.String(), want)
		}
	})
}

type fixedLengthProber struct {
	ports.AudioProber
	seconds float64
}

func (p fixedLengthProber) ProbeDuration(context.Context, string) (music.TrackLength, error) {
	return music.KnownTrackLength(p.seconds), nil
}

func TestScheduler_OutcomeCarriesTheRunsConfidenceSourceAndLengths(t *testing.T) {
	const target = 215.0
	stored := downloadtest.Candidate(
		"https://youtube.com/watch?v=abcdefghijk",
		downloadtest.WithTitle("Lil Tecca - Fell In Love"),
		downloadtest.WithSource("fake"),
		downloadtest.WithDuration(214),
	)
	audio := filepath.Join(t.TempDir(), "song.mp3")
	if err := os.WriteFile(audio, []byte("audio"), 0o600); err != nil {
		t.Fatalf("write audio: %v", err)
	}
	cases := []struct {
		name         string
		searcher     *downloadtest.FakeAudioSearcher
		measured     float64
		wantSource   string
		wantMeasured float64
		wantScored   bool
	}{
		{"stored file", &downloadtest.FakeAudioSearcher{Results: []core.AudioCandidate{stored}, DownloadPath: audio}, 213.4, string(sourcekey.Of(stored.URL)), 213.4, true},
		{"no match: target, no measurement", &downloadtest.FakeAudioSearcher{}, 0, "", 0, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				recorder := memory.NewOutcomeRepo(clock.Now)
				userId := ids.NewUserId(ids.Real())
				ledger := memory.NewLedger()
				track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Fell In Love", Artist: "Lil Tecca"})
				track.CatalogDuration = music.KnownTrackLength(target)
				ledger.Seed(track)
				svc := newTestAcquirer(ledger, pipeline.NewSourceRegistry(tc.searcher), func(deps *pipeline.AcquireDeps) {
					deps.Stages.Prober = fixedLengthProber{AudioProber: deps.Stages.Prober, seconds: tc.measured}
				})
				scheduler := newTestScheduler(t, svc, withTestOutcomes(recorder))
				defer scheduler.Shutdown(timingtest.CleanupContext(t))

				if outcome, err := scheduler.Schedule(t.Context(), userId, track.ID); err != nil || outcome != core.ScheduleAccepted {
					t.Fatalf("schedule: %v, %v", outcome, err)
				}

				got := assertExactlyOneOutcome(t, recorder.Calls())
				awaitIdle(t, scheduler, time.Sleep)
				if (got.Confidence > 0) != tc.wantScored || string(got.SourceKey) != tc.wantSource || got.TargetSeconds != target || got.MeasuredSeconds != tc.wantMeasured {
					t.Errorf("outcome = %v/%q/%v/%v, want scored=%v/%q/%v/%v", got.Confidence, got.SourceKey, got.TargetSeconds, got.MeasuredSeconds, tc.wantScored, tc.wantSource, float64(target), tc.wantMeasured)
				}
			})
		})
	}
}

func claimedPendingTrack(t *testing.T, claimNumber int) (*memory.Ledger, memory.LedgerTrack) {
	t.Helper()
	userId := ids.NewUserId(ids.Real())
	ledger := memory.NewLedger()
	track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Song", Artist: "Artist", Album: "Album"})
	track.ClaimNumber = core.ClaimNumber(claimNumber)
	ledger.Seed(track)
	return ledger, track
}

func panicThroughTheLedger(t *testing.T, store ports.LibraryTracks, job core.Job) (*scriptedClaimQueue, *downloadtest.RecordingPublisher) {
	t.Helper()
	pub := downloadtest.NewRecordingPublisher()
	svc := newTestAcquirer(store, pipeline.NewSourceRegistry(&downloadtest.FakeAudioSearcher{}), publishingTo(pub))
	return panicOnClaim(t, svc, job), pub
}

func TestBackgroundScheduler_APanickedJobAtTheRunCapThatStillHoldsItsLeaseFailsTheTrack(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ledger, track := claimedPendingTrack(t, 7)
		job := core.Job{TrackID: track.ID, UserID: track.UserId, ClaimNumber: 7, Run: pipeline.MaxAcquisitionAttempts}

		_, pub := panicThroughTheLedger(t, ledger, job)

		if got := downloadtest.CommittedTrack(t, ledger, track.ID).Status; got != core.TrackFailed {
			t.Errorf("status = %v, want failed: the job still holds the lease", got)
		}
		if got := pub.Count(events.TypeTrackAcquisitionFailed); got != 1 {
			t.Errorf("track_acquisition_failed publishes = %d, want 1", got)
		}
	})
}

func TestBackgroundScheduler_APanickedJobOneClaimBehindDoesNotFailTheTrackOrAnnounceIt(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ledger, track := claimedPendingTrack(t, 7)
		job := core.Job{TrackID: track.ID, UserID: track.UserId, ClaimNumber: 6, Run: pipeline.MaxAcquisitionAttempts}

		_, pub := panicThroughTheLedger(t, ledger, job)

		stored := downloadtest.CommittedTrack(t, ledger, track.ID)
		if stored.Status != core.TrackPending {
			t.Errorf("status = %v, want pending: a claim number one behind has lost the lease", stored.Status)
		}
		if stored.FailureReason != "" {
			t.Errorf("failure_reason = %q, want none", stored.FailureReason)
		}
		if got := pub.Count(events.TypeTrackAcquisitionFailed); got != 0 {
			t.Errorf("track_acquisition_failed publishes = %d, want 0: nothing failed", got)
		}
	})
}

func TestBackgroundScheduler_APanickedJobWithNoClaimNumberNeverFailsTheTrack(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ledger, track := claimedPendingTrack(t, 1000)
		job := core.Job{TrackID: track.ID, UserID: track.UserId, ClaimNumber: 0, Run: pipeline.MaxAcquisitionAttempts}

		panicThroughTheLedger(t, ledger, job)

		if got := downloadtest.CommittedTrack(t, ledger, track.ID).Status; got != core.TrackPending {
			t.Errorf("status = %v, want pending: a claimed job without its number must not write past a newer claim", got)
		}
	})
}

func TestBackgroundScheduler_APanickedJobAtTheRunCapSurvivesARefusalThatPanicsAndIsReleasedForALaterRun(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		job := core.Job{TrackID: ids.NewTrackId(), UserID: ids.NewUserId(ids.Real()), ClaimNumber: 7, Run: pipeline.MaxAcquisitionAttempts}

		var queue *scriptedClaimQueue
		if err := background.Try("scheduler", func() {
			queue, _ = panicThroughTheLedger(t, &panicLedger{}, job)
		}); err != nil {
			t.Fatalf("panic escaped the scheduler: %v", err)
		}

		if queue == nil {
			t.Fatal("panicThroughTheLedger returned no queue recorder")
		}
		if settled, released := queue.settled.Load(), queue.released.Load(); settled != 0 || released != 1 {
			t.Errorf("settled %d and released %d times, want released once: a refusal that panicked was not written", settled, released)
		}
	})
}

func TestBackgroundScheduler_APanickedReplaceOrUpgradeThatLostItsLeaseLeavesTheTrackPending(t *testing.T) {
	for _, kind := range []core.JobKind{core.JobKindReplace, core.JobKindUpgrade} {
		t.Run(string(kind), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ledger, track := claimedPendingTrack(t, 1000)
				job := core.Job{TrackID: track.ID, UserID: track.UserId, Kind: kind, ClaimNumber: 1, Run: pipeline.MaxAcquisitionAttempts}

				panicThroughTheLedger(t, ledger, job)

				if got := downloadtest.CommittedTrack(t, ledger, track.ID).Status; got != core.TrackPending {
					t.Errorf("status = %v, want pending: the panicked %s job no longer holds the lease", got, kind)
				}
			})
		})
	}
}

func TestBackgroundScheduler_APanickedUpgradeAtTheRunCapThatHoldsItsLeaseLeavesAReadyTrackReady(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		userId := ids.NewUserId(ids.Real())
		ledger := memory.NewLedger()
		track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Song", Artist: "Artist", Album: "Album"})
		downloadtest.MakeReady(&track, "audio/ref.mp3")
		track.ClaimNumber = 7
		ledger.Seed(track)
		job := core.Job{TrackID: track.ID, UserID: userId, Kind: core.JobKindUpgrade, ClaimNumber: 7, Run: pipeline.MaxAcquisitionAttempts}

		panicThroughTheLedger(t, ledger, job)

		if got := downloadtest.CommittedTrack(t, ledger, track.ID).Status; got != core.TrackReady {
			t.Errorf("status = %v, want ready: a failed upgrade never un-readies the playing file", got)
		}
	})
}

func TestNewBackgroundAcquisitionScheduler_RefusesAMissingClock(t *testing.T) {
	withoutClock := testSchedulerPorts()
	withoutClock.Now = nil

	_, err := jobs.NewBackgroundAcquisitionScheduler(t.Context(), outcomeAcquirer{}, withoutClock, jobs.SchedulerSettings{Workers: 1})

	if !errors.Is(err, pipeline.ErrMissingCollaborator) || !strings.Contains(err.Error(), "clock") {
		t.Errorf("error = %v, want ErrMissingCollaborator naming the clock", err)
	}
}

func TestUpgradeLaneOf_RefusesAMissingRunner(t *testing.T) {
	_, err := jobs.UpgradeLaneOf(nil, 2)

	const want = "UpgradeLaneOf: runner: a required collaborator is missing; pass an explicit adapter when the wiring has none"
	if !errors.Is(err, pipeline.ErrMissingCollaborator) || err.Error() != want {
		t.Errorf("error = %v, want ErrMissingCollaborator reading %q", err, want)
	}
}

func TestUpgradeLaneOf_RefusesALaneWithoutAWorker(t *testing.T) {
	for _, workers := range []int{0, -1} {
		_, err := jobs.UpgradeLaneOf(panickingUpgrader{}, workers)

		if !errors.Is(err, jobs.ErrUpgradeWorkersBelowOne) {
			t.Errorf("workers %d: error = %v, want ErrUpgradeWorkersBelowOne", workers, err)
		}
	}
}

func TestNewBackgroundAcquisitionScheduler_RefusesAMissingPort(t *testing.T) {
	cases := map[string]func(*jobs.SchedulerPorts){
		"Queue":               func(p *jobs.SchedulerPorts) { p.Queue = nil },
		"Upgrades":            func(p *jobs.SchedulerPorts) { p.Upgrades = jobs.UpgradeLane{} },
		"Notifier":            func(p *jobs.SchedulerPorts) { p.Notifier = nil },
		"Outcomes":            func(p *jobs.SchedulerPorts) { p.Outcomes = nil },
		"Events":              func(p *jobs.SchedulerPorts) { p.Events = nil },
		"VerifySkips":         func(p *jobs.SchedulerPorts) { p.VerifySkips = nil },
		"FingerprintVerified": func(p *jobs.SchedulerPorts) { p.FingerprintVerified = nil },
		"Timer":               func(p *jobs.SchedulerPorts) { p.Timer = nil },
		"Ticker":              func(p *jobs.SchedulerPorts) { p.Ticker = nil },
		"Timeout":             func(p *jobs.SchedulerPorts) { p.Timeout = nil },
		"Unit":                func(p *jobs.SchedulerPorts) { p.Unit = nil },
	}
	for field, drop := range cases {
		t.Run(field, func(t *testing.T) {
			wiring := testSchedulerPorts()
			drop(&wiring)

			_, err := jobs.NewBackgroundAcquisitionScheduler(t.Context(), outcomeAcquirer{}, wiring, jobs.SchedulerSettings{Workers: 1})

			if !errors.Is(err, pipeline.ErrMissingCollaborator) || !strings.Contains(err.Error(), field) {
				t.Errorf("error = %v, want ErrMissingCollaborator naming %s", err, field)
			}
		})
	}
}

func TestScheduler_AFirstTierOutageOnAnEarlyRunIsReleasedForARetry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: ids.NewUserId(ids.Real()), Title: "Song", Artist: "Artist", Album: "Album"})
		ledger := memory.NewLedger(track)
		svc := newTestAcquirer(ledger, downloadtest.FirstTierOutage())

		outcome := runOneJob(t, svc, track)

		if !outcome.released || outcome.delay != 30*time.Second {
			t.Errorf("outcome = %+v, want the first run released for 30s: the first tier was down, not empty", outcome)
		}
		if got, _ := ledger.Track(track.ID); got.Status != core.TrackPending {
			t.Errorf("status = %v, want pending while the job waits for its retry", got.Status)
		}
	})
}

func TestScheduler_ABrokenSearchIsSettledWithoutARetry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: ids.NewUserId(ids.Real()), Title: "Song", Artist: "Artist", Album: "Album"})
		ledger := memory.NewLedger(track)
		svc := newTestAcquirer(ledger, downloadtest.BrokenSearchBesideEmptyResults())

		outcome := runOneJob(t, svc, track)

		if outcome.released {
			t.Errorf("outcome = %+v, want a degraded search settled, not retried", outcome)
		}
		if code, _ := music.SplitFailureReason(downloadtest.CommittedTrack(t, ledger, track.ID).FailureReason); code != music.FailureAcquisitionFailed {
			t.Errorf("persisted failure code = %q, want acquisition_failed", code)
		}
	})
}

func TestScheduler_AJobThatRunsOutItsOwnTimeIsRetried(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: ids.NewUserId(ids.Real()), Title: "Song", Artist: "Artist", Album: "Album"})
		ledger := memory.NewLedger(track)
		stalled := pipeline.NewSourceRegistry(&downloadtest.AnsweringSource{Source: "ytdlp", Stall: true})
		svc := newTestAcquirer(ledger, stalled)

		outcome := runOneJob(t, svc, track)

		if !outcome.released {
			t.Errorf("outcome = %+v, want the job released: its own timeout is transient", outcome)
		}
		if got, _ := ledger.Track(track.ID); got.Status != core.TrackPending {
			t.Errorf("status = %v, want pending while the job waits for its retry", got.Status)
		}
	})
}

func TestScheduledRun_TellsTheClientWhenItReachesTheUpdateTrackStage(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: ids.NewUserId(ids.Real()), Title: "Blinding Lights", Artist: "The Weeknd", Album: "After Hours"})
		ledger := memory.NewLedger(track)
		svc := newTestAcquirer(ledger, pipeline.NewSourceRegistry(downloadtest.FreshAudioSource{}))
		progress := &progressStages{}

		outcome := oneJob{acquirer: svc, track: track, opts: []any{withTestSchedulerEvents(progress)}}.outcome(t)

		if !outcome.settled {
			t.Fatalf("job outcome = %+v, want the run settled", outcome)
		}
		if stages := progress.reported(); !slices.Contains(stages, "update_track") {
			t.Errorf("progress stages = %v, want %q among them: the mobile client renders this name", stages, "update_track")
		}
	})
}
