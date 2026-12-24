package wiring

import (
	"altune/api/app/internal/shutdown"
	"altune/api/download"
	"altune/api/shared/logging"
	"context"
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
	flusher := a.observeWiring.outcomeFlush
	if flusher == nil {
		return nil
	}
	return func(ctx context.Context) {
		if err := flusher.Flush(ctx); err != nil {
			slog.WarnContext(ctx, "final route outcome flush failed: the counts since the last flush are lost", logging.KeyError, err)
		}
	}
}
