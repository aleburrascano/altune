package jobs_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/evidence"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/adapters/sourcekey"
	"altune/api/download/internal/contracttest"
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/shell/jobs"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/clock/clocktest"
	"altune/api/shared/errtest"
	"altune/api/shared/events"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"altune/api/shared/music"
	"altune/api/shared/random/randomtest"
	"altune/api/shared/timingtest"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

type memJobQueue = memory.Queue

func newMemJobQueue(wake chan<- struct{}) *memJobQueue {
	return memory.NewQueueOfAnyTrack(wake, clock.Now)
}

type emptyLedger struct{ contracttest.Rules }

func (emptyLedger) Get(ctx context.Context, id ids.TrackId, userId ids.UserId) (*core.TrackSnapshot, error) {
	return errtest.SurfaceValue(memory.NewLedger().Get(ctx, id, userId))
}

func (emptyLedger) Requeue(context.Context, ids.TrackId) error {
	return nil
}

func (emptyLedger) AudioRefInUse(context.Context, core.AudioRef, ids.TrackId) (bool, error) {
	return false, nil
}

func (emptyLedger) Complete(context.Context, core.TrackClaim, core.Completion) error {
	return core.ErrTrackNotFound
}

func (emptyLedger) Fail(context.Context, core.TrackClaim, string) error {
	return core.ErrTrackNotFound
}

func (emptyLedger) RevertAt(context.Context, core.TrackSnapshot) error {
	return core.ErrTrackNotFound
}

func TestBackgroundScheduler_Schedule(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ledger := memory.NewLedger()
		searcher := &downloadtest.FakeAudioSearcher{}
		store := memory.NewAudioStore()

		svc := newTestAcquirer(ledger, pipeline.NewSourceRegistry(searcher), storingIn(store))
		scheduler := newTestScheduler(t, svc, withTestWorkers(2))
		defer scheduler.Shutdown(timingtest.CleanupContext(t))

		userId := ids.NewUserId(ids.Real())
		trackId := ids.NewTrackId()

		mustSchedule(t)(scheduler.Schedule(t.Context(), userId, trackId))

		awaitIdle(t, scheduler, time.Sleep)
		if inFlight := scheduler.Status(t.Context()).InFlight; inFlight != 0 {
			t.Errorf("in flight = %d after the job completed, want 0", inFlight)
		}
	})
}

func TestBackgroundScheduler_ScheduleMultiple_RespectsSemaphore(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ledger := memory.NewLedger()
		searcher := &downloadtest.FakeAudioSearcher{}
		store := memory.NewAudioStore()

		svc := newTestAcquirer(ledger, pipeline.NewSourceRegistry(searcher), storingIn(store))
		scheduler := newTestScheduler(t, svc)
		defer scheduler.Shutdown(timingtest.CleanupContext(t))

		userId := ids.NewUserId(ids.Real())

		var completedCount atomic.Int32
		const numSchedules = 3

		for i := 0; i < numSchedules; i++ {
			trackId := ids.NewTrackId()
			mustSchedule(t)(scheduler.Schedule(t.Context(), userId, trackId))
		}

		awaitIdle(t, scheduler, time.Sleep)
		_ = completedCount.Load()

		if inFlight := scheduler.Status(t.Context()).InFlight; inFlight != 0 {
			t.Errorf("in flight = %d after every job completed, want 0", inFlight)
		}
	})
}

func TestBackgroundScheduler_ShutdownMidSearch_ReleasesTheJobForAnotherWorker(t *testing.T) {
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
}

func TestBackgroundScheduler_ShutdownMidSearch_ReleasesTheReplaceJobForAnotherWorker(t *testing.T) {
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
}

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

const (
	racingSchedulers     = 8
	shutdownRaceAttempts = 300
)

func TestBackgroundScheduler_ScheduleRacingShutdown_NeverLosesAnAcceptedJob(t *testing.T) {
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

const jobSettleTimeout = 2 * time.Second

type startedAcquirer struct {
	started chan struct{}
	release chan struct{}
	once    sync.Once
	calls   atomic.Int32
}

func (a *startedAcquirer) Execute(context.Context, core.AcquisitionJob) error {
	a.calls.Add(1)
	a.once.Do(func() { close(a.started) })
	<-a.release
	return nil
}

func (a *startedAcquirer) ExecuteReplace(ctx context.Context, job core.AcquisitionJob) error {
	return a.Execute(ctx, core.AcquisitionJob{UserID: job.UserID, TrackID: job.TrackID})
}

func (a *startedAcquirer) RefuseQueued(context.Context, core.AcquisitionJob) {}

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

func awaitSettledJob(t *testing.T, s *jobs.BackgroundAcquisitionScheduler, trackID string) core.JobRecord {
	t.Helper()
	synctest.Wait()
	job, settled := settledJob(t, s, trackID)
	if !settled {
		t.Fatalf("job %s is still waiting for a worker slot with every goroutine blocked, want settled", trackID)
	}
	return job
}

func settledJob(t *testing.T, s *jobs.BackgroundAcquisitionScheduler, trackID string) (core.JobRecord, bool) {
	t.Helper()
	recent := s.Status(t.Context()).Recent
	for _, job := range recent {
		if job.TrackID.String() == trackID {
			return job, true
		}
	}
	return core.JobRecord{}, false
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

func TestNewBackgroundAcquisitionScheduler_ReturnsNonNil(t *testing.T) {
	ledger := memory.NewLedger()
	searcher := &downloadtest.FakeAudioSearcher{}
	store := memory.NewAudioStore()
	svc := newTestAcquirer(ledger, pipeline.NewSourceRegistry(searcher), storingIn(store))

	scheduler := newTestScheduler(t, svc)
	t.Cleanup(func() {
		scheduler.Shutdown(timingtest.CleanupContext(t))
	})
	if scheduler == nil {
		t.Fatal("NewBackgroundAcquisitionScheduler returned nil")
	}
}

type stubAcquirer struct {
	mu  sync.Mutex
	ran []string
}

func (s *stubAcquirer) Execute(context.Context, core.AcquisitionJob) error {
	s.record("Execute")
	return nil
}

func (s *stubAcquirer) ExecuteReplace(context.Context, core.AcquisitionJob) error {
	s.record("ExecuteReplace")
	return nil
}

func (s *stubAcquirer) RefuseQueued(context.Context, core.AcquisitionJob) {}

func (s *stubAcquirer) record(entryPoint string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ran = append(s.ran, entryPoint)
}

func (s *stubAcquirer) entryPointsRun() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.ran...)
}

