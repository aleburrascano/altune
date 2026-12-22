package jobs_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/core"
	"altune/api/download/internal/shell/jobs"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/clock"
	"altune/api/shared/errtest"
	"altune/api/shared/events"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"altune/api/shared/timingtest"
	"context"
	"errors"
	"log/slog"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

const (
	racingSchedulers     = 8
	shutdownRaceAttempts = 300
)

func TestBackgroundScheduler_ScheduleRacingShutdown_NeverLosesAnAcceptedJob(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for attempt := 0; attempt < shutdownRaceAttempts; attempt++ {
			accepted, settled, remaining := scheduleWhileShuttingDown(t)

			for _, id := range accepted {
				_, isSettled := settled[id]
				_, isRemaining := remaining[id]
				if isSettled == isRemaining {
					t.Fatalf("attempt %d: track %s settled=%v, still queued=%v, want exactly one true (never both, never neither)",
						attempt, id, isSettled, isRemaining)
				}
			}
		}
	})
}

func scheduleWhileShuttingDown(t *testing.T) (accepted []string, settled map[string]core.JobRecord, remaining map[string]struct{}) {
	t.Helper()
	svc := newTestAcquirer(&countingLedger{}, pipeline.NewSourceRegistry(&downloadtest.FakeAudioSearcher{}))
	var queueAhead atomic.Int64
	queue := memory.NewQueueOfAnyTrack(make(chan struct{}, 1), func() time.Time { return clock.Now().Add(time.Duration(queueAhead.Load())) })
	scheduler := newTestScheduler(t, svc, withTestWorkers(4),
		withTestQueue(queue), withTestPollInterval(time.Millisecond))

	userId := ids.NewUserId(ids.Real())

	var mu sync.Mutex
	start := make(chan struct{})
	callers := timingtest.NewGroup(t)
	for range racingSchedulers {
		trackId := ids.NewTrackId()
		callers.Go(t.Context(), func() {
			<-start
			if outcome, err := scheduler.Schedule(t.Context(), userId, trackId); err == nil && outcome == core.ScheduleAccepted {
				mu.Lock()
				accepted = append(accepted, trackId.String())
				mu.Unlock()
			}
		})

	}
	drained := make(chan struct{})
	var recent []core.JobRecord
	go func() {
		defer close(drained)
		<-start
		scheduler.Shutdown(timingtest.CleanupContext(t))
		recent = scheduler.Status(t.Context()).Recent
	}()

	close(start)
	<-drained
	callers.Wait()

	settled = make(map[string]core.JobRecord, len(recent))
	for _, job := range recent {
		settled[job.TrackID.String()] = job
	}
	queueAhead.Store(int64(24 * time.Hour))
	remaining = claimableTracks(t, queue)
	return accepted, settled, remaining
}

func trackHeldByJob(t *testing.T, advance func(time.Duration), hold func(*jobs.BackgroundAcquisitionScheduler) (core.ScheduleOutcome, error)) (*jobs.BackgroundAcquisitionScheduler, func()) {
	t.Helper()
	ledger := &burstLedger{started: make(chan struct{}), release: make(chan struct{})}
	svc := newTestAcquirer(ledger, pipeline.NewSourceRegistry(&downloadtest.FakeAudioSearcher{}))
	scheduler := newTestScheduler(t, svc, withTestWorkers(2))
	t.Cleanup(func() {
		scheduler.Shutdown(timingtest.CleanupContext(t))
	})
	var released sync.Once
	drain := func() {
		released.Do(func() { close(ledger.release) })
		awaitIdle(t, scheduler, advance)
	}
	t.Cleanup(drain)
	mustSchedule(t)(hold(scheduler))
	<-ledger.started
	return scheduler, drain
}

func TestBackgroundScheduler_AReplaceWaitsOutAPlainJobOnTheSameTrack(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		userId, trackId := ids.NewUserId(ids.Real()), ids.NewTrackId()
		scheduler, drain := trackHeldByJob(t, time.Sleep, func(s *jobs.BackgroundAcquisitionScheduler) (core.ScheduleOutcome, error) {
			return s.Schedule(t.Context(), userId, trackId)
		})

		if outcome, err := scheduler.ScheduleReplace(t.Context(), userId, trackId); err != nil || outcome != core.ScheduleJobInFlight {
			t.Fatalf("replace while a plain job runs = %v, %v, want ScheduleJobInFlight", outcome, err)
		}
		drain()

		if outcome, err := scheduler.ScheduleReplace(t.Context(), userId, trackId); err != nil || outcome != core.ScheduleAccepted {
			t.Errorf("replace after the plain job settled = %v, %v, want ScheduleAccepted", outcome, err)
		}
	})
}

