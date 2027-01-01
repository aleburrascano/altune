package shell

import (
	"altune/api/platform/leader/internal/core"
	"altune/api/platform/leader/internal/ports"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/logging"
	"altune/api/shared/telemetry"
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"
)

const (
	shutdownReleaseBudget = 5 * time.Second

	shutdownLoopBudget = 2 * time.Second

	ShutdownBudget = shutdownLoopBudget + shutdownReleaseBudget
)

type Election struct {
	locks     ports.LockStore
	key       core.LockKey
	interval  core.Interval
	now       clock.Func
	newTicker clock.TickerFunc
	timeout   clock.TimeoutFunc
	logger    *slog.Logger

	mu         sync.RWMutex
	standing   standing
	termBegins chan struct{}

	counters electionCounters

	runner background.Background
}

type Deps struct {
	Locks     ports.LockStore
	Key       core.LockKey
	Interval  time.Duration
	Now       clock.Func
	NewTicker clock.TickerFunc
	Timeout   clock.TimeoutFunc
	Logger    *slog.Logger
	Metrics   *telemetry.Registry
}

func NewElection(d Deps) (*Election, error) {
	if d.Locks == nil {
		return nil, core.ErrLocksRequired
	}
	interval, err := core.NewInterval(d.Interval)
	if err != nil {
		return nil, err
	}
	if d.Now == nil {
		return nil, core.ErrClockRequired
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
	if d.Metrics == nil {
		return nil, core.ErrMetricsRequired
	}
	return &Election{
		locks:      measuredLocks{store: d.Locks, metrics: newLockMetrics(d.Metrics, d.Now)},
		key:        d.Key,
		interval:   interval,
		now:        d.Now,
		newTicker:  d.NewTicker,
		timeout:    d.Timeout,
		logger:     d.Logger,
		counters:   newElectionCounters(d.Metrics),
		standing:   standby{},
		termBegins: make(chan struct{}),
	}, nil
}

func (e *Election) Counters() core.Counters {
	return e.counters.read()
}

func (e *Election) LeaderContext(parent context.Context) (ctx context.Context, release context.CancelFunc, ok bool) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	if l, leads := e.standing.(leading); leads {
		return l.term.issue(parent)
	}
	return refused(parent)
}

func (e *Election) Await(ctx context.Context) bool {
	e.mu.RLock()
	_, leads := e.standing.(leading)
	termBegins := e.termBegins
	e.mu.RUnlock()
	if leads {
		return true
	}
	select {
	case <-termBegins:
		return true
	case <-ctx.Done():
		return false
	}
}

func (e *Election) Start(ctx context.Context) {
	e.runner.Spawn(ctx, e.loop)
}

func (e *Election) loop(ctx context.Context) {
	defer e.move(core.Halted, nil)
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
		e.inStage(ctx, "leader.verify", e.verify)
		return
	}
	e.inStage(ctx, "leader.acquire", e.acquire)
}

func (e *Election) inStage(ctx context.Context, name string, step func(context.Context)) {
	ctx, stage := telemetry.StartStage(ctx, e.now, name)
	defer stage.End(nil)
	step(ctx)
}

func (e *Election) holding() bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.standing.leadership().Holding()
}

func (e *Election) operationContext(base context.Context) (context.Context, context.CancelFunc) {
	return e.timeout(base, e.interval.Duration(), nil)
}

func (e *Election) acquire(base context.Context) {
	ctx, cancel := e.operationContext(base)
	defer cancel()
	e.counters.attempts.Add(1)
	session, won := e.lockedSession(base, ctx)
	if !won {
		return
	}
	e.move(core.Won, session)
	e.counters.wins.Add(1)
	e.logger.InfoContext(ctx, "leader.lock_won", "lock_key", e.key, "settle_ms", e.interval.Settle().Milliseconds())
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
		e.counters.contended.Add(1)
		e.logger.DebugContext(ctx, "leader.lock_contended", "lock_key", e.key)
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
	e.counters.failures.Add(1)
	e.logger.WarnContext(base, "leader.acquire_failed", "lock_key", e.key, "stage", stage, logging.KeyError, err)
}

func (e *Election) move(ev core.Event, won ports.LockSession) moved {
	e.mu.Lock()
	defer e.mu.Unlock()
	m, _ := e.moveLocked(ev, won)
	return m
}

func (e *Election) loseHold() ports.LockSession {
	e.mu.Lock()
	defer e.mu.Unlock()
	m, before := e.moveLocked(core.Lost, nil)
	if !m.lostHold() {
		return nil
	}
	return before.heldSession()
}

func (e *Election) moveLocked(ev core.Event, won ports.LockSession) (moved, standing) {
	before := e.standing
	to := before.leadership().Next(ev, e.now(), e.interval)
	next, m := before.next(to, won)
	if m.began() {
		close(e.termBegins)
		e.termBegins = make(chan struct{})
	}
	if m.ended() {
		e.counters.termEnds.Add(1)
	}
	e.standing = next
	return m, before
}

func (e *Election) settle(ctx context.Context) {
	if !e.move(core.Verified, nil).began() {
		return
	}
	e.logger.InfoContext(ctx, "leader.term_started", "lock_key", e.key)
}

func (e *Election) verify(base context.Context) {
	e.mu.RLock()
	session := e.standing.heldSession()
	e.mu.RUnlock()
	ctx, cancel := e.operationContext(base)
	defer cancel()
	err := session.CheckHeld(ctx)
	if err == nil {
		e.settle(base)
		return
	}
	if base.Err() != nil {
		return
	}
	e.logger.WarnContext(base, "leader.lost", "lock_key", e.key, logging.KeyError, err)
	e.counters.holdsLost.Add(1)
	e.release(base)
}

func (e *Election) release(base context.Context) {
	session := e.loseHold()
	if session == nil {
		return
	}
	ctx, cancel := e.operationContext(base)
	defer cancel()
	if err := session.Unlock(ctx); err != nil {
		err = errors.Join(err, session.Discard(ctx))
		e.logger.WarnContext(ctx, "leader.unlock_failed", "lock_key", e.key, logging.KeyError, err)
		return
	}
	session.Release()
}

func (e *Election) Shutdown(ctx context.Context) core.ShutdownResult {
	if !e.stopLoop(ctx) {
		e.logger.WarnContext(ctx, "leader.release_skipped", "lock_key", e.key, logging.KeyDurationMS, shutdownLoopBudget.Milliseconds())
		return core.LockKept
	}
	releaseCtx, cancel := background.DetachWith(ctx, e.timeout, shutdownReleaseBudget)
	defer cancel()
	e.inStage(releaseCtx, "leader.release", e.release)
	return core.LockReleased
}

func (e *Election) stopLoop(ctx context.Context) (exited bool) {
	waitCtx, cancel := background.DetachWith(ctx, e.timeout, shutdownLoopBudget)
	defer cancel()
	return e.runner.ShutdownWithin(waitCtx)
}
