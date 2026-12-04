package wiring

import (
	"altune/go-api/internal/app/internal/shutdown"
	"context"
)

func (a *Module) shutdownComponents() shutdown.Components {
	return shutdown.Components{
		EventFeed:      shutdown.Of(a.eventFeed),
		Scheduler:      shutdown.Of(a.download.Scheduler()),
		Background:     func(context.Context) { a.jobs.Wait() },
		LeaderElection: shutdown.Of(a.jobs.Election()),
		DetachedTasks:  func(ctx context.Context) { a.background.Drain(ctx) },
	}
}

func (a *Module) runShutdownSequence(ctx context.Context) []shutdown.Outcome {
	return shutdown.Run(ctx, shutdown.Plan(a.shutdownComponents(), shutdown.Budgets{
		SchedulerSeconds:  a.cfg.AcquisitionDrainBudgetSeconds,
		BackgroundSeconds: a.cfg.BackgroundDrainBudgetSeconds,
		DetachedSeconds:   a.cfg.DetachedDrainBudgetSeconds,
	}))
}
