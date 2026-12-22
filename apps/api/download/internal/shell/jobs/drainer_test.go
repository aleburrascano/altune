package jobs_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/core"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/clock"
	"altune/api/shared/clock/clocktest"
	"altune/api/shared/events"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"altune/api/shared/timingtest"
	"context"
	"log/slog"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

func TestScheduler_ShutdownWaitsForAnInFlightJobToFinishAndDoesNotCancelIt(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		acquirer := &holdingAcquirer{release: make(chan struct{})}
		scheduler := newTestScheduler(t, acquirer)
		if outcome, err := scheduler.Schedule(t.Context(), ids.NewUserId(ids.Real()), ids.NewTrackId()); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("Schedule = %v, %v, want ScheduleAccepted", outcome, err)
		}
		synctest.Wait()

		returned := make(chan struct{})
		go func() {
			scheduler.Shutdown(t.Context())
			close(returned)
		}()
		synctest.Wait()
		select {
		case <-returned:
			t.Fatal("Shutdown returned while a job was still in flight, want it to drain first")
		default:
		}

		close(acquirer.release)
		synctest.Wait()
		select {
		case <-returned:
		default:
			t.Fatal("Shutdown did not return after the in-flight job finished")
		}
		if status := scheduler.Status(t.Context()); status.Succeeded != 1 || status.Failed != 0 {
			t.Errorf("succeeded = %d, failed = %d, want the job to finish normally (1, 0), not be cancelled", status.Succeeded, status.Failed)
		}
	})
}

func TestBackgroundScheduler_ShutdownMidSearch_ReleasesTheJobForAnotherWorker(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		userId := ids.NewUserId(ids.Real())
		track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Song", Artist: "Artist", Album: "Album"})
		ledger := memory.NewLedger()
		ledger.Seed(track)
		source := downloadtest.NewBlockingSource()
		svc := newTestAcquirer(downloadtest.LiveContextLedger{Ledger: ledger}, pipeline.NewSourceRegistry(source))
		const drainBudget = time.Minute
		manual := clocktest.NewManual(clock.Now())
		scheduler := newTestScheduler(t, svc, withTestDrainBudget(drainBudget), withTestTimeout(manual.Timeout()))
		if outcome, err := scheduler.Schedule(t.Context(), userId, track.ID); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("schedule: %v, %v", outcome, err)
		}
		<-source.Searching

		down := make(chan struct{})
		go func() {
			defer close(down)
			scheduler.Shutdown(timingtest.CleanupContext(t))
		}()
		manual.BlockUntil(t, 1)
		manual.Advance(drainBudget)
		<-down

		settled := downloadtest.CommittedTrack(t, ledger, track.ID)
		if settled.Status != core.TrackPending {
			t.Errorf("status = %v, want %v (released for another worker)", settled.Status, core.TrackPending)
		}
		if settled.FailureReason != "" {
			t.Errorf("persisted failure_reason = %q, want nil", settled.FailureReason)
		}
	})
}

func TestBackgroundScheduler_ShutdownMidSearch_ReleasesTheReplaceJobForAnotherWorker(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		logs := logging.CaptureJSON(t, slog.LevelDebug)
		userId := ids.NewUserId(ids.Real())
		track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Song", Artist: "Artist", Album: "Album"})
		sourceURL := "https://www.youtube.com/watch?v=currentAAAA"
		track.AudioSourceURL = &sourceURL
		ledger := memory.NewLedger()
		ledger.Seed(track)
		source := downloadtest.NewBlockingSource()
		svc := newTestAcquirer(downloadtest.LiveContextLedger{Ledger: ledger}, pipeline.NewSourceRegistry(source))
		scheduler := newTestScheduler(t, svc, withTestDrainBudget(10*time.Millisecond))
		if outcome, err := scheduler.ScheduleReplace(t.Context(), userId, track.ID); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("schedule replace: %v, %v", outcome, err)
		}
		<-source.Searching

		scheduler.Shutdown(timingtest.CleanupContext(t))

		settled := downloadtest.CommittedTrack(t, ledger, track.ID)
		if settled.Status != core.TrackPending {
			t.Errorf("status = %v, want %v (released for another worker)", settled.Status, core.TrackPending)
		}
		if settled.FailureReason != "" {
			t.Errorf("persisted failure_reason = %q, want nil", settled.FailureReason)
		}
		if downloadtest.FindLogRecord(t, logs, "acquisition.job_ended_with_error") == nil {
			t.Error("want an acquisition.job_ended_with_error log for the scheduler-cancelled replace, got none")
		}
	})
}

