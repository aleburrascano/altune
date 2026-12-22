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
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
)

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

func (failingAcquirer) RefuseQueued(context.Context, core.AcquisitionJob) error { return nil }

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
	RefuseQueued(context.Context, core.AcquisitionJob) error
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

func (a *alwaysPanickingAcquirer) RefuseQueued(ctx context.Context, job core.AcquisitionJob) error {
	a.refusedCorrID.Store(logging.CorrelationIDFromContext(ctx).String())
	a.refused.Add(1)
	return nil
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
