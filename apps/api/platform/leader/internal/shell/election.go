package shell

import (
	"altune/api/platform/leader/internal/core"
	"altune/api/platform/leader/internal/ports"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/logging"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

const (
	shutdownReleaseBudget = 5 * time.Second

	shutdownLoopBudget = 2 * time.Second
)

type Election struct {
	locks     ports.LockStore
	key       core.LockKey
	interval  core.Interval
	now       clock.Func
	newTimer  clock.TimerFunc
	newTicker clock.TickerFunc
	timeout   clock.TimeoutFunc
	logger    *slog.Logger

	mu       sync.RWMutex
	standing standing

	counters electionCounters

	lifecycle sync.Mutex
	stopped   bool
	loopDone  chan struct{}
	runner    background.Background
}

type standing struct {
	leadership core.Leadership
	session    ports.LockSession
	term       *term
	termRuns   chan struct{}
}

type Deps struct {
	Locks     ports.LockStore
	Key       core.LockKey
	Interval  time.Duration
	Now       clock.Func
	NewTimer  clock.TimerFunc
	NewTicker clock.TickerFunc
	Timeout   clock.TimeoutFunc
	Logger    *slog.Logger
}

func NewElection(d Deps) (*Election, error) {
	if d.Locks == nil {
		return nil, core.ErrLocksRequired
	}
	if d.Interval <= 0 {
		return nil, fmt.Errorf("%w (got %v)", core.ErrIntervalTooLow, d.Interval)
	}
	interval, ok := core.NewInterval(d.Interval)
	if !ok {
		return nil, fmt.Errorf("%w (got %v)", core.ErrIntervalTooHigh, d.Interval)
	}
	if d.Now == nil {
		return nil, core.ErrClockRequired
	}
	if d.NewTimer == nil {
		return nil, core.ErrTimerRequired
	}
	if d.NewTicker == nil {
		return nil, core.ErrTickerRequired
	}
	if d.Timeout == nil {
		return nil, core.ErrTimeoutRequired
	}
	if d.Logger == nil {
		return nil, core.ErrLoggerRequired
	}
	return &Election{
		locks:     d.Locks,
		key:       d.Key,
		interval:  interval,
		now:       d.Now,
		newTimer:  d.NewTimer,
		newTicker: d.NewTicker,
		timeout:   d.Timeout,
		logger:    d.Logger,
		standing:  standing{termRuns: make(chan struct{})},
	}, nil
}

func (e *Election) Counters() core.Counters {
	return e.counters.read()
}

func (e *Election) LeaderContext(parent context.Context) (ctx context.Context, release context.CancelFunc, ok bool) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	if e.standing.term == nil {
		return refused(parent)
	}
	return e.standing.term.issue(parent)
}

func (e *Election) Await(ctx context.Context) bool {
	e.mu.RLock()
	termRuns := e.standing.termRuns
	e.mu.RUnlock()
	select {
	case <-termRuns:
		return true
	case <-ctx.Done():
		return false
	}
}

func (e *Election) Start(ctx context.Context) {
	e.lifecycle.Lock()
	defer e.lifecycle.Unlock()
	if e.stopped || e.loopDone != nil {
		return
	}
	done := make(chan struct{})
	e.loopDone = done
	e.runner.Spawn(ctx, func(loopCtx context.Context) {
		defer close(done)
		e.loop(loopCtx)
	})
}

func (e *Election) loop(ctx context.Context) {
	e.tick(ctx)
	ticks, stop := e.newTicker(e.interval.Duration())
	defer stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticks:
			e.tick(ctx)
		}
	}
}

func (e *Election) tick(ctx context.Context) {
	if e.holding() {
		e.verify(ctx)
		return
	}
	e.acquire(ctx)
}

func (e *Election) holding() bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.standing.leadership.Holding()
}

func (e *Election) operationContext(base context.Context) (context.Context, context.CancelFunc) {
	return e.timeout(base, e.interval.Duration(), nil)
}

func (e *Election) acquire(base context.Context) {
	ctx, cancel := e.operationContext(base)
	defer cancel()
	e.counters.add(attempt)
	session, won := e.lockedSession(base, ctx)
	if !won {
		return
	}
	e.move(core.Won, session)
	e.counters.add(win)
	e.logger.InfoContext(ctx, "leader.lock_won", "key", e.key, "settle", e.interval.Settle().String())
}

