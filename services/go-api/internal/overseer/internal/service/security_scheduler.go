package service

import (
	"altune/go-api/internal/shared/background"
	"altune/go-api/internal/shared/clock"
	"context"
	"time"
)

type scheduler struct {
	client    prober
	checks    []check
	interval  time.Duration
	now       clock.Func
	newTicker clock.TickerFunc
	sink      func(context.Context, suiteResult)
}

func newScheduler(client prober, checks []check, interval time.Duration, now clock.Func, newTicker clock.TickerFunc, sink func(context.Context, suiteResult)) *scheduler {
	if interval <= 0 {
		interval = defaultInterval
	}
	return &scheduler{client: client, checks: checks, interval: interval, now: now, newTicker: newTicker, sink: sink}
}

func (s *scheduler) run(ctx context.Context) {
	s.safeRunOnce(ctx)
	ticks, stop := s.newTicker(s.interval)
	defer stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticks:
			s.safeRunOnce(ctx)
		}
	}
}

func (s *scheduler) safeRunOnce(ctx context.Context) {
	_ = background.SafeRun(ctx, "security: suite run panicked", func() {
		s.sink(ctx, runSuite(ctx, s.client, s.checks, s.now))
	})
}