func TestBackgroundScheduler_RunsTheStubbedAcquirerEntryPoint(t *testing.T) {
	cases := map[string]struct {
		schedule func(*jobs.BackgroundAcquisitionScheduler, ids.UserId, ids.TrackId) (core.ScheduleOutcome, error)
		want     string
	}{
		"Schedule runs Execute": {
			schedule: func(s *jobs.BackgroundAcquisitionScheduler, userId ids.UserId, trackId ids.TrackId) (core.ScheduleOutcome, error) {
				return s.Schedule(t.Context(), userId, trackId)
			},
			want: "Execute",
		},
		"ScheduleReplace runs ExecuteReplace": {
			schedule: func(s *jobs.BackgroundAcquisitionScheduler, userId ids.UserId, trackId ids.TrackId) (core.ScheduleOutcome, error) {
				return s.ScheduleReplace(t.Context(), userId, trackId)
			},
			want: "ExecuteReplace",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				acq := &stubAcquirer{}
				scheduler := newTestScheduler(t, acq)
				defer scheduler.Shutdown(timingtest.CleanupContext(t))

				mustSchedule(t)(tc.schedule(scheduler, ids.NewUserId(ids.Real()), ids.NewTrackId()))
				awaitIdle(t, scheduler, time.Sleep)

				got := acq.entryPointsRun()
				if len(got) != 1 || got[0] != tc.want {
					t.Errorf("entry points run = %v, want [%s]", got, tc.want)
				}
			})
		})
	}
}

type burstLedger struct {
	emptyLedger
	started chan struct{}
	release chan struct{}
	once    sync.Once
	calls   atomic.Int32
}

func (r *burstLedger) enter() {
	r.calls.Add(1)
	r.once.Do(func() { close(r.started) })
	<-r.release
}

func (r *burstLedger) Get(ctx context.Context, id ids.TrackId, userId ids.UserId) (*core.TrackSnapshot, error) {
	r.enter()
	return r.emptyLedger.Get(ctx, id, userId)
}

func (r *burstLedger) Complete(ctx context.Context, claim core.TrackClaim, c core.Completion) error {
	r.enter()
	return r.emptyLedger.Complete(ctx, claim, c)
}

func (r *burstLedger) Fail(ctx context.Context, claim core.TrackClaim, reason string) error {
	r.enter()
	return r.emptyLedger.Fail(ctx, claim, reason)
}

func (r *burstLedger) RevertAt(ctx context.Context, track core.TrackSnapshot) error {
	r.enter()
	return r.emptyLedger.RevertAt(ctx, track)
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

type corrCapturingLedger struct {
	*memory.Ledger
	mu     sync.Mutex
	corrID string
	seen   bool
}

func (r *corrCapturingLedger) Get(ctx context.Context, id ids.TrackId, userId ids.UserId) (*core.TrackSnapshot, error) {
	r.mu.Lock()
	r.corrID = logging.CorrelationIDFromContext(ctx).String()
	r.seen = true
	r.mu.Unlock()
	return errtest.SurfaceValue(r.Ledger.Get(ctx, id, userId))
}

func TestBackgroundScheduler_ThreadsCorrelationIDIntoJobContext(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ledger := &corrCapturingLedger{Ledger: memory.NewLedger()}
		svc := newTestAcquirer(ledger, pipeline.NewSourceRegistry(&downloadtest.FakeAudioSearcher{}))
		scheduler := newTestScheduler(t, svc)
		defer scheduler.Shutdown(timingtest.CleanupContext(t))

		const wantCorrID = "corr-xyz-345"
		ctx := logging.ContextWithCorrelationID(t.Context(), wantCorrID)
		mustSchedule(t)(scheduler.Schedule(ctx, ids.NewUserId(ids.Real()), ids.NewTrackId()))

		awaitIdle(t, scheduler, time.Sleep)

		ledger.mu.Lock()
		defer ledger.mu.Unlock()
		if !ledger.seen {
			t.Fatal("acquisition service was never invoked by the scheduled job")
		}
		if ledger.corrID != wantCorrID {
			t.Fatalf("job context lost the request correlation id: got %q, want %q", ledger.corrID, wantCorrID)
		}
	})
}

func TestBackgroundScheduler_DispatchesToTheMatchingServiceEntryPoint(t *testing.T) {
	cases := []struct {
		name       string
		wantSearch bool
	}{
		{
			name:       "Schedule runs Execute",
			wantSearch: false,
		},
		{
			name:       "ScheduleReplace runs ExecuteReplace",
			wantSearch: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				userId := ids.NewUserId(ids.Real())
				ledger := memory.NewLedger()
				track := readyBlindingLights(userId, "u/a/b/c.mp3")
				ledger.Seed(track)
				store := storeHolding(t, "u/a/b/c.mp3")
				searcher := &downloadtest.FakeAudioSearcher{}
				svc := newTestAcquirer(ledger, pipeline.NewSourceRegistry(searcher), storingIn(store))
				scheduler := newTestScheduler(t, svc)
				defer scheduler.Shutdown(timingtest.CleanupContext(t))
				switch {
				case tc.wantSearch:
					mustSchedule(t)(scheduler.ScheduleReplace(t.Context(), userId, track.ID))
				default:
					mustSchedule(t)(scheduler.Schedule(t.Context(), userId, track.ID))
				}
				awaitIdle(t, scheduler, time.Sleep)

				if searcher.Searched != tc.wantSearch {
					t.Errorf("search called = %v, want %v", searcher.Searched, tc.wantSearch)
				}
			})
		})
	}
}

type blockingLedger struct {
	emptyLedger
	started     chan struct{}
	startedOnce sync.Once
	release     chan struct{}
	calls       atomic.Int32
}

func (r *blockingLedger) enter() {
	r.calls.Add(1)
	r.startedOnce.Do(func() { close(r.started) })
	<-r.release
}

func (r *blockingLedger) Get(ctx context.Context, id ids.TrackId, userId ids.UserId) (*core.TrackSnapshot, error) {
	r.enter()
	return r.emptyLedger.Get(ctx, id, userId)
}

func (r *blockingLedger) Complete(ctx context.Context, claim core.TrackClaim, c core.Completion) error {
	r.enter()
	return r.emptyLedger.Complete(ctx, claim, c)
}

func (r *blockingLedger) Fail(ctx context.Context, claim core.TrackClaim, reason string) error {
	r.enter()
	return r.emptyLedger.Fail(ctx, claim, reason)
}

func (r *blockingLedger) RevertAt(ctx context.Context, track core.TrackSnapshot) error {
	r.enter()
	return r.emptyLedger.RevertAt(ctx, track)
}

