package jobs_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/core"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/clock"
	"altune/api/shared/errtest"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"altune/api/shared/music"
	"context"
	"errors"
	"io"
	"log/slog"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

type ranTracks struct {
	mu  sync.Mutex
	ran []ids.TrackId
}

func (r *ranTracks) record(id ids.TrackId) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.ran = append(r.ran, id)
}

func (r *ranTracks) has(id ids.TrackId) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Contains(r.ran, id)
}

type recordingAcquirer struct{ ranTracks }

func (a *recordingAcquirer) Execute(_ context.Context, job core.AcquisitionJob) error {
	a.record(job.TrackID)
	return nil
}

func (a *recordingAcquirer) ExecuteReplace(context.Context, core.AcquisitionJob) error {
	return nil
}

func (a *recordingAcquirer) RefuseQueued(context.Context, core.AcquisitionJob) {}

func (r *ranTracks) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.ran)
}

type recordingUpgrader struct{ ranTracks }

func (u *recordingUpgrader) ExecuteUpgrade(_ context.Context, job core.AcquisitionJob) error {
	u.record(job.TrackID)
	return nil
}

type holdingAcquirer struct {
	ranTracks
	release chan struct{}
}

func (a *holdingAcquirer) Execute(_ context.Context, job core.AcquisitionJob) error {
	a.record(job.TrackID)
	<-a.release
	return nil
}

func (a *holdingAcquirer) ExecuteReplace(context.Context, core.AcquisitionJob) error {
	return nil
}

func (a *holdingAcquirer) RefuseQueued(context.Context, core.AcquisitionJob) {}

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

func TestScheduler_ASelectOutageOnTheFinalRunIsNotRetried(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: ids.NewUserId(ids.Real()), Title: "Blinding Lights", Artist: "The Weeknd", Album: "After Hours"})
		ledger := memory.NewLedger(track)
		throttled := &downloadtest.AnsweringSource{Source: "down", FindErr: &core.SourceUnavailableError{Source: "down", Err: errors.New("429")}}
		healthyButRejected := &downloadtest.AnsweringSource{Source: "healthy", Found: []core.AudioCandidate{downloadtest.Candidate(
			"https://example.com/cook",
			downloadtest.WithTitle("Cooking Tutorial Episode 47"),
			downloadtest.WithChannel("CookingChannel"),
			downloadtest.WithDuration(20),
		)}}
		svc := newTestAcquirer(ledger, pipeline.NewSourceRegistry(throttled, healthyButRejected))

		finalRun := pipeline.MaxAcquisitionAttempts

		outcome := oneJob{acquirer: svc, track: track, run: &finalRun}.outcome(t)

		if outcome.released {
			t.Errorf("outcome = %+v, want the final run settled, not retried", outcome)
		}
		if code, _ := music.SplitFailureReason(downloadtest.CommittedTrack(t, ledger, track.ID).FailureReason); code != music.FailureSourceUnavailable {
			t.Errorf("persisted failure code = %q, want source_unavailable", code)
		}
	})
}

type failingAcquirer struct{}

func (failingAcquirer) Execute(context.Context, core.AcquisitionJob) error {
	return errors.New("every source refused the track")
}

func (failingAcquirer) ExecuteReplace(context.Context, core.AcquisitionJob) error {
	return errors.New("every source refused the track")
}

func (failingAcquirer) RefuseQueued(context.Context, core.AcquisitionJob) {}

type panicOnMessage struct {
	slog.Handler
	message string
}

func (h panicOnMessage) Handle(ctx context.Context, r slog.Record) error {
	if r.Message == h.message {
		panic("log handler exploded on " + r.Message)
	}
	return errtest.Surface(h.Handler.Handle(ctx, r))
}

func TestScheduler_AJobWhoseCompletionPanicsAfterItIsRecordedIsRecordedOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		logging.UseHandler(t, panicOnMessage{Handler: slog.NewTextHandler(io.Discard, nil), message: "background acquisition failed"})
		queue := &firstOutcomeQueue{Queue: memory.NewQueueOfAnyTrack(make(chan struct{}, 1), clock.Now), outcome: make(chan jobOutcome, 1)}
		scheduler := newTestScheduler(t, failingAcquirer{}, withTestQueue(queue))
		defer scheduler.Shutdown(t.Context())
		trackID := ids.NewTrackId()

		if outcome, err := scheduler.Schedule(t.Context(), ids.NewUserId(ids.Real()), trackID); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("Schedule = %v, %v, want ScheduleAccepted", outcome, err)
		}
		<-queue.outcome

		var records []core.JobRecord
		for _, r := range scheduler.Status(t.Context()).Recent {
			if r.TrackID == trackID {
				records = append(records, r)
			}
		}
		if len(records) != 1 {
			t.Fatalf("recent records for the job = %+v, want exactly one", records)
		}
		if records[0].State != core.JobFailed || records[0].Reason == "panic" {
			t.Errorf("record = %s %q, want the job's own failure, not the log handler's panic", records[0].State, records[0].Reason)
		}
	})
}

