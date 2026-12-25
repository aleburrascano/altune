package wiring

import (
	"altune/api/app/internal/shutdown"
	"altune/api/download"
	"altune/api/platform/requestmetrics"
	"altune/api/shared/logging"
	"context"
	"errors"
	"log/slog"
	"time"
)

const (
	routeOutcomeFlushStep    = "route outcome flush"
	routeOutcomeFlushTimeout = 3 * time.Second
)

type shutdownPlan struct {
	infra
	download      *download.Module
	observeWiring *observeWiring
}

func (a *shutdownPlan) shutdownComponents() shutdown.Components {
	return shutdown.Components{
		EventFeed:      shutdown.Of(a.observeWiring.eventFeed),
		Scheduler:      shutdown.Of(a.download),
		Background:     func(context.Context) { a.jobs.Wait() },
		LeaderElection: shutdown.Of(a.jobs.Election()),
		DetachedTasks:  func(ctx context.Context) { a.background.Drain(ctx) },
	}
}

func (a *shutdownPlan) runShutdownSequence(ctx context.Context) []shutdown.Outcome {
	plan := shutdown.Plan(a.shutdownComponents(), shutdown.Budgets{
		SchedulerSeconds:  a.cfg.AcquisitionDrainBudgetSeconds,
		BackgroundSeconds: a.cfg.BackgroundDrainBudgetSeconds,
		DetachedSeconds:   a.cfg.DetachedDrainBudgetSeconds,
	})
	plan = append(plan, shutdown.Step{Component: routeOutcomeFlushStep, Timeout: routeOutcomeFlushTimeout, Stop: a.finalOutcomeFlush()})
	return shutdown.Run(ctx, plan)
}

func (a *shutdownPlan) finalOutcomeFlush() func(context.Context) {
	flush := a.observeWiring.outcomeFlush
	if flush == nil {
		return nil
	}
	return func(ctx context.Context) {
		err := flush(ctx)
		switch {
		case err == nil:
		case errors.Is(err, requestmetrics.ErrOutcomesNotWritten):
			slog.WarnContext(ctx, "final route outcome flush wrote none of its rows, and no flush comes after it, so they are lost", logging.KeyError, err)
		case errors.Is(err, requestmetrics.ErrOutcomesDropped):
			slog.WarnContext(ctx, "final route outcome flush wrote its rows, but the ledger had dropped the older hours the error names", logging.KeyError, err)
		default:
			slog.WarnContext(ctx, "final route outcome flush failed", logging.KeyError, err)
		}
	}
}