func TestBackgroundScheduler_Schedule_DedupsConcurrentRun_ButReplaysAfterSettle(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ledger := &blockingLedger{started: make(chan struct{}), release: make(chan struct{})}
		svc := newTestAcquirer(ledger, pipeline.NewSourceRegistry(&downloadtest.FakeAudioSearcher{}))
		scheduler := newTestScheduler(t, svc, withTestWorkers(4))
		defer scheduler.Shutdown(timingtest.CleanupContext(t))

		userId := ids.NewUserId(ids.Real())
		trackId := ids.NewTrackId()

		mustSchedule(t)(scheduler.Schedule(t.Context(), userId, trackId))
		<-ledger.started
		_, _ = scheduler.Schedule(t.Context(), userId, trackId)

		if got := ledger.calls.Load(); got != 1 {
			t.Fatalf("GetByID calls while the first run is still in flight = %d, want 1 (no concurrent second run)", got)
		}

		close(ledger.release)

		synctest.Wait()
		awaitIdle(t, scheduler, time.Sleep)

		if got := ledger.calls.Load(); got != 2 {
			t.Errorf("GetByID calls = %d, want 2 (the deduped request replays once the first run settles)", got)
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

func TestBackgroundScheduler_Schedule_RecoversFromPanic(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		svc := newTestAcquirer(&panicLedger{}, pipeline.NewSourceRegistry(&downloadtest.FakeAudioSearcher{}))
		scheduler := newTestScheduler(t, svc)
		defer scheduler.Shutdown(timingtest.CleanupContext(t))

		mustSchedule(t)(scheduler.Schedule(t.Context(), ids.NewUserId(ids.Real()), ids.NewTrackId()))
		awaitIdle(t, scheduler, time.Sleep)
	})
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

func (a *panickingAcquirer) RefuseQueued(context.Context, core.AcquisitionJob) {
	a.refused.Add(1)
}

type scriptedClaimQueue struct {
	*memJobQueue
	job      core.Job
	claimed  atomic.Bool
	released atomic.Int32
	settled  atomic.Int32
	mu       sync.Mutex
	delays   []time.Duration
	outcome  chan struct{}
}

func newScriptedClaimQueue(job core.Job) *scriptedClaimQueue {
	return &scriptedClaimQueue{memJobQueue: newMemJobQueue(make(chan struct{}, 1)), job: job, outcome: make(chan struct{}, 4)}
}

func (q *scriptedClaimQueue) Claim(ctx context.Context, lease time.Duration) (core.Job, error) {
	if q.job.Kind != core.JobKindUpgrade && q.claimed.CompareAndSwap(false, true) {
		return q.job, nil
	}
	return errtest.SurfaceValue(q.memJobQueue.Claim(ctx, lease))
}

func (q *scriptedClaimQueue) ClaimUpgrade(ctx context.Context, lease time.Duration) (core.Job, error) {
	if q.job.Kind == core.JobKindUpgrade && q.claimed.CompareAndSwap(false, true) {
		return q.job, nil
	}
	return errtest.SurfaceValue(q.memJobQueue.ClaimUpgrade(ctx, lease))
}

func (q *scriptedClaimQueue) Heartbeat(context.Context, ids.TrackId, core.ClaimNumber, time.Duration) error {
	return nil
}

func (q *scriptedClaimQueue) VerifyLease(context.Context, ids.TrackId, core.ClaimNumber) error {
	return nil
}

func (q *scriptedClaimQueue) Release(_ context.Context, _ ids.TrackId, _ core.ClaimNumber, delay time.Duration) error {
	q.mu.Lock()
	q.delays = append(q.delays, delay)
	q.mu.Unlock()
	q.released.Add(1)
	q.outcome <- struct{}{}
	return nil
}

func (q *scriptedClaimQueue) Settle(context.Context, ids.TrackId, core.ClaimNumber) error {
	q.settled.Add(1)
	q.outcome <- struct{}{}
	return nil
}

func (q *scriptedClaimQueue) releaseDelays() []time.Duration {
	q.mu.Lock()
	defer q.mu.Unlock()
	return append([]time.Duration(nil), q.delays...)
}

func (q *scriptedClaimQueue) awaitLeaving(t *testing.T) {
	t.Helper()
	select {
	case <-q.outcome:
	case <-timingtest.After(jobSettleTimeout):
		t.Fatal("the claimed job neither left the queue nor was released")
	}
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

func TestBackgroundScheduler_Schedule_PanickingJobAtTheAttemptCapFailsTheTrack(t *testing.T) {
	acq := &panickingAcquirer{}
	job := core.Job{TrackID: ids.NewTrackId(), UserID: ids.NewUserId(ids.Real()), Run: pipeline.MaxAcquisitionAttempts}

	panicOnClaim(t, acq, job)

	if got := acq.refused.Load(); got != 1 {
		t.Errorf("track failed %d times, want 1", got)
	}
}

func TestBackgroundScheduler_Schedule_PanickingJobWithOldClaimsButFreshRunIsRetried(t *testing.T) {
	acq := &panickingAcquirer{}
	job := core.Job{TrackID: ids.NewTrackId(), UserID: ids.NewUserId(ids.Real()), ClaimNumber: core.ClaimNumber(pipeline.MaxAcquisitionAttempts + 4), Run: 1}

	panicOnClaim(t, acq, job)

	if got := acq.refused.Load(); got != 0 {
		t.Errorf("track failed %d times, want 0 (first panic of a fresh run keeps its budget)", got)
	}
}

func TestBackgroundScheduler_Schedule_PanickingJobAtTheRunCapFailsTheTrack(t *testing.T) {
	acq := &panickingAcquirer{}
	job := core.Job{TrackID: ids.NewTrackId(), UserID: ids.NewUserId(ids.Real()), ClaimNumber: core.ClaimNumber(pipeline.MaxAcquisitionAttempts + 4), Run: pipeline.MaxAcquisitionAttempts}

	panicOnClaim(t, acq, job)

	if got := acq.refused.Load(); got != 1 {
		t.Errorf("track failed %d times, want 1", got)
	}
}

func TestBackgroundScheduler_OnePrincipalCannotStarveAnother(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ledger := &burstLedger{started: make(chan struct{}), release: make(chan struct{})}
		svc := newTestAcquirer(ledger, pipeline.NewSourceRegistry(&downloadtest.FakeAudioSearcher{}))
		scheduler := newTestScheduler(t, svc)
		defer scheduler.Shutdown(timingtest.CleanupContext(t))

		userA := ids.NewUserId(ids.Real())
		userB := ids.NewUserId(ids.Real())

		const flood = 10
		for i := 0; i < flood; i++ {
			if outcome, err := scheduler.Schedule(t.Context(), userA, ids.NewTrackId()); err != nil || outcome != core.ScheduleAccepted {
				t.Fatalf("user A schedule #%d = %v, %v, want ScheduleAccepted (the queue is unbounded)", i+1, outcome, err)
			}
		}

		<-ledger.started

		if outcome, err := scheduler.Schedule(t.Context(), userB, ids.NewTrackId()); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("user B schedule while A floods = %v, %v, want ScheduleAccepted (A must not starve B)", outcome, err)
		}

		close(ledger.release)
		awaitIdle(t, scheduler, time.Sleep)
	})
}