type succeedingAcquirer struct{ failingAcquirer }

func (succeedingAcquirer) Execute(context.Context, core.AcquisitionJob) error { return nil }

type capturedLogs struct {
	mu      *sync.Mutex
	records *[]slog.Record
}

func (h capturedLogs) Enabled(context.Context, slog.Level) bool { return true }

func (h capturedLogs) Handle(_ context.Context, r slog.Record) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	*h.records = append(*h.records, r)
	return nil
}

func (h capturedLogs) WithAttrs([]slog.Attr) slog.Handler { return h }

func (h capturedLogs) WithGroup(string) slog.Handler { return h }

func logsOfOneJob(t *testing.T, acquirer interface {
	Execute(context.Context, core.AcquisitionJob) error
	ExecuteReplace(context.Context, core.AcquisitionJob) error
	RefuseQueued(context.Context, core.AcquisitionJob)
},
) []slog.Record {
	t.Helper()
	var records []slog.Record
	logging.UseHandler(t, capturedLogs{mu: &sync.Mutex{}, records: &records})
	queue := &firstOutcomeQueue{Queue: memory.NewQueueOfAnyTrack(make(chan struct{}, 1), clock.Now), outcome: make(chan jobOutcome, 1)}
	scheduler := newTestScheduler(t, acquirer, withTestQueue(queue))
	if outcome, err := scheduler.Schedule(t.Context(), ids.NewUserId(ids.Real()), ids.NewTrackId()); err != nil || outcome != core.ScheduleAccepted {
		t.Fatalf("Schedule = %v, %v, want ScheduleAccepted", outcome, err)
	}
	<-queue.outcome
	scheduler.Shutdown(t.Context())
	return records
}

func TestScheduler_AFailedJobIsLoggedAsAnErrorWithItsReason(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var failed []slog.Record
		for _, r := range logsOfOneJob(t, failingAcquirer{}) {
			if r.Message == "background acquisition failed" {
				failed = append(failed, r)
			}
		}

		if len(failed) != 1 || failed[0].Level != slog.LevelError {
			t.Fatalf("failure records = %+v, want exactly one at error level", failed)
		}
		reason := ""
		failed[0].Attrs(func(a slog.Attr) bool {
			if a.Key == "error" {
				reason = a.Value.String()
			}
			return true
		})
		if reason != "every source refused the track" {
			t.Errorf("logged error = %q, want the job's failure reason", reason)
		}
	})
}

func TestScheduler_ASucceededJobLogsNoCompletionRecord(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for _, r := range logsOfOneJob(t, succeedingAcquirer{}) {
			if r.Message == "" || r.Message == "background acquisition failed" || r.Message == "background acquisition will retry" {
				t.Errorf("record %q at %v, want no completion record for a job that succeeded", r.Message, r.Level)
			}
		}
	})
}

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

type queueCall struct {
	corrID      string
	hasDeadline bool
	live        bool
}

func callOf(ctx context.Context) queueCall {
	_, hasDeadline := ctx.Deadline()
	return queueCall{corrID: logging.CorrelationIDFromContext(ctx).String(), hasDeadline: hasDeadline, live: ctx.Err() == nil}
}

type callRecordingQueue struct {
	*memory.Queue
	mu         sync.Mutex
	settles    []queueCall
	heartbeats []queueCall
	releases   []queueCall
	releasedCh chan queueCall
	settledCh  chan queueCall
	beatCh     chan queueCall
}

func signal(ch chan queueCall, call queueCall) {
	select {
	case ch <- call:
	default:
	}
}

func (q *callRecordingQueue) Release(ctx context.Context, trackID ids.TrackId, claimNumber core.ClaimNumber, delay time.Duration) error {
	call := callOf(ctx)
	q.mu.Lock()
	q.releases = append(q.releases, call)
	q.mu.Unlock()
	signal(q.releasedCh, call)
	return errtest.Surface(q.Queue.Release(ctx, trackID, claimNumber, delay))
}

