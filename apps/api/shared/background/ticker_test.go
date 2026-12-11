package background_test

import (
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/clock/clocktest"
	"altune/api/shared/logging"
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestRunBudget(t *testing.T) {
	if got := background.RunBudget(0); got != 0 {
		t.Errorf("RunBudget(0) = %v, want 0", got)
	}
	if got := background.RunBudget(10 * time.Minute); got != 5*time.Minute {
		t.Errorf("RunBudget(10m) = %v, want 5m", got)
	}
	for _, interval := range []time.Duration{10 * time.Minute, 6 * time.Hour, 24 * time.Hour} {
		if got := background.RunBudget(interval); got <= 0 || got >= interval {
			t.Errorf("RunBudget(%v) = %v, want within (0, interval)", interval, got)
		}
	}
}

func TestEvery_PanickingRunIsOneFailureAndLoopKeepsTicking(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		var bg background.Tracker
		var jobs background.JobRegistry
		jc := jobs.Control("explode")
		var calls atomic.Int32
		clk := clocktest.NewManual(clock.Now())

		err := background.Every(ctx, &bg, time.Millisecond, clk.Ticker(), func() {
			background.RunJob(ctx, jc, clk.Func(), "explode", time.Second, func(context.Context) error {
				if calls.Add(1) == 1 {
					panic("boom")
				}
				return nil
			})
		})
		synctest.Wait()
		clk.Advance(time.Millisecond)
		synctest.Wait()
		cancel()
		bg.Wait()

		if err != nil {
			t.Fatalf("Every = %v, want nil", err)
		}
		if got := healthOf(t, &jobs, "explode").Failures; got != 1 {
			t.Errorf("failures = %d, want 1", got)
		}
		if calls.Load() != 2 {
			t.Errorf("loop ran %d times, want 2: once at start, once after the panic on the next tick", calls.Load())
		}
	})
}

func TestEvery_RefusesAMissingTicker(t *testing.T) {
	var bg background.Tracker
	var ran atomic.Bool

	err := background.Every(t.Context(), &bg, time.Second, nil, func() { ran.Store(true) })
	bg.Wait()

	if err == nil || !strings.Contains(err.Error(), "background.Every") || !strings.Contains(err.Error(), "a repeating job needs a ticker") {
		t.Errorf("Every(nil ticker) = %v, want the missing-ticker error naming Every", err)
	}
	if ran.Load() {
		t.Error("the job ran without a ticker")
	}
}

func TestEvery_RunsAtAFixedRateEvenWhenARunIsSlow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		var bg background.Tracker
		clk := clocktest.NewManual(clock.Now())
		var starts []time.Time

		err := background.Every(ctx, &bg, 10*time.Second, clk.Ticker(), func() {
			starts = append(starts, clk.Now())
			if len(starts) == 2 {
				clk.Advance(4 * time.Second)
			}
		})
		synctest.Wait()
		clk.Advance(10 * time.Second)
		synctest.Wait()
		clk.Advance(6 * time.Second)
		synctest.Wait()
		cancel()
		bg.Wait()

		if err != nil {
			t.Fatalf("Every = %v, want nil", err)
		}
		if len(starts) != 3 {
			t.Fatalf("runs = %d, want 3 (start, 10s, 20s)", len(starts))
		}
		if got := starts[2].Sub(starts[0]); got != 20*time.Second {
			t.Errorf("third run %v after the first, want 20s: a slow run must not push the schedule", got)
		}
	})
}

func TestRunJob_OverBudgetIsCanceledAndCounted(t *testing.T) {
	var jc background.JobControl
	var cause error
	background.RunJob(t.Context(), &jc, clock.Now, "wedged", 10*time.Millisecond, func(ctx context.Context) error {
		<-ctx.Done()
		cause = context.Cause(ctx)
		return ctx.Err()
	})

	if !errors.Is(cause, background.ErrRunBudgetExceeded) {
		t.Errorf("run canceled with cause %v, want ErrRunBudgetExceeded", cause)
	}
	if got := jc.ConsecutiveFailures(); got != 1 {
		t.Errorf("ConsecutiveFailures = %d, want 1", got)
	}
}

func TestRunJob_EveryRunMintsItsOwnCorrelationID(t *testing.T) {
	var jc background.JobControl
	var seen []string
	for range 2 {
		background.RunJob(t.Context(), &jc, clock.Now, "sweep", time.Second, func(ctx context.Context) error {
			seen = append(seen, logging.CorrelationIDFromContext(ctx).String())
			return nil
		})
	}

	if seen[0] == "" || seen[1] == "" {
		t.Fatalf("correlation ids inside two runs = %q, want an id in each", seen)
	}
	if seen[0] == seen[1] {
		t.Errorf("two runs share correlation id %q, want one per run", seen[0])
	}
}