func TestBackgroundScheduler_ARetryWaitsOutAReplaceOnTheSameTrack(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		userId, trackId := ids.NewUserId(ids.Real()), ids.NewTrackId()
		scheduler, drain := trackHeldByJob(t, time.Sleep, func(s *jobs.BackgroundAcquisitionScheduler) (core.ScheduleOutcome, error) {
			return s.ScheduleReplace(t.Context(), userId, trackId)
		})

		if outcome, err := scheduler.Schedule(t.Context(), userId, trackId); err != nil || outcome != core.ScheduleJobInFlight {
			t.Fatalf("retry while a replace runs = %v, %v, want ScheduleJobInFlight", outcome, err)
		}
		drain()

		if outcome, err := scheduler.Schedule(t.Context(), userId, trackId); err != nil || outcome != core.ScheduleAccepted {
			t.Errorf("retry after the replace settled = %v, %v, want ScheduleAccepted", outcome, err)
		}
	})
}

type countingLedger struct {
	emptyLedger
	calls atomic.Int32
}

func (r *countingLedger) enter() {
	r.calls.Add(1)
}

func (r *countingLedger) Get(ctx context.Context, id ids.TrackId, userId ids.UserId) (*core.TrackSnapshot, error) {
	r.enter()
	return r.emptyLedger.Get(ctx, id, userId)
}

func (r *countingLedger) Complete(ctx context.Context, claim core.TrackClaim, c core.Completion) error {
	r.enter()
	return r.emptyLedger.Complete(ctx, claim, c)
}

func (r *countingLedger) Fail(ctx context.Context, claim core.TrackClaim, reason string) error {
	r.enter()
	return r.emptyLedger.Fail(ctx, claim, reason)
}

func (r *countingLedger) RevertAt(ctx context.Context, track core.TrackSnapshot) error {
	r.enter()
	return r.emptyLedger.RevertAt(ctx, track)
}

func TestBackgroundScheduler_Schedule_LogsCarryTheUserTheTrackBelongsTo(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		logs := logging.CaptureJSON(t, slog.LevelDebug)
		scheduler := newTestScheduler(t, outcomeAcquirer{})
		t.Cleanup(func() { scheduler.Shutdown(timingtest.CleanupContext(t)) })
		userId := ids.NewUserId(ids.Real())

		if outcome, err := scheduler.Schedule(t.Context(), userId, ids.NewTrackId()); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("schedule: %v, %v", outcome, err)
		}

		attrs := downloadtest.FindLogRecord(t, logs, "acquisition.scheduling")
		if attrs[logging.KeyUserID] != userId.String() {
			t.Errorf("acquisition.scheduling user_id = %q, want %q", attrs[logging.KeyUserID], userId.String())
		}
	})
}

func TestBackgroundScheduler_Schedule_AfterShutdownIsRefusedAndRunsNothing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ledger := &countingLedger{}
		svc := newTestAcquirer(ledger, pipeline.NewSourceRegistry(&downloadtest.FakeAudioSearcher{}))
		scheduler := newTestScheduler(t, svc)

		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		scheduler.Shutdown(ctx)

		if outcome, err := scheduler.Schedule(t.Context(), ids.NewUserId(ids.Real()), ids.NewTrackId()); err != nil || outcome != core.ScheduleShuttingDown {
			t.Errorf("Schedule after shutdown = %v, %v, want ScheduleShuttingDown", outcome, err)
		}
		awaitIdle(t, scheduler, time.Sleep)

		if got := ledger.calls.Load(); got != 0 {
			t.Errorf("GetByID calls = %d, want 0 (schedule after shutdown must be a no-op)", got)
		}
	})
}