func (q *callRecordingQueue) released() []queueCall {
	q.mu.Lock()
	defer q.mu.Unlock()
	return append([]queueCall(nil), q.releases...)
}

type alwaysPanickingAcquirer struct {
	runs          atomic.Int32
	refused       atomic.Int32
	refusedCorrID atomic.Value
}

func (a *alwaysPanickingAcquirer) Execute(context.Context, core.AcquisitionJob) error {
	a.runs.Add(1)
	panic("boom")
}

func (a *alwaysPanickingAcquirer) ExecuteReplace(ctx context.Context, job core.AcquisitionJob) error {
	return a.Execute(ctx, core.AcquisitionJob{UserID: job.UserID, TrackID: job.TrackID})
}

func (a *alwaysPanickingAcquirer) RefuseQueued(ctx context.Context, job core.AcquisitionJob) {
	a.refusedCorrID.Store(logging.CorrelationIDFromContext(ctx).String())
	a.refused.Add(1)
}

func TestScheduler_ATrackThatKeepsPanickingIsRefusedAndSettledWithinABudgetAtTheAttemptCap(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		queue := &callRecordingQueue{Queue: memory.NewQueueOfAnyTrack(make(chan struct{}, 1), clock.Now), settledCh: make(chan queueCall, 1)}
		acquirer := &alwaysPanickingAcquirer{}
		scheduler := newTestScheduler(t, acquirer, withTestQueue(queue))
		defer scheduler.Shutdown(t.Context())

		ctx := logging.ContextWithCorrelationID(t.Context(), "corr-panic-cap")
		if outcome, err := scheduler.Schedule(ctx, ids.NewUserId(ids.Real()), ids.NewTrackId()); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("Schedule = %v, %v, want ScheduleAccepted", outcome, err)
		}
		<-queue.settledCh

		settles, _ := queue.calls()
		want := queueCall{corrID: "corr-panic-cap", hasDeadline: true, live: true}
		if len(settles) != 1 || settles[0] != want {
			t.Fatalf("settle calls = %+v after %d runs, want exactly one %+v", settles, acquirer.runs.Load(), want)
		}
		if got := acquirer.refused.Load(); got != 1 {
			t.Errorf("track refused %d times, want once when the attempt cap is reached", got)
		}
		if got := acquirer.refusedCorrID.Load(); got != "corr-panic-cap" {
			t.Errorf("refusal ran under correlation id %v, want the job's corr-panic-cap", got)
		}
		if got, retries := acquirer.runs.Load(), len(queue.released()); int(got) != retries+1 {
			t.Errorf("%d runs and %d releases, want every run but the last released for another try", got, retries)
		}
	})
}

func TestScheduler_TheQueueReleaseOfARetryableJobCarriesTheCorrelationIDAndABudget(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		queue := &callRecordingQueue{Queue: memory.NewQueueOfAnyTrack(make(chan struct{}, 1), clock.Now), releasedCh: make(chan queueCall, 1)}
		scheduler := newTestScheduler(t, retryingAcquirer{}, withTestQueue(queue))
		defer scheduler.Shutdown(t.Context())
		ctx := logging.ContextWithCorrelationID(t.Context(), "corr-release")

		if outcome, err := scheduler.Schedule(ctx, ids.NewUserId(ids.Real()), ids.NewTrackId()); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("Schedule = %v, %v, want ScheduleAccepted", outcome, err)
		}

		got := <-queue.releasedCh
		want := queueCall{corrID: "corr-release", hasDeadline: true, live: true}
		if got != want {
			t.Fatalf("first release call = %+v, want %+v", got, want)
		}
	})
}

func (q *callRecordingQueue) Settle(ctx context.Context, trackID ids.TrackId, claimNumber core.ClaimNumber) error {
	call := callOf(ctx)
	q.mu.Lock()
	q.settles = append(q.settles, call)
	q.mu.Unlock()
	signal(q.settledCh, call)
	return errtest.Surface(q.Queue.Settle(ctx, trackID, claimNumber))
}

func (q *callRecordingQueue) Heartbeat(ctx context.Context, trackID ids.TrackId, claimNumber core.ClaimNumber, lease time.Duration) error {
	call := callOf(ctx)
	q.mu.Lock()
	q.heartbeats = append(q.heartbeats, call)
	q.mu.Unlock()
	signal(q.beatCh, call)
	return errtest.Surface(q.Queue.Heartbeat(ctx, trackID, claimNumber, lease))
}