func TestBackgroundScheduler_RuntimeKillSwitchTogglesAdmission(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		acq := &startedAcquirer{started: make(chan struct{}), release: make(chan struct{})}
		scheduler := newTestScheduler(t, acq, withTestPollInterval(10*time.Millisecond))
		t.Cleanup(func() { scheduler.Shutdown(timingtest.CleanupContext(t)) })

		user := ids.NewUserId(ids.Real())

		toggled := killSwitchRun{scheduler: scheduler, acquirer: acq, user: user}
		toggled.runOneJobWhileEnabled(t)
		awaitIdle(t, scheduler, time.Sleep)
		scheduler.Pause()
		paused := toggled.requireAdmissionRefused(t)
		scheduler.Resume()
		toggled.requireAdmissionRestored(t, paused)
	})
}

type killSwitchRun struct {
	scheduler *jobs.BackgroundAcquisitionScheduler
	acquirer  *startedAcquirer
	user      ids.UserId
}

func (k killSwitchRun) runOneJobWhileEnabled(t *testing.T) {
	t.Helper()
	if outcome, err := k.scheduler.Schedule(t.Context(), k.user, ids.NewTrackId()); err != nil || outcome != core.ScheduleAccepted {
		t.Fatalf("schedule while enabled = %v, %v, want ScheduleAccepted", outcome, err)
	}
	<-k.acquirer.started
	if k.scheduler.Status(t.Context()).Paused {
		t.Fatal("Status().Paused = true before any Pause, want false")
	}
	close(k.acquirer.release)
}

func (k killSwitchRun) requireAdmissionRefused(t *testing.T) ids.TrackId {
	t.Helper()
	if !k.scheduler.Status(t.Context()).Paused {
		t.Fatal("Status().Paused = false after Pause, want true")
	}
	paused := ids.NewTrackId()
	if outcome, err := k.scheduler.Schedule(t.Context(), k.user, paused); err != nil || outcome != core.SchedulePaused {
		t.Fatalf("schedule while paused = %v, %v, want SchedulePaused", outcome, err)
	}
	if outcome, err := k.scheduler.ScheduleReplace(t.Context(), k.user, ids.NewTrackId()); err != nil || outcome != core.SchedulePaused {
		t.Fatalf("replace while paused = %v, %v, want SchedulePaused", outcome, err)
	}

	synctest.Wait()
	if _, settled := settledJob(t, k.scheduler, paused.String()); settled {
		t.Fatal("refused job settled while paused, want it never admitted")
	}
	if got := k.acquirer.calls.Load(); got != 1 {
		t.Fatalf("acquirer executions while paused = %d, want 1 (only the earlier, already-finished job)", got)
	}
	return paused
}

func (k killSwitchRun) requireAdmissionRestored(t *testing.T, track ids.TrackId) {
	t.Helper()
	if k.scheduler.Status(t.Context()).Paused {
		t.Fatal("Status().Paused = true after Resume, want false")
	}
	if outcome, err := k.scheduler.Schedule(t.Context(), k.user, track); err != nil || outcome != core.ScheduleAccepted {
		t.Fatalf("schedule after Resume = %v, %v, want ScheduleAccepted", outcome, err)
	}
	settled := awaitSettledJob(t, k.scheduler, track.String())
	if settled.State != core.JobSucceeded {
		t.Errorf("resumed job state = %q, want %q (kill switch must be reversible)", settled.State, core.JobSucceeded)
	}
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
		ledger := &burstLedger{started: make(chan struct{}), release: make(chan struct{})}
		svc := newTestAcquirer(ledger, pipeline.NewSourceRegistry(&downloadtest.FakeAudioSearcher{}))
		scheduler := newTestScheduler(t, svc, withTestPollInterval(10*time.Millisecond))
		defer scheduler.Shutdown(timingtest.CleanupContext(t))

		user := ids.NewUserId(ids.Real())
		running := ids.NewTrackId()
		if outcome, err := scheduler.Schedule(t.Context(), user, running); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("schedule = %v, %v, want ScheduleAccepted", outcome, err)
		}
		<-ledger.started

		scheduler.Pause()
		queued := ids.NewTrackId()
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

func readyBlindingLights(userId ids.UserId, audioRef core.AudioRef) memory.LedgerTrack {
	track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Blinding Lights", Artist: "The Weeknd", Album: "After Hours"})
	downloadtest.MakeReady(&track, audioRef)
	sourceURL := "https://www.youtube.com/watch?v=currentAAAA"
	track.AudioSourceURL = &sourceURL
	return track
}

func storeHolding(t *testing.T, audioRef core.AudioRef) *memory.AudioStore {
	t.Helper()
	original := filepath.Join(t.TempDir(), "original.mp3")
	if err := os.WriteFile(original, []byte("original bytes"), 0o600); err != nil {
		t.Fatalf("write the original audio: %v", err)
	}
	store := memory.NewAudioStore()
	if err := store.Store(t.Context(), original, audioRef); err != nil {
		t.Fatalf("store the original audio: %v", err)
	}
	return store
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

type blockingAcquirer struct {
	release chan struct{}
	calls   atomic.Int32
}

func (a *blockingAcquirer) Execute(context.Context, core.AcquisitionJob) error {
	a.calls.Add(1)
	<-a.release
	return nil
}

func (a *blockingAcquirer) ExecuteReplace(ctx context.Context, job core.AcquisitionJob) error {
	return a.Execute(ctx, core.AcquisitionJob{UserID: job.UserID, TrackID: job.TrackID})
}

func (a *blockingAcquirer) RefuseQueued(context.Context, core.AcquisitionJob) {}

func TestBackgroundScheduler_PrincipalDefault_AdmitsOneUserUpToGlobalDepth(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const concurrency = 2
		acq := &blockingAcquirer{release: make(chan struct{})}
		scheduler := newTestScheduler(t, acq, withTestWorkers(concurrency))
		defer scheduler.Shutdown(timingtest.CleanupContext(t))
		defer func() {
			close(acq.release)
			awaitIdle(t, scheduler, time.Sleep)
		}()

		userId := ids.NewUserId(ids.Real())
		const burst = concurrency*4 + 5
		for i := 0; i < burst; i++ {
			if outcome, err := scheduler.Schedule(t.Context(), userId, ids.NewTrackId()); err != nil || outcome != core.ScheduleAccepted {
				t.Fatalf("schedule %d of %d for one user = %v, %v, want ScheduleAccepted (the queue is unbounded)", i+1, burst, outcome, err)
			}
		}
	})
}

type holdOneLibraryTracks struct {
	*memory.Ledger
	hold     ids.TrackId
	holding  chan struct{}
	release  chan struct{}
	holdOnce sync.Once
}

func (r *holdOneLibraryTracks) Get(ctx context.Context, id ids.TrackId, userId ids.UserId) (*core.TrackSnapshot, error) {
	if id == r.hold {
		r.holdOnce.Do(func() { close(r.holding) })
		<-r.release
	}
	return errtest.SurfaceValue(r.Ledger.Get(ctx, id, userId))
}

