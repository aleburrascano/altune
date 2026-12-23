package pacing

import (
	"altune/api/platform/outbound/internal/core"
	"altune/api/shared/clock"
	"altune/api/shared/resilience"
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

const queueDepth = 3

var errQueueTimeout = fmt.Errorf("%w: %w", resilience.ErrQueueTimeout, context.DeadlineExceeded)

type hostLimiter struct {
	mu           sync.Mutex
	limiter      *rate.Limiter
	now          clock.Func
	sleep        clock.Sleeper
	boundedQueue bool
	maxWait      time.Duration

	haltedUntil time.Time
}

type Pacer struct {
	limiters map[string]*hostLimiter
}

var (
	ErrClockRequired   = errors.New("pacer needs a clock")
	ErrSleeperRequired = errors.New("pacer needs a sleeper")
)

func New(now clock.Func, sleep clock.Sleeper) (*Pacer, error) {
	if now == nil {
		return nil, ErrClockRequired
	}
	if sleep == nil {
		return nil, fmt.Errorf("pacing.New: %w", ErrSleeperRequired)
	}
	paced := core.PacedHosts()
	limiters := make(map[string]*hostLimiter, len(paced))
	for host, limit := range paced {
		limiters[host] = newHostLimiter(limit, now, sleep)
	}
	return &Pacer{limiters: limiters}, nil
}

func (p *Pacer) Wait(req *http.Request) error {
	return p.pace(req, (*hostLimiter).wait)
}

func (p *Pacer) WaitRetry(req *http.Request) error {
	return p.pace(req, (*hostLimiter).waitUncapped)
}

func (p *Pacer) Observe(req *http.Request, status int, retryAfter time.Duration) {
	if l := p.limiter(req.URL.Host); l != nil {
		l.observe(req.Context(), status, core.IsRefusal(req.URL.Host, status), retryAfter)
	}
}

func (p *Pacer) Refuse(req *http.Request) {
	if l := p.limiter(req.URL.Host); l != nil {
		l.observe(req.Context(), http.StatusOK, true, 0)
	}
}

func (l *hostLimiter) takeSpare(ctx context.Context) error {
	refill, err := l.trySpare(ctx)
	if err == nil && refill > 0 {
		return ErrNoSpareCapacity
	}
	return err
}

func (l *hostLimiter) awaitSpare(ctx context.Context) error {
	for {
		refill, err := l.trySpare(ctx)
		if err != nil || refill == 0 {
			return err
		}
		if wouldPassDeadline(ctx, l.now(), refill) {
			return ErrNoSpareCapacity
		}
		if err := l.sleep(ctx, refill); err != nil {
			return err
		}
	}
}

func (l *hostLimiter) trySpare(ctx context.Context) (time.Duration, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	now := l.now()
	if now.Before(l.haltedUntil) {
		return 0, ErrBackgroundHalted
	}
	missing := float64(l.limiter.Burst()) - l.limiter.TokensAt(now)
	if missing > 0 {
		return max(time.Duration(missing/float64(l.limiter.Limit())*float64(time.Second)), time.Millisecond), nil
	}
	if !l.limiter.AllowN(now, 1) {
		return time.Millisecond, nil
	}
	return 0, nil
}

const longestHold = time.Hour

func (l *hostLimiter) observe(ctx context.Context, status int, refused bool, retryAfter time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	switch {
	case refused:
		hold := longestHold
		if retryAfter > 0 {
			hold = min(retryAfter, longestHold)
		}
		l.haltedUntil = l.now().Add(hold)
	case status < http.StatusBadRequest && !isBackground(ctx):
		l.haltedUntil = time.Time{}
	}
}

func (p *Pacer) pace(req *http.Request, wait func(*hostLimiter, context.Context) error) error {
	l := p.limiter(req.URL.Host)
	if l == nil {
		return nil
	}
	switch {
	case isPatient(req.Context()):
		wait = (*hostLimiter).awaitSpare
	case isBackground(req.Context()):
		wait = (*hostLimiter).takeSpare
	}
	if err := wait(l, req.Context()); err != nil {
		return fmt.Errorf("wait for a pacing slot for %s: %w", req.URL.Host, err)
	}
	return nil
}

func (l *hostLimiter) waitUncapped(ctx context.Context) error {
	return l.await(ctx, noCap, errDeadlineShort)
}

func (l *hostLimiter) wait(ctx context.Context) error {
	if !l.boundedQueue {
		return l.waitUncapped(ctx)
	}
	return l.await(ctx, l.maxWait, errQueueTimeout)
}

const noCap = time.Duration(math.MaxInt64)

var errDeadlineShort = errors.New("pacing delay would exceed the context deadline")

func (l *hostLimiter) await(ctx context.Context, limit time.Duration, shed error) error {
	reservation, delay, err := l.admit(ctx, limit, shed)
	if err != nil || delay == 0 {
		return err
	}
	sleepErr := l.sleep(ctx, delay)
	if sleepErr == nil {
		return nil
	}
	l.release(reservation)
	if errors.Is(shed, errQueueTimeout) && errors.Is(sleepErr, context.DeadlineExceeded) {
		return errQueueTimeout
	}
	return sleepErr
}

func (l *hostLimiter) admit(ctx context.Context, limit time.Duration, shed error) (*rate.Reservation, time.Duration, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, 0, err
	}
	now := l.now()
	reservation := l.limiter.ReserveN(now, 1)
	delay := reservation.DelayFrom(now)
	if delay > limit || wouldPassDeadline(ctx, now, delay) {
		reservation.CancelAt(now)
		return nil, 0, shed
	}
	return reservation, delay, nil
}

func (l *hostLimiter) release(reservation *rate.Reservation) {
	l.mu.Lock()
	defer l.mu.Unlock()
	reservation.CancelAt(l.now())
}

func wouldPassDeadline(ctx context.Context, now time.Time, delay time.Duration) bool {
	deadline, ok := ctx.Deadline()
	return ok && delay > 0 && now.Add(delay).After(deadline)
}

func (p *Pacer) limiter(host string) *hostLimiter {
	return p.limiters[host]
}

func newHostLimiter(limit core.HostLimit, now clock.Func, sleep clock.Sleeper) *hostLimiter {
	interval := time.Duration(float64(time.Second) / limit.PerSecond)
	return &hostLimiter{limiter: rate.NewLimiter(rate.Limit(limit.PerSecond), limit.Burst), now: now, sleep: sleep, boundedQueue: limit.BoundedQueue, maxWait: min(queueDepth*interval, resilience.MaxQueueWait)}
}