func TestBackgroundScheduler_ScheduleDuringShutdown_Refuses(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		userId := ids.NewUserId(ids.Real())
		base := memory.NewLedger()
		running := newPendingTrack(t, userId, base)
		queued := newPendingTrack(t, userId, base)

		ledger := &holdOneLibraryTracks{Ledger: base, hold: running.ID, holding: make(chan struct{}), release: make(chan struct{})}
		pub := downloadtest.NewRecordingPublisher()
		svc := newTestAcquirer(ledger, pipeline.NewSourceRegistry(&downloadtest.FakeAudioSearcher{}), publishingTo(pub))
		scheduler := newTestScheduler(t, svc, withTestDrainBudget(time.Hour))
		t.Cleanup(func() {
			close(ledger.release)
			scheduler.Shutdown(timingtest.CleanupContext(t))
		})

		if outcome, err := scheduler.Schedule(t.Context(), userId, running.ID); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("first Schedule = %v, %v, want ScheduleAccepted", outcome, err)
		}
		<-ledger.holding

		shutdownCtx, shutdownCancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
		defer shutdownCancel()
		shutdownDone := make(chan struct{})
		go func() {
			defer close(shutdownDone)
			scheduler.Shutdown(shutdownCtx)
		}()
		synctest.Wait()

		if outcome, err := scheduler.Schedule(t.Context(), userId, queued.ID); err != nil || outcome != core.ScheduleShuttingDown {
			t.Errorf("Schedule once admission is closed = %v, %v, want ScheduleShuttingDown", outcome, err)
		}

		<-shutdownDone

		stored := downloadtest.CommittedTrack(t, base, queued.ID)
		if stored.Status != core.TrackPending {
			t.Errorf("refused track status = %v, want %v (untouched)", stored.Status, core.TrackPending)
		}
		if got := pub.Count(events.TypeTrackAcquisitionFailed); got != 0 {
			t.Errorf("track_acquisition_failed publishes = %d, want 0", got)
		}
	})
}

func TestBackgroundScheduler_PauseRefusesAdmissionUntilResume(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		acq := &startedAcquirer{started: make(chan struct{}, 2), release: make(chan struct{})}
		close(acq.release)
		scheduler := newTestScheduler(t, acq, withTestPollInterval(10*time.Millisecond))
		defer scheduler.Shutdown(timingtest.CleanupContext(t))

		user := ids.NewUserId(ids.Real())
		scheduler.Pause()
		pausedStates := []bool{scheduler.Status(t.Context()).Paused}

		refused := ids.NewTrackId()
		if outcome, err := scheduler.Schedule(t.Context(), user, refused); err != nil || outcome != core.SchedulePaused {
			t.Fatalf("schedule while paused = %v, %v, want SchedulePaused", outcome, err)
		}
		if outcome, err := scheduler.ScheduleReplace(t.Context(), user, ids.NewTrackId()); err != nil || outcome != core.SchedulePaused {
			t.Fatalf("replace while paused = %v, %v, want SchedulePaused", outcome, err)
		}
		if _, queued := settledJob(t, scheduler, refused.String()); queued {
			t.Fatal("refused job settled, want it never enqueued")
		}

		scheduler.Resume()
		pausedStates = append(pausedStates, scheduler.Status(t.Context()).Paused)
		if !slices.Equal(pausedStates, []bool{true, false}) {
			t.Errorf("Status().Paused after Pause and after Resume = %v, want true then false", pausedStates)
		}
		accepted := ids.NewTrackId()
		if outcome, err := scheduler.Schedule(t.Context(), user, accepted); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("schedule after Resume = %v, %v, want ScheduleAccepted", outcome, err)
		}
		if settled := awaitSettledJob(t, scheduler, accepted.String()); settled.State != core.JobSucceeded {
			t.Errorf("post-resume job state = %q, want %q", settled.State, core.JobSucceeded)
		}
	})
}

type conflictingQueue struct {
	*memJobQueue
	enqueues  atomic.Int32
	rejectAll bool
	gate      chan struct{}
}

func (q *conflictingQueue) Enqueue(ctx context.Context, trackID ids.TrackId, kind core.JobKind, delay time.Duration) error {
	if n := q.enqueues.Add(1); q.rejectAll || n > 1 {
		return core.ErrJobKindConflict
	}
	return errtest.Surface(q.memJobQueue.Enqueue(ctx, trackID, kind, delay))
}

func (q *conflictingQueue) Claim(ctx context.Context, lease time.Duration) (core.Job, error) {
	select {
	case <-q.gate:
		return errtest.SurfaceValue(q.memJobQueue.Claim(ctx, lease))
	default:
		return core.Job{}, core.ErrNoJobAvailable
	}
}

func (q *conflictingQueue) EnqueueAll(ctx context.Context, trackIDs []ids.TrackId, kind core.JobKind) (map[ids.TrackId]error, error) {
	refused := map[ids.TrackId]error{}
	for _, id := range trackIDs {
		if err := q.Enqueue(ctx, id, kind, 0); err != nil {
			refused[id] = err
		}
	}
	return refused, nil
}

