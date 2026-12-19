package clocktest

import (
	"altune/api/shared/clock"
	"context"
	"sync"
	"testing"
	"time"
)

type Manual struct {
	mu      sync.Mutex
	now     time.Time
	waiters map[int]waiter
	nextKey int
	arrived chan struct{}
}

type waiter struct {
	wakeAt time.Time
	period time.Duration
	fire   func(now time.Time)
}

func NewManual(start time.Time) *Manual {
	return &Manual{now: start, waiters: map[int]waiter{}}
}

func (m *Manual) Sleeper() clock.Sleeper {
	return m.sleep
}

func (m *Manual) Timer() clock.TimerFunc {
	return m.newTimer
}

func (m *Manual) Ticker() clock.TickerFunc {
	return m.newTicker
}

func (m *Manual) Timeout() clock.TimeoutFunc {
	return m.withTimeout
}

const blockUntilLimit = 10 * time.Second

func (m *Manual) BlockUntil(t testing.TB, n int) {
	t.Helper()
	limit := time.After(blockUntilLimit)
	for {
		arrived, waiting := m.arrivals(n)
		if arrived == nil {
			return
		}
		select {
		case <-arrived:
		case <-limit:
			t.Fatalf("clocktest: BlockUntil(%d) saw %d waiting after %s; the code under test never registered the rest", n, waiting, blockUntilLimit)
		}
	}
}

func (m *Manual) arrivals(n int) (chan struct{}, int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.waiters) >= n {
		return nil, len(m.waiters)
	}
	if m.arrived == nil {
		m.arrived = make(chan struct{})
	}
	return m.arrived, len(m.waiters)
}

func (m *Manual) Sleeping() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.waiters)
}

func (m *Manual) sleep(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	wake := make(chan struct{})
	key := m.register(d, func(time.Time) { close(wake) })

	select {
	case <-wake:
		return nil
	case <-ctx.Done():
		m.cancel(key)
		return ctx.Err()
	}
}

func (m *Manual) newTimer(d time.Duration) (<-chan time.Time, func() bool) {
	fires := make(chan time.Time, 1)
	if d <= 0 {
		fires <- m.Now()
		return fires, func() bool { return false }
	}
	key := m.register(d, func(now time.Time) { fires <- now })
	return fires, func() bool { return m.cancel(key) }
}

func (m *Manual) newTicker(d time.Duration) (<-chan time.Time, func()) {
	if d <= 0 {
		panic("clocktest: non-positive interval for Ticker")
	}
	ticks := make(chan time.Time, 1)
	key := m.registerEvery(d, d, func(now time.Time) {
		select {
		case ticks <- now:
		default:
		}
	})
	return ticks, func() { m.cancel(key) }
}

func (m *Manual) register(d time.Duration, fire func(time.Time)) int {
	return m.registerEvery(d, 0, fire)
}

func (m *Manual) registerEvery(d, period time.Duration, fire func(time.Time)) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.waiters == nil {
		m.waiters = map[int]waiter{}
	}
	key := m.nextKey
	m.nextKey++
	m.waiters[key] = waiter{wakeAt: m.now.Add(d), period: period, fire: fire}
	if m.arrived != nil {
		close(m.arrived)
		m.arrived = nil
	}
	return key
}

func (m *Manual) cancel(key int) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, pending := m.waiters[key]
	delete(m.waiters, key)
	return pending
}

func (m *Manual) wakeDueLocked() {
	for {
		key, w, due := m.nextDueLocked()
		if !due {
			return
		}
		delete(m.waiters, key)
		if w.period > 0 {
			m.waiters[key] = waiter{wakeAt: w.wakeAt.Add(w.period), period: w.period, fire: w.fire}
		}
		w.fire(m.now)
	}
}

func (m *Manual) nextDueLocked() (key int, next waiter, due bool) {
	for k, w := range m.waiters {
		if w.wakeAt.After(m.now) {
			continue
		}
		order := w.wakeAt.Compare(next.wakeAt)
		if !due || order < 0 || (order == 0 && k < key) {
			key, next, due = k, w, true
		}
	}
	return key, next, due
}

func (m *Manual) Now() time.Time {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.now
}

func (m *Manual) Func() clock.Func {
	return m.Now
}

func (m *Manual) Advance(d time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.now = m.now.Add(d)
	m.wakeDueLocked()
}

func (m *Manual) Set(t time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.now = t
	m.wakeDueLocked()
}

func (m *Manual) withTimeout(parent context.Context, budget time.Duration, cause error) (context.Context, context.CancelFunc) {
	if cause == nil {
		cause = context.DeadlineExceeded
	}
	carrier, setCause := context.WithCancelCause(parent)
	c := &timeoutContext{
		deadline:     m.Now().Add(budget),
		value:        carrier.Value,
		parentEnding: func() ending { return endingOf(parent) },
		afterDone:    func(f func()) func() bool { return context.AfterFunc(carrier, f) },
		setCause:     setCause,
		done:         make(chan struct{}),
		onEnd:        map[int]func(){},
	}
	if earlier, ok := parent.Deadline(); ok && earlier.Before(c.deadline) {
		c.deadline = earlier
	}
	if budget <= 0 {
		c.end(ending{err: context.DeadlineExceeded, cause: cause})
	}
	if c.Err() != nil {
		return c, func() {}
	}
	key := m.register(budget, func(time.Time) { c.end(ending{err: context.DeadlineExceeded, cause: cause}) })
	stop := context.AfterFunc(parent, func() {
		m.cancel(key)
		c.endWithParent()
	})
	return c, func() {
		stop()
		m.cancel(key)
		c.end(ending{err: context.Canceled, cause: context.Canceled})
	}
}

func endingOf(ctx context.Context) ending {
	if err := ctx.Err(); err != nil {
		return ending{err: err, cause: context.Cause(ctx)}
	}
	return ending{}
}