func newPendingTrack(t *testing.T, userId ids.UserId, ledger *memory.Ledger) memory.LedgerTrack {
	t.Helper()
	track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Song", Artist: "Artist", Album: "Album"})
	ledger.Seed(track)
	return track
}

func claimableTracks(t *testing.T, q *memJobQueue) map[string]struct{} {
	t.Helper()
	tracks := make(map[string]struct{})
	for {
		job, err := q.Claim(t.Context(), time.Minute)
		if err != nil {
			return tracks
		}
		tracks[job.TrackID.String()] = struct{}{}
	}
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

func TestBackgroundScheduler_InflightDedupIsNotARefusal(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ledger := &blockingLedger{started: make(chan struct{}), release: make(chan struct{})}
		svc := newTestAcquirer(ledger, pipeline.NewSourceRegistry(&downloadtest.FakeAudioSearcher{}))
		scheduler := newTestScheduler(t, svc)
		defer scheduler.Shutdown(timingtest.CleanupContext(t))
		userId, trackId := ids.NewUserId(ids.Real()), ids.NewTrackId()

		if outcome, err := scheduler.Schedule(t.Context(), userId, trackId); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("first Schedule = %v, %v, want ScheduleAccepted", outcome, err)
		}
		<-ledger.started
		if outcome, err := scheduler.Schedule(t.Context(), userId, trackId); err != nil || outcome != core.ScheduleAccepted {
			t.Errorf("duplicate Schedule while in flight = %v, %v, want ScheduleAccepted (a job is already running)", outcome, err)
		}
		close(ledger.release)
		awaitIdle(t, scheduler, time.Sleep)
	})
}

func TestBackgroundScheduler_AfterShutdownRefuses(t *testing.T) {
	svc := newTestAcquirer(&countingLedger{}, pipeline.NewSourceRegistry(&downloadtest.FakeAudioSearcher{}))
	scheduler := newTestScheduler(t, svc)
	scheduler.Shutdown(timingtest.CleanupContext(t))

	if outcome, err := scheduler.Schedule(t.Context(), ids.NewUserId(ids.Real()), ids.NewTrackId()); err != nil || outcome != core.ScheduleShuttingDown {
		t.Errorf("Schedule after shutdown = %v, %v, want ScheduleShuttingDown", outcome, err)
	}
}

type outcomeAcquirer struct{ err error }

func (a outcomeAcquirer) Execute(context.Context, core.AcquisitionJob) error { return a.err }

func (a outcomeAcquirer) ExecuteReplace(context.Context, core.AcquisitionJob) error {
	return a.err
}

func (outcomeAcquirer) RefuseQueued(context.Context, core.AcquisitionJob) {}

func finishOneJob(t *testing.T, s *jobs.BackgroundAcquisitionScheduler, sleep func(time.Duration)) {
	t.Helper()
	if outcome, err := s.Schedule(t.Context(), ids.NewUserId(ids.Real()), ids.NewTrackId()); err != nil || outcome != core.ScheduleAccepted {
		t.Fatalf("schedule: %v, %v", outcome, err)
	}
	awaitIdle(t, s, sleep)
}

func newOutcomeScheduler(t *testing.T, err error) *jobs.BackgroundAcquisitionScheduler {
	t.Helper()
	s := newTestScheduler(t, outcomeAcquirer{err: err})
	t.Cleanup(func() { s.Shutdown(timingtest.CleanupContext(t)) })
	return s
}