type brokenBatchQueue struct{ *memJobQueue }

var errBatchDown = errors.New("queue unavailable")

func (brokenBatchQueue) EnqueueAll(context.Context, []ids.TrackId, core.JobKind) (map[ids.TrackId]error, error) {
	return nil, errBatchDown
}

func startedBatchScheduler(t *testing.T, opts ...any) *jobs.BackgroundAcquisitionScheduler {
	t.Helper()
	svc := newTestAcquirer(memory.NewLedger(), pipeline.NewSourceRegistry(&downloadtest.FakeAudioSearcher{}))
	return newTestScheduler(t, svc, opts...)
}

func TestBackgroundScheduler_ScheduleAll_RunsTheAcceptedTrackAndNamesTheOneInFlight(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		accepted, inFlight := unqueuedTrack(), unqueuedTrack()
		queue := &conflictingQueue{memJobQueue: newMemJobQueue(make(chan struct{}, 1)), gate: make(chan struct{})}
		scheduler := startedBatchScheduler(t, withTestQueue(queue), withTestPollInterval(5*time.Millisecond))
		defer scheduler.Shutdown(timingtest.CleanupContext(t))

		batch, err := scheduler.ScheduleAll(t.Context(), []core.UnqueuedTrack{accepted, inFlight})

		if err != nil || batch.Outcome != core.ScheduleAccepted || len(batch.Failed) != 0 || len(batch.Refused) != 1 || batch.Refused[inFlight.TrackID] != core.ScheduleJobInFlight {
			t.Errorf("ScheduleAll = %+v, %v, want only %s refused as in flight", batch, err, inFlight.TrackID)
		}
		if got := scheduler.Status(t.Context()).QueueDepth; got != 1 {
			t.Errorf("queue depth = %d, want the one accepted track", got)
		}
		close(queue.gate)
		awaitIdle(t, scheduler, time.Sleep)
	})
}

func TestBackgroundScheduler_ADeletedTrackIsAnOutcomeForEveryKindOfJobAndRunsNothing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		queue := memory.NewQueueOfAnyTrack(make(chan struct{}, 1), clock.Now)
		scheduler := startedBatchScheduler(t, withTestQueue(queue))
		defer scheduler.Shutdown(timingtest.CleanupContext(t))
		for kind, schedule := range map[core.JobKind]func(context.Context, ids.UserId, ids.TrackId) (core.ScheduleOutcome, error){
			core.JobKindAcquire: scheduler.Schedule,
			core.JobKindReplace: scheduler.ScheduleReplace,
			core.JobKindUpgrade: scheduler.ScheduleUpgrade,
		} {
			gone := unqueuedTrack()
			queue.DeleteTrack(gone.TrackID)

			if outcome, err := schedule(t.Context(), gone.UserID, gone.TrackID); err != nil || outcome != core.ScheduleTrackMissing {
				t.Errorf("%s of a deleted track = %v, %v, want ScheduleTrackMissing", kind, outcome, err)
			}
		}
		synctest.Wait()
		if got := scheduler.Status(t.Context()); got.QueueDepth != 0 || len(got.Recent) != 0 || got.Rejected != 0 {
			t.Errorf("status = %d queued, %d ended, %d rejected, want 0, 0 and 0: no job ran and nobody was refused", got.QueueDepth, len(got.Recent), got.Rejected)
		}
	})
}

func TestBackgroundScheduler_ScheduleAll_NamesTheDeletedTrackAndSchedulesTheRest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		gone, kept := unqueuedTrack(), unqueuedTrack()
		queue := memory.NewQueueOfAnyTrack(make(chan struct{}, 1), clock.Now)
		queue.DeleteTrack(gone.TrackID)
		scheduler := startedBatchScheduler(t, withTestQueue(queue))
		defer scheduler.Shutdown(timingtest.CleanupContext(t))

		batch, err := scheduler.ScheduleAll(t.Context(), []core.UnqueuedTrack{gone, kept})

		if err != nil || len(batch.Failed) != 0 || len(batch.Refused) != 1 || batch.Refused[gone.TrackID] != core.ScheduleTrackMissing {
			t.Errorf("ScheduleAll = %+v, %v, want only %s named, as missing", batch, err, gone.TrackID)
		}
		awaitIdle(t, scheduler, time.Sleep)
	})
}

type queueLosingOneTrack struct {
	*memJobQueue
	lost ids.TrackId
}