func TestBackgroundScheduler_ShutdownCancellation_LeavesTheQueuedJobUnclaimed(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		userId := ids.NewUserId(ids.Real())
		base := memory.NewLedger()
		running := newPendingTrack(t, userId, base)
		queued := newPendingTrack(t, userId, base)

		ledger := &holdOneLibraryTracks{Ledger: base, hold: running.ID, holding: make(chan struct{}), release: make(chan struct{})}
		pub := downloadtest.NewRecordingPublisher()
		svc := newTestAcquirer(ledger, pipeline.NewSourceRegistry(&downloadtest.FakeAudioSearcher{}), publishingTo(pub))
		queue := newMemJobQueue(make(chan struct{}, 1))
		scheduler := newTestScheduler(t, svc, withTestQueue(queue), withTestDrainBudget(10*time.Millisecond))
		t.Cleanup(func() {
			close(ledger.release)
			scheduler.Shutdown(timingtest.CleanupContext(t))
		})

		if outcome, err := scheduler.Schedule(t.Context(), userId, running.ID); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("first Schedule = %v, %v, want ScheduleAccepted", outcome, err)
		}
		<-ledger.holding

		if outcome, err := scheduler.Schedule(t.Context(), userId, queued.ID); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("second Schedule = %v, %v, want ScheduleAccepted (admitted, waiting for a slot)", outcome, err)
		}

		shutdownCtx, shutdownCancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
		defer shutdownCancel()
		scheduler.Shutdown(shutdownCtx)

		if _, settled := settledJob(t, scheduler, queued.ID.String()); settled {
			t.Fatal("queued job was claimed by shutdown, want left untouched in the queue")
		}

		if _, ok := claimableTracks(t, queue)[queued.ID.String()]; !ok {
			t.Error("queued job missing from the queue after shutdown, want still enqueued for the next worker")
		}

		stored := downloadtest.CommittedTrack(t, base, queued.ID)
		if stored.Status != core.TrackPending {
			t.Errorf("queued track status = %v, want %v (untouched by shutdown)", stored.Status, core.TrackPending)
		}
		if got := pub.Count(events.TypeTrackAcquisitionFailed); got != 0 {
			t.Errorf("track_acquisition_failed publishes = %d, want 0", got)
		}
	})
}

func TestBackgroundScheduler_ShutdownMidRun_RecordsTheOutcomeOnALiveContext(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		userId := ids.NewUserId(ids.Real())
		track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Song", Artist: "Artist", Album: "Album"})
		ledger := memory.NewLedger()
		ledger.Seed(track)
		source := downloadtest.NewBlockingSource()
		recorder := memory.NewOutcomeRepo(clock.Now)
		svc := newTestAcquirer(downloadtest.LiveContextLedger{Ledger: ledger}, pipeline.NewSourceRegistry(source))
		scheduler := newTestScheduler(t, svc, withTestOutcomes(recorder), withTestDrainBudget(10*time.Millisecond))
		if outcome, err := scheduler.Schedule(t.Context(), userId, track.ID); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("schedule: %v, %v", outcome, err)
		}
		<-source.Searching

		scheduler.Shutdown(timingtest.CleanupContext(t))

		outcome := assertExactlyOneOutcome(t, recorder.Calls())
		awaitNothingInFlight(t, scheduler, time.Sleep)
		if outcome.TrackID != track.ID {
			t.Errorf("track id = %q, want %q", outcome.TrackID, track.ID.String())
		}
		if outcome.Outcome != core.JobCancelled {
			t.Errorf("outcome = %q, want %q (a job cut mid-run by shutdown is released for retry, not failed)", outcome.Outcome, core.JobCancelled)
		}
		if outcome.Reason != "shutdown" {
			t.Errorf("reason = %q, want %q", outcome.Reason, "shutdown")
		}
		if ctxErr := <-recorder.ContextErrors(); ctxErr != nil {
			t.Errorf("Record's context was already done (%v), want a live context detached from the cancelled job", ctxErr)
		}
	})
}

