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
	key       int64
	interval  core.Interval
	now       clock.Func
	newTimer  clock.TimerFunc
	newTicker clock.TickerFunc

	mu    sync.RWMutex
	state core.Leadership
	conn  ports.LockSession
	term  *term

	counters electionCounters

	won  chan struct{}
	once sync.Once

	lifecycle sync.Mutex
	stopped   bool
	loopDone  chan struct{}
	runner    background.Background
}

var (
	errClockRequired   = errors.New("leader: an election needs a clock")
	errTimerRequired   = errors.New("leader: an election needs a timer")
	errTickerRequired  = errors.New("leader: an election needs a ticker")
	errLocksRequired   = errors.New("leader: an election needs a lock store")
	errIntervalTooLow  = errors.New("leader: an election needs an interval above zero")
	errIntervalTooHigh = fmt.Errorf("leader: an election needs an interval of at most %v", core.MaxInterval)
)

type Deps struct {
	Locks     ports.LockStore
	Key       int64
	Interval  time.Duration
	Now       clock.Func
	NewTimer  clock.TimerFunc
	NewTicker clock.TickerFunc
}

func NewElection(d Deps) (*Election, error) {
	if d.Locks == nil {
		return nil, fmt.Errorf("NewElection: %w", errLocksRequired)
	}
	if d.Interval <= 0 {
		return nil, fmt.Errorf("NewElection: %w (got %v)", errIntervalTooLow, d.Interval)
	}
	interval, ok := core.NewInterval(d.Interval)
	if !ok {
		return nil, fmt.Errorf("NewElection: %w (got %v)", errIntervalTooHigh, d.Interval)
	}
	if d.Now == nil {
		return nil, fmt.Errorf("NewElection: %w", errClockRequired)
	}
	if d.NewTimer == nil {
		return nil, fmt.Errorf("NewElection: %w", errTimerRequired)
	}
	if d.NewTicker == nil {
		return nil, fmt.Errorf("NewElection: %w", errTickerRequired)
	}
	return &Election{
		locks:     d.Locks,
		key:       d.Key,
		interval:  interval,
		now:       d.Now,
		newTimer:  d.NewTimer,
		newTicker: d.NewTicker,
		won:       make(chan struct{}),
	}, nil
}

func (e *Election) Counters() core.Counters {
	return e.counters.read()
}

func (e *Election) LeaderContext(parent context.Context) (ctx context.Context, release context.CancelFunc, ok bool) {
	e.mu.RLock()
	current := e.term
	e.mu.RUnlock()
	if current == nil {
		return refused(parent)
	}
	return current.issue(parent)
}

func (e *Election) Await(ctx context.Context) bool {
	select {
	case <-e.won:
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
	return e.state.Holding()
}

func (e *Election) operationContext(base context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(base, e.interval.Duration())
}

func (e *Election) acquire(base context.Context) {
	ctx, cancel := e.operationContext(base)
	defer cancel()
	e.counters.attempts.Add(1)
	conn, won := e.lockedConn(base, ctx)
	if !won {
		return
	}
	e.move(core.Won, conn)
	e.counters.wins.Add(1)
	slog.InfoContext(ctx, "leader.lock_won", "key", e.key, "settle", e.interval.Settle().String())
}

func (e *Election) lockedConn(base, ctx context.Context) (ports.LockSession, bool) {
	conn, err := e.locks.Acquire(ctx)
	if err != nil {
		e.acquireFailed(base, "pool_acquire", err)
		return nil, false
	}
	switch won, err := conn.TryAdvisoryLock(ctx, e.key); {
	case err != nil:
		e.acquireFailed(base, "advisory_lock", err)
	case !won:
		e.counters.contended.Add(1)
		slog.DebugContext(ctx, "leader.lock_contended", "key", e.key)
	default:
		return conn, true
	}
	conn.Release()
	return nil, false
}

func (e *Election) acquireFailed(base context.Context, stage string, err error) {
	if base.Err() != nil {
		return
	}
	e.counters.failures.Add(1)
	slog.WarnContext(base, "leader.acquire_failed", "key", e.key, "stage", stage, logging.KeyError, err)
}

type moved struct {
	began    bool
	detached ports.LockSession
}

func (e *Election) move(ev core.Event, won ports.LockSession) moved {
	e.mu.Lock()
	defer e.mu.Unlock()
	from := e.state
	e.state = core.Next(from, ev, e.now(), e.interval)
	var m moved
	if !from.Holding() && e.state.Holding() {
		e.conn = won
	}
	if from.Phase() != core.Leading && e.state.Phase() == core.Leading {
		e.term = newTerm()
		m.began = true
	}
	if from.Phase() == core.Leading && e.state.Phase() != core.Leading {
		e.term.end()
		e.term = nil
		e.counters.termEnds.Add(1)
	}
	if from.Holding() && !e.state.Holding() {
		m.detached = e.conn
		e.conn = nil
	}
	return m
}

func (e *Election) settle(ctx context.Context) {
	if !e.move(core.Verified, nil).began {
		return
	}
	e.once.Do(func() { close(e.won) })
	slog.InfoContext(ctx, "leader.acquired", "key", e.key)
}

func (e *Election) verify(base context.Context) {
	e.mu.RLock()
	conn := e.conn
	e.mu.RUnlock()
	ctx, cancel := e.operationContext(base)
	defer cancel()
	err := conn.Ping(ctx)
	if err == nil {
		e.settle(base)
		return
	}
	if base.Err() != nil {
		return
	}
	slog.WarnContext(base, "leader.lost", "key", e.key, logging.KeyError, err)
	e.counters.holdsLost.Add(1)
	e.release(base)
}

func (e *Election) release(base context.Context) {
	conn := e.move(core.Lost, nil).detached
	if conn == nil {
		return
	}
	ctx, cancel := e.operationContext(base)
	defer cancel()
	if err := conn.AdvisoryUnlock(ctx, e.key); err != nil {
		err = errors.Join(err, conn.Discard(ctx))
		slog.WarnContext(ctx, "leader.unlock_failed", "key", e.key, logging.KeyError, err)
		return
	}
	conn.Release()
}

func (e *Election) Shutdown(ctx context.Context) {
	e.lifecycle.Lock()
	e.stopped = true
	loopDone := e.loopDone
	e.lifecycle.Unlock()
	e.cancelLoop(ctx)
	if !e.loopExited(loopDone, shutdownLoopBudget) {
		slog.WarnContext(ctx, "leader.release_skipped", "key", e.key, "waited", shutdownLoopBudget.String())
		return
	}
	releaseCtx, cancel := background.Detach(ctx, shutdownReleaseBudget)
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
