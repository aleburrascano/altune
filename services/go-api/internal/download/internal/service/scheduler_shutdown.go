package service

import (
	"altune/go-api/internal/shared/background"
	"context"
	"log/slog"
	"time"
)

type drainerDeps struct {
	Cancel      context.CancelFunc
	Gate        *admission
	Claimer     *claimer
	Finisher    *jobFinisher
	Runners     *background.Tracker
	DrainBudget time.Duration
}

type drainer struct {
	cancel   context.CancelFunc
	gate     *admission
	claimer  *claimer
	finisher *jobFinisher
	runners  *background.Tracker
	budget   time.Duration
}

func newDrainer(deps drainerDeps) *drainer {
	return &drainer{cancel: deps.Cancel, gate: deps.Gate, claimer: deps.Claimer, finisher: deps.Finisher, runners: deps.Runners, budget: deps.DrainBudget}
}

func (s *drainer) Shutdown(ctx context.Context) {
	s.gate.close()

	drained := s.drainWithinBudget(ctx)

	s.cancel()
	if !drained {
		drained = s.drainCancelledJobs(ctx)
	}

	s.waitRunners(ctx)
	if !drained {
		slog.WarnContext(ctx, "acquisition scheduler shutdown ended with jobs still in flight, skipping the outcome wait")
		return
	}
	s.waitOutcomes(ctx)
}

func (s *drainer) drainCancelledJobs(ctx context.Context) bool {
	if s.claimer.jobs.Drain(ctx) {
		return true
	}
	slog.WarnContext(ctx, "acquisition scheduler drain timed out waiting for cancelled jobs to release")
	return false
}

func (s *drainer) drainWithinBudget(ctx context.Context) bool {
	budget, cancel := context.WithTimeout(ctx, s.budget)
	defer cancel()
	if s.claimer.jobs.Drain(budget) {
		slog.InfoContext(ctx, "acquisition scheduler drained")
		return true
	}
	slog.WarnContext(ctx, "acquisition drain budget exceeded, cancelling in-flight jobs for release", "budget", s.budget.String())
	return false
}

func (s *drainer) waitRunners(ctx context.Context) {
	if !background.WaitWithin(ctx, s.runners.Wait) {
		slog.WarnContext(ctx, "acquisition scheduler shutdown context ended before every worker goroutine exited")
	}
}

func (s *drainer) waitOutcomes(ctx context.Context) {
	if !s.finisher.outcomeRecords.Drain(ctx) {
		slog.WarnContext(ctx, "acquisition scheduler shutdown context ended before every outcome was recorded")
	}
}