func TestAcquisitionStatus_Counts(t *testing.T) {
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

func TestAcquisitionStatus_RecentBounded(t *testing.T) {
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

func awaitOutcome(t *testing.T, calls chan core.AcquisitionOutcome) core.AcquisitionOutcome {
	t.Helper()
	select {
	case o := <-calls:
		return o
	case <-timingtest.After(jobSettleTimeout):
		t.Fatal("outcome recorder never received a Record call")
		return core.AcquisitionOutcome{}
	}
}

func assertExactlyOneOutcome(t *testing.T, calls chan core.AcquisitionOutcome) core.AcquisitionOutcome {
	t.Helper()
	first := awaitOutcome(t, calls)
	synctest.Wait()
	select {
	case extra := <-calls:
		t.Fatalf("recorder received a second Record call %+v, want exactly one", extra)
	default:
	}
	return first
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
	svc := newTestAcquirer(memory.NewLedger(), pipeline.NewSourceRegistry(&downloadtest.FakeAudioSearcher{}))
	scheduler := newTestScheduler(t, svc, withTestOutcomes(recorder))
	defer scheduler.Shutdown(timingtest.CleanupContext(t))
	trackId := ids.NewTrackId()

	if outcome, err := scheduler.Schedule(t.Context(), ids.NewUserId(ids.Real()), trackId); err != nil || outcome != core.ScheduleAccepted {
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
	awaitIdle(t, scheduler, sleep)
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
	svc := newTestAcquirer(memory.NewLedger(), pipeline.NewSourceRegistry(&downloadtest.FakeAudioSearcher{}))
	scheduler := newTestScheduler(t, svc, withTestOutcomes(recorder))
	defer scheduler.Shutdown(timingtest.CleanupContext(t))
	trackId := ids.NewTrackId()

	if outcome, err := scheduler.Schedule(t.Context(), ids.NewUserId(ids.Real()), trackId); err != nil || outcome != core.ScheduleAccepted {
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

func startVerifiedScheduler(t *testing.T, v core.Verification) {
	t.Helper()
	scheduler := newTestScheduler(t, outcomeAcquirer{}, withTestToolsPresent(v))
	t.Cleanup(func() { scheduler.Shutdown(timingtest.CleanupContext(t)) })
}

func TestNewBackgroundAcquisitionScheduler_LogsVerificationDegradedOrArmed(t *testing.T) {
	cases := []struct {
		name         string
		verification core.Verification
		wantLevel    string
		wantMsg      string
	}{
		{"not fully armed warns", core.Verification{Ffprobe: true}, "WARN", "acquisition.verification_degraded"},
		{"fully armed informs", core.Verification{Ffprobe: true, Ffmpeg: true, Fpcalc: true, Downloader: true}, "INFO", "acquisition.verification_armed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			logs := logging.CaptureJSON(t, slog.LevelDebug)

			startVerifiedScheduler(t, tc.verification)

			var record struct {
				Level string `json:"level"`
				Msg   string `json:"msg"`
			}
			if err := json.Unmarshal([]byte(logs.String()), &record); err != nil {
				t.Fatalf("expected exactly one JSON log line, got %q: %v", logs.String(), err)
			}
			if record.Level != tc.wantLevel || record.Msg != tc.wantMsg {
				t.Errorf("log = %s %s, want %s %s", record.Level, record.Msg, tc.wantLevel, tc.wantMsg)
			}
		})
	}
}

func TestNewBackgroundAcquisitionScheduler_TheDegradedLogNamesEachTool(t *testing.T) {
	logs := logging.CaptureJSON(t, slog.LevelDebug)

	startVerifiedScheduler(t, core.Verification{Downloader: true})

	var record map[string]any
	if err := json.Unmarshal([]byte(logs.String()), &record); err != nil {
		t.Fatalf("expected exactly one JSON log line, got %q: %v", logs.String(), err)
	}
	for tool, want := range map[string]bool{"ffprobe": false, "ffmpeg": false, "fpcalc": false, "yt_dlp": true} {
		if record[tool] != want {
			t.Errorf("%s = %v, want %v", tool, record[tool], want)
		}
	}
}

func TestNewBackgroundAcquisitionScheduler_NamesFingerprintLookupsUnverified(t *testing.T) {
	logs := logging.CaptureJSON(t, slog.LevelDebug)

	startVerifiedScheduler(t, core.Verification{Ffprobe: true, Ffmpeg: true, Fpcalc: true, Downloader: true})

	var record struct {
		FingerprintLookup string `json:"fingerprint_lookup"`
	}
	if err := json.Unmarshal([]byte(logs.String()), &record); err != nil {
		t.Fatalf("expected exactly one JSON log line, got %q: %v", logs.String(), err)
	}
	if !strings.Contains(record.FingerprintLookup, "unverified") {
		t.Errorf("fingerprint_lookup = %q, want it to say unverified", record.FingerprintLookup)
	}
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
		awaitIdle(t, scheduler, time.Sleep)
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

func TestBackgroundScheduler_RecordedFailureReason_KeepsTheCookiePathOut(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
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
		outcome := assertExactlyOneOutcome(t, recorder.Calls())
		awaitIdle(t, scheduler, time.Sleep)

		if outcome.Outcome != core.JobFailed {
			t.Fatalf("outcome = %q, want %q", outcome.Outcome, core.JobFailed)
		}
		if strings.Contains(outcome.Reason, cookieJarPath) {
			t.Errorf("recorded reason = %q, still names the cookie file %q", outcome.Reason, cookieJarPath)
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

type ctxCapturingAcquirer struct {
	started chan struct{}
	release chan struct{}
	once    sync.Once
	ctx     atomic.Value
}

func (a *ctxCapturingAcquirer) Execute(ctx context.Context, job core.AcquisitionJob) error {
	a.ctx.Store(ctx)
	a.once.Do(func() { close(a.started) })
	select {
	case <-a.release:
	case <-ctx.Done():
	}
	return ctx.Err()
}

func (a *ctxCapturingAcquirer) ExecuteReplace(ctx context.Context, job core.AcquisitionJob) error {
	return a.Execute(ctx, core.AcquisitionJob{UserID: job.UserID, TrackID: job.TrackID})
}

func (a *ctxCapturingAcquirer) RefuseQueued(context.Context, core.AcquisitionJob) {}

type flakyHeartbeatQueue struct {
	*memJobQueue
	heartbeatErr error
}

func (q *flakyHeartbeatQueue) Heartbeat(context.Context, ids.TrackId, core.ClaimNumber, time.Duration) error {
	return q.heartbeatErr
}

func TestBackgroundScheduler_HeartbeatFailuresOutlastingTheLease_CancelsTheJob(t *testing.T) {
	acq := &ctxCapturingAcquirer{started: make(chan struct{}), release: make(chan struct{})}
	wake := make(chan struct{}, 1)
	queue := &flakyHeartbeatQueue{memJobQueue: newMemJobQueue(wake), heartbeatErr: errors.New("db blip")}
	scheduler := newTestScheduler(t, acq,
		withTestQueue(queue),
		withTestHeartbeatInterval(5*time.Millisecond),
		withTestLeaseDuration(20*time.Millisecond))

	t.Cleanup(func() {
		close(acq.release)
		scheduler.Shutdown(timingtest.CleanupContext(t))
	})

	if outcome, err := scheduler.Schedule(t.Context(), ids.NewUserId(ids.Real()), ids.NewTrackId()); err != nil || outcome != core.ScheduleAccepted {
		t.Fatalf("schedule: %v, %v", outcome, err)
	}
	<-acq.started

	jobCtx, ok := acq.ctx.Load().(context.Context)
	if !ok {
		t.Fatal("acquirer never observed a job context")
	}

	select {
	case <-jobCtx.Done():
	case <-timingtest.After(2 * time.Second):
		t.Fatal("job context was never cancelled once heartbeat errors outlasted the lease duration")
	}
}

type beatingQueue struct {
	*memJobQueue
	beats chan struct{}
}

func (q *beatingQueue) Heartbeat(context.Context, ids.TrackId, core.ClaimNumber, time.Duration) error {
	select {
	case q.beats <- struct{}{}:
	default:
	}
	return nil
}

func TestBackgroundScheduler_TheHeartbeatBeatsOnTheInjectedTicker(t *testing.T) {
	acq := &ctxCapturingAcquirer{started: make(chan struct{}), release: make(chan struct{})}
	queue := &beatingQueue{memJobQueue: newMemJobQueue(make(chan struct{}, 1)), beats: make(chan struct{}, 1)}
	manual := clocktest.NewManual(time.Unix(0, 0))
	useManualTicker := schedulerPortsOption(func(p *jobs.SchedulerPorts) { p.Ticker = manual.Ticker() })
	scheduler := newTestScheduler(t, acq,
		withTestQueue(queue),
		useManualTicker,
		withTestHeartbeatInterval(time.Hour))

	t.Cleanup(func() {
		close(acq.release)
		scheduler.Shutdown(timingtest.CleanupContext(t))
	})

	if outcome, err := scheduler.Schedule(t.Context(), ids.NewUserId(ids.Real()), ids.NewTrackId()); err != nil || outcome != core.ScheduleAccepted {
		t.Fatalf("schedule: %v, %v", outcome, err)
	}
	<-acq.started

	manual.BlockUntil(t, 1)
	manual.Advance(time.Hour)
	select {
	case <-queue.beats:
	case <-timingtest.After(5 * time.Second):
		t.Fatal("no heartbeat was sent after the injected ticker fired an hour-long interval")
	}
}

func TestAcquisitionStatus_ReportsVerifySkipsAndFingerprintVerification(t *testing.T) {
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

func (gatedAcquirer) RefuseQueued(context.Context, core.AcquisitionJob) {}

func TestSchedulerStatus_QueueDepthIsThePendingBacklogNotInFlight(t *testing.T) {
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
}

type failingDepthQueue struct{ *memJobQueue }

func (failingDepthQueue) PendingDepth(context.Context) (int, time.Duration, error) {
	return 0, 0, errors.New("db down")
}

func TestSchedulerStatus_QueueDepthKnownFalseWhenDepthReadFails(t *testing.T) {
	s := newTestScheduler(t, nil, withTestWorkers(2), withTestQueue(failingDepthQueue{newMemJobQueue(nil)}))
	t.Cleanup(func() { s.Shutdown(timingtest.CleanupContext(t)) })

	if got := s.Status(t.Context()); got.QueueDepthKnown {
		t.Errorf("QueueDepthKnown = true after a failed depth read, want false")
	}
}

func TestSchedulerStatus_QueueDepthKnownTrueWhenDepthReadSucceeds(t *testing.T) {
	queue := backlogQueue{memJobQueue: newMemJobQueue(nil)}
	s := newTestScheduler(t, nil, withTestWorkers(2), withTestQueue(queue))
	t.Cleanup(func() { s.Shutdown(timingtest.CleanupContext(t)) })

	if got := s.Status(t.Context()); !got.QueueDepthKnown {
		t.Errorf("QueueDepthKnown = false after a successful depth read, want true")
	}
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
		if got := scheduler.Status(t.Context()).Pending; got != 1 {
			t.Errorf("pending = %d, want the one accepted track", got)
		}
		close(queue.gate)
		awaitIdle(t, scheduler, time.Sleep)
	})
}

func TestBackgroundScheduler_ADeletedTrackIsAnOutcomeForEveryKindOfJobAndLeavesNothingPending(t *testing.T) {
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
		if got := scheduler.Status(t.Context()); got.Pending != 0 || got.Rejected != 0 {
			t.Errorf("status = %d pending, %d rejected, want 0 and 0: nobody was refused", got.Pending, got.Rejected)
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

func TestBackgroundScheduler_ScheduleAll_AFailedBatchLeavesNoTrackPending(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		scheduler := startedBatchScheduler(t, withTestQueue(brokenBatchQueue{newMemJobQueue(make(chan struct{}, 1))}))
		defer scheduler.Shutdown(timingtest.CleanupContext(t))

		_, err := scheduler.ScheduleAll(t.Context(), []core.UnqueuedTrack{unqueuedTrack(), unqueuedTrack()})

		if !errors.Is(err, errBatchDown) {
			t.Errorf("ScheduleAll = %v, want the queue's error", err)
		}
		if got := scheduler.Status(t.Context()).Pending; got != 0 {
			t.Errorf("pending = %d after a failed batch, want 0", got)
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
}

func awaitRecent(t *testing.T, s *jobs.BackgroundAcquisitionScheduler) []core.JobRecord {
	t.Helper()
	synctest.Wait()
	recent := s.Status(t.Context()).Recent
	if len(recent) == 0 {
		t.Fatal("the claimed job never finished")
	}
	return recent
}

func TestBackgroundScheduler_AClaimedJobRecordsItsQueueWait(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		job := core.Job{TrackID: ids.NewTrackId(), UserID: ids.NewUserId(ids.Real()), Waited: 3 * time.Second}
		queue := newScriptedClaimQueue(job)
		scheduler := newTestScheduler(t, outcomeAcquirer{},
			withTestQueue(queue), withTestPollInterval(time.Millisecond))

		defer scheduler.Shutdown(timingtest.CleanupContext(t))

		recent := awaitRecent(t, scheduler)

		if got := recent[0].StageMs["queue"]; got != 3000 {
			t.Errorf("queue stage = %dms, want 3000", got)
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
		awaitIdle(t, scheduler, time.Sleep)

		got := acq.entryPointsRun()
		want := []string{"Execute", "Execute", "ExecuteUpgrade"}
		if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
			t.Errorf("entry points run = %v, want %v: user adds first, the upgrade last", got, want)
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

type committingUpgrader struct {
	stubAcquirer
	step       *pipeline.UpdateTrackStep
	started    chan struct{}
	proceed    chan struct{}
	commitErr  chan error
	startedOne sync.Once
}

func (u *committingUpgrader) ExecuteUpgrade(ctx context.Context, job core.AcquisitionJob) error {
	u.startedOne.Do(func() { close(u.started) })
	<-u.proceed
	_, err := u.step.Execute(ctx, &pipeline.AcquisitionContext{Job: job, AudioRef: "upgraded.mp3"}, pipeline.AfterStore{Kept: downloadtest.Candidate("https://www.youtube.com/watch?v=upgradedAAA")})
	u.commitErr <- err
	return errtest.Surface(err)
}

func TestBackgroundScheduler_AnUpgradeTakenOverByAReplaceDuringItsDownloadNeverCommits(t *testing.T) {
	userId := ids.NewUserId(ids.Real())
	track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Song", Artist: "Artist", Album: "Album"})
	ledger := memory.NewLedger()
	ledger.Seed(track)
	acq := &committingUpgrader{
		step:      pipeline.NewUpdateTrackStep(pipeline.UpdateTrackDeps{Ledger: ledger, Evidence: evidence.NewCodec(), Now: clock.Now}, userId, track.ID),
		started:   make(chan struct{}),
		proceed:   make(chan struct{}),
		commitErr: make(chan error, 1),
	}
	scheduler := newTestScheduler(t, acq, withTestWorkers(2),
		withTestPollInterval(5*time.Millisecond),
		withTestUpgrades(acq, 1))

	t.Cleanup(func() { scheduler.Shutdown(timingtest.CleanupContext(t)) })
	ctx := t.Context()
	if outcome, err := scheduler.ScheduleUpgrade(ctx, userId, track.ID); err != nil || outcome != core.ScheduleAccepted {
		t.Fatalf("ScheduleUpgrade: %v, %v", outcome, err)
	}
	<-acq.started

	if outcome, err := scheduler.ScheduleReplace(ctx, userId, track.ID); err != nil || outcome != core.ScheduleAccepted {
		t.Fatalf("ScheduleReplace over a running upgrade: %v, %v", outcome, err)
	}
	close(acq.proceed)

	if commitErr := <-acq.commitErr; !errors.Is(commitErr, core.ErrLeaseLost) {
		t.Errorf("upgrade commit = %v, want ErrLeaseLost", commitErr)
	}
	if status := downloadtest.CommittedTrack(t, ledger, track.ID).Status; status != core.TrackPending {
		t.Errorf("track status = %v, want the upgrade to have written nothing", status)
	}
}

func TestBackgroundScheduler_APanickingReplaceAtTheRunCapIsSettled(t *testing.T) {
	job := core.Job{TrackID: ids.NewTrackId(), UserID: ids.NewUserId(ids.Real()), Kind: core.JobKindReplace, Run: pipeline.MaxAcquisitionAttempts}

	queue := panicOnClaim(t, &panickingAcquirer{}, job)

	if got := queue.released.Load(); got != 0 {
		t.Errorf("released %d times, want 0: a released replace stays claimable on a ready track", got)
	}
	if got := queue.settled.Load(); got != 1 {
		t.Errorf("settled %d times, want 1", got)
	}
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
				acq, queue := panickedJobOutcome(t, core.Job{Kind: kind, Run: run})

				if got := queue.releaseDelays(); len(got) != 0 {
					t.Errorf("released with %v, want no Release: a released job at the cap stays claimable", got)
				}
				if got := queue.settled.Load(); got != 1 {
					t.Errorf("settled %d times, want 1", got)
				}
				if got := acq.refused.Load(); got != 1 {
					t.Errorf("refused %d times, want 1", got)
				}
			})
		}
	}
}

func TestBackgroundScheduler_APanickedJobThatLostItsLeaseDoesNotFailTheTrack(t *testing.T) {
	userId := ids.NewUserId(ids.Real())
	track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Song", Artist: "Artist", Album: "Album"})
	track.ClaimNumber = 1000
	ledger := memory.NewLedger()
	ledger.Seed(track)
	svc := newTestAcquirer(ledger, pipeline.NewSourceRegistry(&downloadtest.FakeAudioSearcher{}))
	job := core.Job{TrackID: track.ID, UserID: userId, ClaimNumber: 1, Run: pipeline.MaxAcquisitionAttempts}

	panicOnClaim(t, svc, job)

	if got := downloadtest.CommittedTrack(t, ledger, track.ID).Status; got != core.TrackPending {
		t.Errorf("status = %v, want pending: the panicked job no longer holds the lease", got)
	}
	if got := downloadtest.CommittedTrack(t, ledger, track.ID).FailureReason; got != "" {
		t.Errorf("failure_reason = %q, want none", got)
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

func TestBackgroundScheduler_ALedgerRefusalForAStaleClaimRecordsCancelledNotFailed(t *testing.T) {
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
	ledger, track := claimedPendingTrack(t, 7)
	job := core.Job{TrackID: track.ID, UserID: track.UserId, ClaimNumber: 7, Run: pipeline.MaxAcquisitionAttempts}

	_, pub := panicThroughTheLedger(t, ledger, job)

	if got := downloadtest.CommittedTrack(t, ledger, track.ID).Status; got != core.TrackFailed {
		t.Errorf("status = %v, want failed: the job still holds the lease", got)
	}
	if got := pub.Count(events.TypeTrackAcquisitionFailed); got != 1 {
		t.Errorf("track_acquisition_failed publishes = %d, want 1", got)
	}
}

func TestBackgroundScheduler_APanickedJobOneClaimBehindDoesNotFailTheTrackOrAnnounceIt(t *testing.T) {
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
}

func TestBackgroundScheduler_APanickedJobBelowTheRunCapLeavesTheTrackPendingForItsRetry(t *testing.T) {
	ledger, track := claimedPendingTrack(t, 7)
	job := core.Job{TrackID: track.ID, UserID: track.UserId, ClaimNumber: 7, Run: pipeline.MaxAcquisitionAttempts - 1}

	queue, _ := panicThroughTheLedger(t, ledger, job)

	if got := downloadtest.CommittedTrack(t, ledger, track.ID).Status; got != core.TrackPending {
		t.Errorf("status = %v, want pending: below the cap the job is retried", got)
	}
	if got := queue.released.Load(); got != 1 {
		t.Errorf("released %d times, want 1", got)
	}
	if got := queue.settled.Load(); got != 0 {
		t.Errorf("settled %d times, want 0", got)
	}
}

func TestBackgroundScheduler_APanickedJobWithNoClaimNumberNeverFailsTheTrack(t *testing.T) {
	ledger, track := claimedPendingTrack(t, 1000)
	job := core.Job{TrackID: track.ID, UserID: track.UserId, ClaimNumber: 0, Run: pipeline.MaxAcquisitionAttempts}

	panicThroughTheLedger(t, ledger, job)

	if got := downloadtest.CommittedTrack(t, ledger, track.ID).Status; got != core.TrackPending {
		t.Errorf("status = %v, want pending: a claimed job without its number must not write past a newer claim", got)
	}
}

func TestBackgroundScheduler_APanickedJobAtTheRunCapSurvivesARefusalThatPanicsAndLeavesTheQueue(t *testing.T) {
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
	if got := queue.settled.Load(); got != 1 {
		t.Errorf("settled %d times, want 1: the job at the cap still leaves the queue", got)
	}
}

func TestBackgroundScheduler_APanickedReplaceOrUpgradeThatLostItsLeaseLeavesTheTrackPending(t *testing.T) {
	for _, kind := range []core.JobKind{core.JobKindReplace, core.JobKindUpgrade} {
		t.Run(string(kind), func(t *testing.T) {
			ledger, track := claimedPendingTrack(t, 1000)
			job := core.Job{TrackID: track.ID, UserID: track.UserId, Kind: kind, ClaimNumber: 1, Run: pipeline.MaxAcquisitionAttempts}

			panicThroughTheLedger(t, ledger, job)

			if got := downloadtest.CommittedTrack(t, ledger, track.ID).Status; got != core.TrackPending {
				t.Errorf("status = %v, want pending: the panicked %s job no longer holds the lease", got, kind)
			}
		})
	}
}

func TestBackgroundScheduler_APanickedUpgradeAtTheRunCapThatHoldsItsLeaseLeavesAReadyTrackReady(t *testing.T) {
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
}

func mustSchedule(t *testing.T) func(core.ScheduleOutcome, error) {
	t.Helper()
	return func(outcome core.ScheduleOutcome, err error) {
		t.Helper()
		if err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("schedule: %v, %v", outcome, err)
		}
	}
}

func awaitIdle(t *testing.T, s *jobs.BackgroundAcquisitionScheduler, advance func(time.Duration)) {
	t.Helper()
	const rounds = 120
	for range rounds {
		synctest.Wait()
		if s.Status(t.Context()).Pending == 0 {
			return
		}
		advance(time.Second)
	}
	t.Fatalf("scheduler still has %d pending jobs after %d simulated seconds, want idle", s.Status(t.Context()).Pending, rounds)
}

func TestNewBackgroundAcquisitionScheduler_RefusesAMissingClock(t *testing.T) {
	withoutClock := testSchedulerPorts()
	withoutClock.Now = nil

	_, err := jobs.NewBackgroundAcquisitionScheduler(t.Context(), outcomeAcquirer{}, withoutClock, jobs.SchedulerSettings{Workers: 1})

	if !errors.Is(err, pipeline.ErrMissingCollaborator) || !strings.Contains(err.Error(), "clock") {
		t.Errorf("error = %v, want ErrMissingCollaborator naming the clock", err)
	}
}

func TestNewBackgroundAcquisitionScheduler_RefusesSettingsWithoutAWorker(t *testing.T) {
	for _, workers := range []int{0, -1} {
		scheduler, err := jobs.NewBackgroundAcquisitionScheduler(t.Context(), outcomeAcquirer{}, testSchedulerPorts(), jobs.SchedulerSettings{Workers: workers})

		if scheduler != nil {
			scheduler.Shutdown(timingtest.CleanupContext(t))
		}
		if !errors.Is(err, jobs.ErrWorkersBelowOne) {
			t.Errorf("workers %d: error = %v, want ErrWorkersBelowOne", workers, err)
		}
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
}