func (q queueLosingOneTrack) EnqueueAll(context.Context, []ids.TrackId, core.JobKind) (map[ids.TrackId]error, error) {
	return map[ids.TrackId]error{q.lost: errBatchDown}, nil
}

func TestBackgroundScheduler_ScheduleAll_NamesTheTrackWhoseOwnEnqueueFailedWithItsCause(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		accepted, lost := unqueuedTrack(), unqueuedTrack()
		scheduler := startedBatchScheduler(t, withTestQueue(queueLosingOneTrack{newMemJobQueue(make(chan struct{}, 1)), lost.TrackID}))
		defer scheduler.Shutdown(timingtest.CleanupContext(t))

		batch, err := scheduler.ScheduleAll(t.Context(), []core.UnqueuedTrack{accepted, lost})

		if err != nil || len(batch.Refused) != 0 || len(batch.Failed) != 1 || !errors.Is(batch.Failed[lost.TrackID], errBatchDown) {
			t.Errorf("ScheduleAll = %+v, %v, want only %s failed with the queue's error", batch, err, lost.TrackID)
		}
	})
}

func TestBackgroundScheduler_ScheduleAll_AFailedBatchRunsNoTrack(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		scheduler := startedBatchScheduler(t, withTestQueue(brokenBatchQueue{newMemJobQueue(make(chan struct{}, 1))}))
		defer scheduler.Shutdown(timingtest.CleanupContext(t))

		_, err := scheduler.ScheduleAll(t.Context(), []core.UnqueuedTrack{unqueuedTrack(), unqueuedTrack()})

		if !errors.Is(err, errBatchDown) {
			t.Errorf("ScheduleAll = %v, want the queue's error", err)
		}
		synctest.Wait()
		if got := scheduler.Status(t.Context()); got.InFlight != 0 || len(got.Recent) != 0 {
			t.Errorf("after a failed batch %d jobs run and %d ended, want none", got.InFlight, len(got.Recent))
		}
	})
}

func TestBackgroundScheduler_ScheduleAll_IsRefusedWhilePausedAndAfterShutdown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		scheduler := startedBatchScheduler(t)
		batch := []core.UnqueuedTrack{unqueuedTrack()}

		scheduler.Pause()
		if batch, err := scheduler.ScheduleAll(t.Context(), batch); err != nil || batch.Outcome != core.SchedulePaused {
			t.Errorf("ScheduleAll while paused = %v, %v, want SchedulePaused", batch.Outcome, err)
		}
		scheduler.Shutdown(timingtest.CleanupContext(t))
		if batch, err := scheduler.ScheduleAll(t.Context(), batch); err != nil || batch.Outcome != core.ScheduleShuttingDown {
			t.Errorf("ScheduleAll after shutdown = %v, %v, want ScheduleShuttingDown", batch.Outcome, err)
		}
	})
}

func TestBackgroundScheduler_Schedule_RejectedSecondRequestKeepsTheQueuedJobsCorrelationID(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ledger := &corrCapturingLedger{Ledger: memory.NewLedger()}
		svc := newTestAcquirer(ledger, pipeline.NewSourceRegistry(&downloadtest.FakeAudioSearcher{}))
		queue := &conflictingQueue{memJobQueue: newMemJobQueue(make(chan struct{}, 1)), gate: make(chan struct{})}
		scheduler := newTestScheduler(t, svc,
			withTestQueue(queue), withTestPollInterval(5*time.Millisecond))

		defer scheduler.Shutdown(timingtest.CleanupContext(t))

		userId := ids.NewUserId(ids.Real())
		trackId := ids.NewTrackId()
		first := logging.ContextWithCorrelationID(t.Context(), "corr-first")
		second := logging.ContextWithCorrelationID(t.Context(), "corr-second")
		if outcome, err := scheduler.Schedule(first, userId, trackId); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("first schedule: %v, %v", outcome, err)
		}
		if outcome, err := scheduler.Schedule(second, userId, trackId); err != nil || outcome != core.ScheduleJobInFlight {
			t.Fatalf("second schedule = %v, %v, want ScheduleJobInFlight", outcome, err)
		}
		close(queue.gate)
		awaitIdle(t, scheduler, time.Sleep)

		synctest.Wait()
		ledger.mu.Lock()
		defer ledger.mu.Unlock()
		if !ledger.seen {
			t.Fatal("the claimed job never reached the ledger")
		}
		if ledger.corrID != "corr-first" {
			t.Errorf("claimed job ran under correlation id %q, want %q", ledger.corrID, "corr-first")
		}
	})
}
