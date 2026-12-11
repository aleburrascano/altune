package background

import (
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"altune/api/shared/redact"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

const runBudgetFraction = 2

const backgroundJobPanic = "background_job.panic"

var errTickerRequired = errors.New("a repeating job needs a ticker")

var ErrRunBudgetExceeded = errors.New("background job run exceeded its budget")

type NamedStart struct {
	Name  string
	Start func(context.Context)
}

func RunBudget(interval time.Duration) time.Duration {
	return interval / runBudgetFraction
}

func bindRun(ctx context.Context, name string) context.Context {
	ctx = logging.ContextWithCorrelationID(ctx, logging.CorrelationIDOrNew(ctx))
	return logging.ContextWithJobRun(ctx, name, ids.Real().String())
}

func RunJob(parent context.Context, control *JobControl, now clock.Func, name string, budget time.Duration, fn func(context.Context) error) {
	if now == nil {
		panic("background.RunJob: a nil clock")
	}
	jobCtx, cancel := context.WithTimeoutCause(parent, budget, ErrRunBudgetExceeded)
	defer cancel()
	jobCtx = bindRun(jobCtx, name)
	var err error
	panicked := SafeRun(jobCtx, backgroundJobPanic, func() { err = fn(jobCtx) }, logging.KeyJob, name)
	if panicked != nil {
		err = panicked
	}
	overBudget := err != nil && errors.Is(context.Cause(jobCtx), ErrRunBudgetExceeded)
	if overBudget {
		slog.WarnContext(jobCtx, "background job run exceeded its budget; canceled",
			logging.KeyJob, name, "budget", budget.String(), logging.KeyError, err)
	}
	if err != nil && !overBudget && parent.Err() != nil {
		slog.InfoContext(jobCtx, "background job run interrupted; not counted as a failure",
			logging.KeyJob, name, "cause", context.Cause(parent))
		return
	}
	if err != nil && !overBudget && panicked == nil {
		slog.WarnContext(jobCtx, "background job run failed", logging.KeyJob, name, logging.KeyError, redact.LogError(err))
	}
	control.Record(now(), err)
}

func Every(ctx context.Context, bg *Tracker, interval time.Duration, newTicker clock.TickerFunc, run func()) error {
	if newTicker == nil {
		return fmt.Errorf("background.Every: %w", errTickerRequired)
	}
	bg.Track(func() {
		run()
		ticks, stop := newTicker(interval)
		defer stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticks:
				run()
			}
		}
	})
	return nil
}

func StartWhenLeader(ctx context.Context, bg *Tracker, await func(context.Context) bool, starts []NamedStart) {
	bg.Track(func() {
		if !await(ctx) {
			return
		}
		for _, job := range starts {
			_ = SafeRun(ctx, backgroundJobPanic, func() { job.Start(ctx) }, logging.KeyJob, job.Name)
		}
	})
}