func (e *Election) lockedSession(base, ctx context.Context) (ports.LockSession, bool) {
	session, err := e.locks.Acquire(ctx, e.key)
	if err != nil {
		e.reportAcquireError(base, "pool_acquire", err)
		return nil, false
	}
	switch won, err := session.TryLock(ctx); {
	case err != nil:
		e.reportAcquireError(base, "advisory_lock", err)
	case !won:
		e.counters.add(contention)
		e.logger.DebugContext(ctx, "leader.lock_contended", "key", e.key)
	default:
		return session, true
	}
	session.Release()
	return nil, false
}

func (e *Election) reportAcquireError(base context.Context, stage string, err error) {
	if base.Err() != nil {
		return
	}
	e.counters.add(acquireError)
	e.logger.WarnContext(base, "leader.acquire_failed", "key", e.key, "stage", stage, logging.KeyError, err)
}

type moved struct {
	began    bool
	detached ports.LockSession
}

func (e *Election) move(ev core.Event, won ports.LockSession) moved {
	e.mu.Lock()
	defer e.mu.Unlock()
	from, to := e.standing.leadership, core.Next(e.standing.leadership, ev, e.now(), e.interval)
	next := e.standing
	next.leadership = to
	var m moved
	if !from.Holding() && to.Holding() {
		next.session = won
	}
	if from.Phase() != core.Leading && to.Phase() == core.Leading {
		next.term = newTerm()
		close(next.termRuns)
		m.began = true
	}
	if from.Phase() == core.Leading && to.Phase() != core.Leading {
		next.term.end()
		next.term = nil
		next.termRuns = make(chan struct{})
		e.counters.add(termEnd)
	}
	if from.Holding() && !to.Holding() {
		m.detached = next.session
		next.session = nil
	}
	e.standing = next
	return m
}

func (e *Election) settle(ctx context.Context) {
	if !e.move(core.Verified, nil).began {
		return
	}
	e.logger.InfoContext(ctx, "leader.term_started", "key", e.key)
}

func (e *Election) verify(base context.Context) {
	e.mu.RLock()
	session := e.standing.session
	e.mu.RUnlock()
	ctx, cancel := e.operationContext(base)
	defer cancel()
	err := session.Ping(ctx)
	if err == nil {
		e.settle(base)
		return
	}
	if base.Err() != nil {
		return
	}
	e.logger.WarnContext(base, "leader.lost", "key", e.key, logging.KeyError, err)
	e.counters.add(holdLoss)
	e.release(base)
}

func (e *Election) release(base context.Context) {
	session := e.move(core.Lost, nil).detached
	if session == nil {
		return
	}
	ctx, cancel := e.operationContext(base)
	defer cancel()
	if err := session.Unlock(ctx); err != nil {
		err = errors.Join(err, session.Discard(ctx))
		e.logger.WarnContext(ctx, "leader.unlock_failed", "key", e.key, logging.KeyError, err)
		return
	}
	session.Release()
}

func (e *Election) Shutdown(ctx context.Context) {
	e.lifecycle.Lock()
	e.stopped = true
	loopDone := e.loopDone
	e.lifecycle.Unlock()
	e.cancelLoop(ctx)
	if !e.loopExited(loopDone, shutdownLoopBudget) {
		e.logger.WarnContext(ctx, "leader.release_skipped", "key", e.key, "waited", shutdownLoopBudget.String())
		return
	}
	releaseCtx, cancel := background.DetachWith(ctx, e.timeout, shutdownReleaseBudget)
	defer cancel()
	e.release(releaseCtx)
}

func (e *Election) cancelLoop(ctx context.Context) {
	noWait, cancel := context.WithCancel(ctx)
	cancel()
	e.runner.Shutdown(noWait)
}

func (e *Election) loopExited(loopDone <-chan struct{}, within time.Duration) bool {
	if loopDone == nil {
		return true
	}
	expired, stop := e.newTimer(within)
	defer stop()
	select {
	case <-loopDone:
		return true
	case <-expired:
		return false
	}
}