func (q *callRecordingQueue) calls() (settles, heartbeats []queueCall) {
	q.mu.Lock()
	defer q.mu.Unlock()
	return append([]queueCall(nil), q.settles...), append([]queueCall(nil), q.heartbeats...)
}

func TestScheduler_TheQueueSettleCarriesTheCorrelationIDAndABudget(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		queue := &callRecordingQueue{Queue: memory.NewQueueOfAnyTrack(make(chan struct{}, 1), clock.Now), settledCh: make(chan queueCall, 1)}
		scheduler := newTestScheduler(t, &recordingAcquirer{}, withTestQueue(queue))
		defer scheduler.Shutdown(t.Context())
		ctx := logging.ContextWithCorrelationID(t.Context(), "corr-settle")

		if outcome, err := scheduler.Schedule(ctx, ids.NewUserId(ids.Real()), ids.NewTrackId()); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("Schedule = %v, %v, want ScheduleAccepted", outcome, err)
		}
		<-queue.settledCh

		settles, _ := queue.calls()
		want := queueCall{corrID: "corr-settle", hasDeadline: true, live: true}
		if len(settles) != 1 || settles[0] != want {
			t.Fatalf("settle calls = %+v, want one %+v: the call keeps the request's correlation id and has its own budget", settles, want)
		}
	})
}

func TestScheduler_TheHeartbeatCarriesTheCorrelationIDAndABudget(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		queue := &callRecordingQueue{Queue: memory.NewQueueOfAnyTrack(make(chan struct{}, 1), clock.Now), beatCh: make(chan queueCall, 8)}
		acquirer := &holdingAcquirer{release: make(chan struct{})}
		scheduler := newTestScheduler(t, acquirer,
			withTestQueue(queue), withTestHeartbeatInterval(time.Second))

		defer scheduler.Shutdown(t.Context())
		defer close(acquirer.release)
		ctx := logging.ContextWithCorrelationID(t.Context(), "corr-beat")

		if outcome, err := scheduler.Schedule(ctx, ids.NewUserId(ids.Real()), ids.NewTrackId()); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("Schedule = %v, %v, want ScheduleAccepted", outcome, err)
		}
		for range 3 {
			<-queue.beatCh
		}

		_, beats := queue.calls()
		want := queueCall{corrID: "corr-beat", hasDeadline: true, live: true}
		if len(beats) == 0 {
			t.Fatal("no heartbeat reached the queue")
		}
		for _, beat := range beats {
			if beat != want {
				t.Fatalf("heartbeat call = %+v, want %+v", beat, want)
			}
		}
	})
}

type correlationNotingAcquirer struct {
	mu       sync.Mutex
	corrIDs  []string
	retries  int
	finished chan struct{}
}

func (a *correlationNotingAcquirer) Execute(ctx context.Context, job core.AcquisitionJob) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.corrIDs = append(a.corrIDs, logging.CorrelationIDFromContext(ctx).String())
	if len(a.corrIDs) <= a.retries {
		return pipeline.ErrAcquisitionRetryable
	}
	close(a.finished)
	return nil
}

func (a *correlationNotingAcquirer) ExecuteReplace(ctx context.Context, job core.AcquisitionJob) error {
	return a.Execute(ctx, core.AcquisitionJob{UserID: job.UserID, TrackID: job.TrackID})
}

func (a *correlationNotingAcquirer) RefuseQueued(context.Context, core.AcquisitionJob) {}

func (a *correlationNotingAcquirer) seen() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return slices.Clone(a.corrIDs)
}

func TestScheduler_EveryRetryOfAJobRunsUnderTheRequestsCorrelationID(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		acquirer := &correlationNotingAcquirer{retries: 2, finished: make(chan struct{})}
		scheduler := newTestScheduler(t, acquirer)
		defer scheduler.Shutdown(t.Context())
		ctx := logging.ContextWithCorrelationID(t.Context(), "corr-retries")

		if outcome, err := scheduler.Schedule(ctx, ids.NewUserId(ids.Real()), ids.NewTrackId()); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("Schedule = %v, %v, want ScheduleAccepted", outcome, err)
		}
		<-acquirer.finished

		want := []string{"corr-retries", "corr-retries", "corr-retries"}
		if got := acquirer.seen(); !slices.Equal(got, want) {
			t.Fatalf("correlation ids seen by the runs = %q, want %q: a retry must stay tied to its request", got, want)
		}
	})
}