func TestRunJob_ALogLineInsideARunCarriesTheRunsCorrelationID(t *testing.T) {
	ring := logging.CaptureRing(t, "info")
	var jc background.JobControl
	var inside string

	background.RunJob(t.Context(), &jc, clock.Now, "sweep", time.Second, func(ctx context.Context) error {
		inside = logging.CorrelationIDFromContext(ctx).String()
		slog.InfoContext(ctx, "sweep.step")
		return nil
	})

	var onLine any
	found := false
	for _, r := range ring.Snapshot() {
		if r.Message == "sweep.step" {
			found = true
			onLine = r.Attrs["corr_id"]
		}
	}
	if !found {
		t.Fatal("expected the sweep.step line to be captured")
	}
	if onLine != inside || inside == "" {
		t.Errorf("corr_id on the line = %v, want the run's %q", onLine, inside)
	}
}

func TestRunJob_RefusesAMissingClock(t *testing.T) {
	var jc background.JobControl
	var ran atomic.Bool

	defer func() {
		msg, _ := recover().(string)
		if !strings.Contains(msg, "background.RunJob") || ran.Load() {
			t.Errorf("panic = %q, ran = %v, want a refusal naming RunJob before the job runs", msg, ran.Load())
		}
	}()
	background.RunJob(t.Context(), &jc, nil, "x", time.Second, func(context.Context) error {
		ran.Store(true)
		return nil
	})
}

func TestRunJob_ParentCanceledIsNotAFailure(t *testing.T) {
	var jobs background.JobRegistry
	jc := jobs.Control("cut")
	parent, cancel := context.WithCancel(t.Context())
	background.RunJob(parent, jc, clock.Now, "cut", time.Minute, func(ctx context.Context) error {
		cancel()
		<-ctx.Done()
		return ctx.Err()
	})

	if got := jc.ConsecutiveFailures(); got != 0 {
		t.Errorf("ConsecutiveFailures = %d, want 0 for a run cut short by its parent", got)
	}
	if got := healthOf(t, &jobs, "cut").Failures; got != 0 {
		t.Errorf("Failures = %d, want 0", got)
	}
}

func TestEvery_JobDisabledBetweenTicksIsSkipped(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		var bg background.Tracker
		var jobs background.JobRegistry
		jc := jobs.Control("j")
		var runs atomic.Int32
		clk := clocktest.NewManual(clock.Now())

		err := background.Every(ctx, &bg, time.Millisecond, clk.Ticker(), func() {
			if jc.Admit() {
				runs.Add(1)
				jc.DisableIfEnabled()
			}
		})
		synctest.Wait()
		clk.Advance(time.Millisecond)
		synctest.Wait()
		clk.Advance(time.Millisecond)
		synctest.Wait()
		cancel()
		bg.Wait()

		if err != nil {
			t.Fatalf("Every = %v, want nil", err)
		}
		if got := runs.Load(); got != 1 {
			t.Errorf("runs = %d, want 1: later ticks must be skipped once disabled", got)
		}
		if got := healthOf(t, &jobs, "j").Skipped; got < 1 {
			t.Errorf("Skipped = %d, want at least 1", got)
		}
	})
}

func TestStartWhenLeader_AwaitFalseStartsNothing(t *testing.T) {
	var bg background.Tracker
	var started atomic.Int32
	background.StartWhenLeader(t.Context(), &bg, func(context.Context) bool { return false }, []background.NamedStart{
		{Name: "a", Start: func(context.Context) { started.Add(1) }},
		{Name: "b", Start: func(context.Context) { started.Add(1) }},
	})
	bg.Wait()

	if got := started.Load(); got != 0 {
		t.Errorf("started %d jobs, want 0", got)
	}
}

func TestStartWhenLeader_PanicInOneStartDoesNotStopTheNext(t *testing.T) {
	var bg background.Tracker
	var second atomic.Bool
	background.StartWhenLeader(t.Context(), &bg, func(context.Context) bool { return true }, []background.NamedStart{
		{Name: "panicky", Start: func(context.Context) { panic("boom") }},
		{Name: "survivor", Start: func(context.Context) { second.Store(true) }},
	})
	bg.Wait()

	if !second.Load() {
		t.Error("a panic in one start prevented the next from running")
	}
}

func healthOf(t *testing.T, jobs *background.JobRegistry, name string) background.JobHealth {
	t.Helper()
	for _, h := range jobs.Health() {
		if h.Name == name {
			return h
		}
	}
	t.Fatalf("no health reported for job %q", name)
	return background.JobHealth{}
}

func TestRunJob_PanicIsOneFailureLoggedWithTheJobAndItsContext(t *testing.T) {
	ring := captureDetachedLogs(t)
	var jc background.JobControl
	ctx := logging.ContextWithCorrelationID(t.Context(), "corr-job-5")

	background.RunJob(ctx, &jc, clock.Now, "explode", time.Second, func(context.Context) error { panic("boom") })

	if got := jc.ConsecutiveFailures(); got != 1 {
		t.Errorf("ConsecutiveFailures = %d, want 1", got)
	}
	rec := onlyRecord(t, ring, "background_job.panic")
	if rec.Attrs["job"] != "explode" || rec.Attrs["corr_id"] != "corr-job-5" {
		t.Errorf("record attrs job=%q corr_id=%q, want the job name and the caller's corr_id", rec.Attrs["job"], rec.Attrs["corr_id"])
	}
}

