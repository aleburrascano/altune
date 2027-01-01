package shutdown

import (
	"altune/api/platform/leader"
	"altune/api/shared/background"
	"altune/api/shared/logging"
	"context"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	goredis "github.com/redis/go-redis/v9"
)

const (
	EventFeed      = "event feed"
	Scheduler      = "acquisition scheduler"
	Background     = "background tasks"
	LeaderElection = "leader election"
	DetachedTasks  = "detached request tasks"
)

const (
	ServerDrainTimeout   = 10 * time.Second
	backgroundDrainCap   = 15 * time.Second
	detachedDrainCap     = 10 * time.Second
	observerDrainTimeout = 2 * time.Second
	schedulerDrainCap    = 35 * time.Second
)

const leaderLockKeptMessage = "leadership intentionally NOT released: background drain timed out with " +
	"leader-only jobs still running; the advisory lock clears only when this " +
	"instance's DB session ends (process exit)"

type Status int

const (
	Completed Status = iota
	TimedOut
	Skipped
)

type Outcome struct {
	Component string
	Status    Status
	Budget    time.Duration
}

type Step struct {
	Component  string
	Timeout    time.Duration
	Stop       func(context.Context)
	requires   string
	blockedMsg string
	release    func(context.Context) Status
}

type Components struct {
	EventFeed      func(context.Context)
	Scheduler      func(context.Context)
	Background     func(context.Context)
	LeaderElection interface {
		Shutdown(ctx context.Context) leader.ShutdownResult
	}
	DetachedTasks func(context.Context)
}

type stopper interface {
	comparable
	Shutdown(ctx context.Context)
}

func Of[T stopper](component T) func(context.Context) {
	var absent T
	if component == absent {
		return nil
	}
	return component.Shutdown
}

type Budgets struct {
	SchedulerSeconds  int
	BackgroundSeconds int
	DetachedSeconds   int
}

func Plan(c Components, b Budgets) []Step {
	return []Step{
		{Component: EventFeed, Timeout: observerDrainTimeout, Stop: c.EventFeed},
		{Component: Scheduler, Timeout: cappedDrain(b.SchedulerSeconds, schedulerDrainCap), Stop: c.Scheduler},
		{Component: Background, Timeout: cappedDrain(b.BackgroundSeconds, backgroundDrainCap), Stop: c.Background},
		{Component: LeaderElection, Timeout: leader.ShutdownBudget, release: leaderRelease(c), requires: Background, blockedMsg: leaderLockKeptMessage},
		{Component: DetachedTasks, Timeout: cappedDrain(b.DetachedSeconds, detachedDrainCap), Stop: c.DetachedTasks},
	}
}

func leaderRelease(c Components) func(context.Context) Status {
	if c.LeaderElection == nil {
		return nil
	}
	return func(ctx context.Context) Status {
		switch c.LeaderElection.Shutdown(ctx) {
		case leader.LockKept:
			return Skipped
		case leader.LockReleased:
			return Completed
		}
		return Skipped
	}
}

func (s Step) stopWithStatus() func(context.Context) Status {
	switch {
	case s.release != nil:
		return s.release
	case s.Stop != nil:
		return func(ctx context.Context) Status {
			s.Stop(ctx)
			return Completed
		}
	}
	return nil
}

func cappedDrain(budgetSeconds int, limit time.Duration) time.Duration {
	if budgetSeconds <= 0 {
		return limit
	}
	return min(time.Duration(budgetSeconds)*time.Second, limit)
}

func Run(ctx context.Context, plan []Step) []Outcome {
	outcomes := make([]Outcome, 0, len(plan))
	completed := make(map[string]bool, len(plan))
	for _, step := range plan {
		o := runStep(ctx, step, completed)
		completed[o.Component] = o.Status == Completed
		outcomes = append(outcomes, o)
	}
	return outcomes
}

func runStep(ctx context.Context, step Step, completed map[string]bool) Outcome {
	if step.requires != "" && !completed[step.requires] {
		slog.ErrorContext(ctx, step.blockedMsg, "component", step.Component, "requires", step.requires)
		return Outcome{Component: step.Component, Status: Skipped, Budget: step.Timeout}
	}
	stop := step.stopWithStatus()
	if stop == nil {
		return Outcome{Component: step.Component, Status: Completed, Budget: step.Timeout}
	}
	return stopWithin(ctx, step.Component, step.Timeout, stop)
}

func stopWithin(parent context.Context, component string, timeout time.Duration, stop func(context.Context) Status) Outcome {
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	var status Status
	if background.WaitWithin(ctx, func() { status = stop(ctx) }) {
		return Outcome{Component: component, Status: status, Budget: timeout}
	}
	slog.WarnContext(ctx, "component shutdown exceeded its budget",
		"component", component, "timeout", timeout.String())
	return Outcome{Component: component, Status: TimedOut, Budget: timeout}
}

func unfinished(outcomes []Outcome) []string {
	var names []string
	for _, o := range outcomes {
		if o.Status != Completed {
			names = append(names, o.Component)
		}
	}
	return names
}

func leadershipRetained(outcomes []Outcome) bool {
	for _, o := range outcomes {
		if o.Component == LeaderElection && o.Status == Skipped {
			return true
		}
	}
	return false
}

func DrainServer(parent context.Context, server *http.Server, timeout time.Duration) {
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	err := server.Shutdown(ctx)
	if err == nil {
		return
	}
	slog.ErrorContext(ctx, "server shutdown error", logging.KeyError, err)
	if closeErr := server.Close(); closeErr != nil {
		slog.ErrorContext(ctx, "server close error", logging.KeyError, closeErr)
	}
}

type Datastores struct {
	Pool  *pgxpool.Pool
	Redis *goredis.Client
}

func CloseDatastores(ctx context.Context, outcomes []Outcome, ds Datastores) {
	if unstopped := unfinished(outcomes); len(unstopped) > 0 {
		slog.WarnContext(ctx, "closing DB/Redis while components are still shutting down",
			"components", strings.Join(unstopped, ", "))
	}
	switch {
	case leadershipRetained(outcomes):
		slog.ErrorContext(ctx, "leaving DB pool open so process exit releases the retained leader lock")
	case ds.Pool != nil:
		ds.Pool.Close()
	}
	closeRedis(ctx, ds.Redis)
}

func closeRedis(ctx context.Context, client *goredis.Client) {
	if client == nil {
		return
	}
	if err := client.Close(); err != nil {
		slog.ErrorContext(ctx, "redis client close error", logging.KeyError, err)
	}
}