func TestBackgroundScheduler_ShutdownBeforeStart_LeavesTheQueuedJobWithNoOutcome(t *testing.T) {
	synctest.Test(t, func(t *testing.T) { leavesTheQueuedJobWithNoOutcomeOnShutdown(t, time.Sleep) })
}

func leavesTheQueuedJobWithNoOutcomeOnShutdown(t *testing.T, sleep func(time.Duration)) {
	userId := ids.NewUserId(ids.Real())
	base := memory.NewLedger()
	running := newPendingTrack(t, userId, base)
	queued := newPendingTrack(t, userId, base)
	ledger := &holdOneLibraryTracks{Ledger: base, hold: running.ID, holding: make(chan struct{}), release: make(chan struct{})}
	svc := newTestAcquirer(ledger, pipeline.NewSourceRegistry(&downloadtest.FakeAudioSearcher{}))
	recorder := memory.NewOutcomeRepo(clock.Now)
	scheduler := newTestScheduler(t, svc, withTestOutcomes(recorder), withTestDrainBudget(10*time.Millisecond))
	var released sync.Once
	release := func() {
		released.Do(func() { close(ledger.release) })
		deadline := clock.Now().Add(jobSettleTimeout)
		for scheduler.Status(t.Context()).InFlight > 0 && clock.Now().Before(deadline) {
			sleep(time.Millisecond)
		}
		if inFlight := scheduler.Status(t.Context()).InFlight; inFlight > 0 {
			t.Errorf("%d jobs still in flight %s after release", inFlight, jobSettleTimeout)
		}
	}
	t.Cleanup(release)

	if outcome, err := scheduler.Schedule(t.Context(), userId, running.ID); err != nil || outcome != core.ScheduleAccepted {
		t.Fatalf("first schedule: %v, %v", outcome, err)
	}
	<-ledger.holding
	if outcome, err := scheduler.Schedule(t.Context(), userId, queued.ID); err != nil || outcome != core.ScheduleAccepted {
		t.Fatalf("second schedule: %v, %v", outcome, err)
	}
	shutdownCtx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel()
	scheduler.Shutdown(shutdownCtx)
	release()

	only := awaitOutcome(t, recorder.Calls())
	if only.TrackID != running.ID {
		t.Fatalf("recorded track = %q, want the running track %q (the queued job was never claimed)", only.TrackID, running.ID.String())
	}
	if only.Outcome != core.JobCancelled {
		t.Errorf("outcome = %q, want %q", only.Outcome, core.JobCancelled)
	}
	if only.Reason != "shutdown" {
		t.Errorf("reason = %q, want %q", only.Reason, "shutdown")
	}
	if ctxErr := <-recorder.ContextErrors(); ctxErr != nil {
		t.Errorf("Record's context was already done (%v), want a live context", ctxErr)
	}

	select {
	case extra := <-recorder.Calls():
		t.Fatalf("recorder received a call for the never-claimed queued job %+v, want none", extra)
	case <-timingtest.After(50 * time.Millisecond):
	}
}

func TestBackgroundScheduler_Shutdown_WaitsForTheInFlightOutcomeWrite(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		recorder := memory.NewOutcomeRepo(clock.Now)
		hang := 300 * time.Millisecond
		recorder.HangFor(hang, timingtest.After)
		svc := newTestAcquirer(memory.NewLedger(), pipeline.NewSourceRegistry(&downloadtest.FakeAudioSearcher{}))
		scheduler := newTestScheduler(t, svc, withTestOutcomes(recorder))

		start := clock.Now()
		if outcome, err := scheduler.Schedule(t.Context(), ids.NewUserId(ids.Real()), ids.NewTrackId()); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("schedule: %v, %v", outcome, err)
		}
		awaitIdle(t, scheduler, time.Sleep)

		scheduler.Shutdown(timingtest.CleanupContext(t))
		elapsed := clock.Now().Sub(start)

		if elapsed < hang {
			t.Errorf("Shutdown returned %s after Schedule, want at least the %s the in-flight outcome write takes", elapsed, hang)
		}
		assertExactlyOneOutcome(t, recorder.Calls())
	})
}