func TestRunJob_AFailedRunIsLoggedOnceWithTheJobAndTheError(t *testing.T) {
	ring := captureLogsAt(t, "info")
	var jc background.JobControl

	background.RunJob(t.Context(), &jc, clock.Now, "prune", time.Second, func(context.Context) error { return errors.New("prune events: disk full") })

	rec := onlyRecord(t, ring, "background job run failed")
	if rec.Attrs["job"] != "prune" || rec.Attrs["error"] != "prune events: disk full" {
		t.Errorf("record attrs job=%q error=%q, want the job name and the error", rec.Attrs["job"], rec.Attrs["error"])
	}
	if got := jc.ConsecutiveFailures(); got != 1 {
		t.Errorf("ConsecutiveFailures = %d, want 1", got)
	}
}

func TestRunJob_AFailureKeepsASecretOutOfTheLog(t *testing.T) {
	ring := captureLogsAt(t, "info")
	var jc background.JobControl

	background.RunJob(t.Context(), &jc, clock.Now, "sync", time.Second, func(context.Context) error {
		return errors.New("upstream sent Authorization: Bearer eyJhbGciOi.payload.sig rejected")
	})

	rec := onlyRecord(t, ring, "background job run failed")
	if strings.Contains(rec.Attrs["error"], "eyJhbGciOi") {
		t.Errorf("logged error %q carries the bearer token", rec.Attrs["error"])
	}
}

func TestRunJob_ASuccessfulRunLogsNoFailure(t *testing.T) {
	ring := captureLogsAt(t, "info")
	var jc background.JobControl

	background.RunJob(t.Context(), &jc, clock.Now, "prune", time.Second, func(context.Context) error { return nil })

	if n := len(ring.Snapshot()); n != 0 {
		t.Errorf("a clean run logged %d records, want 0", n)
	}
}

func TestRunJob_EveryLogInARunCarriesTheJobAndAFreshRunID(t *testing.T) {
	ring := captureLogsAt(t, "info")
	var jc background.JobControl
	run := func(msg string) {
		background.RunJob(t.Context(), &jc, clock.Now, "reconcile", time.Second, func(ctx context.Context) error {
			slog.InfoContext(ctx, msg)
			return nil
		})
	}

	run("first run line")
	run("second run line")

	first, second := onlyRecord(t, ring, "first run line"), onlyRecord(t, ring, "second run line")
	for _, rec := range []logging.CapturedRecord{first, second} {
		if rec.Attrs["job"] != "reconcile" || rec.Attrs["run_id"] == "" {
			t.Errorf("record %q attrs job=%q run_id=%q, want the job name and a run_id", rec.Message, rec.Attrs["job"], rec.Attrs["run_id"])
		}
	}
	if first.Attrs["run_id"] == second.Attrs["run_id"] {
		t.Errorf("both runs logged run_id %q, want a fresh id per run", first.Attrs["run_id"])
	}
}

func TestRunJob_TheBudgetWarningCarriesTheSameRunIDAsTheRunsOwnLogs(t *testing.T) {
	ring := captureLogsAt(t, "info")
	var jc background.JobControl

	background.RunJob(t.Context(), &jc, clock.Now, "wedged", 10*time.Millisecond, func(ctx context.Context) error {
		slog.InfoContext(ctx, "run started")
		<-ctx.Done()
		return ctx.Err()
	})

	started := onlyRecord(t, ring, "run started")
	warned := onlyRecord(t, ring, "background job run exceeded its budget; canceled")
	if started.Attrs["run_id"] == "" || started.Attrs["run_id"] != warned.Attrs["run_id"] {
		t.Errorf("run_id on the run's log %q and on the budget warning %q, want the same non-empty id", started.Attrs["run_id"], warned.Attrs["run_id"])
	}
}

func TestRunJob_RecordsTheOutcomeAtTheGivenClocksTime(t *testing.T) {
	at := time.Date(2031, 4, 5, 6, 7, 8, 0, time.UTC)
	clk := clocktest.NewManual(at)
	var jobs background.JobRegistry

	background.RunJob(t.Context(), jobs.Control("ok"), clk.Func(), "ok", time.Minute, func(context.Context) error { return nil })
	background.RunJob(t.Context(), jobs.Control("bad"), clk.Func(), "bad", time.Minute, func(context.Context) error { return errors.New("boom") })

	if got := healthOf(t, &jobs, "ok").LastSuccess; !got.Equal(at) {
		t.Errorf("LastSuccess = %v, want %v", got, at)
	}
	if got := healthOf(t, &jobs, "bad").LastFailure; !got.Equal(at) {
		t.Errorf("LastFailure = %v, want %v", got, at)
	}
}
