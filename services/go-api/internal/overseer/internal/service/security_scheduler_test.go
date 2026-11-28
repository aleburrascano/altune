package service_test

import (
	"altune/go-api/internal/overseer/internal/service"
	"context"
	"testing"
	"time"
)

func TestSchedulerContainsProbePanic(t *testing.T) {
	b := runScripted(t, panics(), status(401))

	if d := securitySnapData(t, b.Snapshot()); !d.HasRun || d.Passed != suiteSize {
		t.Fatalf("data = %+v after a panicking run, want the next run recorded", d)
	}
}

func TestSchedulerExitsOnCancel(t *testing.T) {
	s := newScript(status(401))
	probe := &tickerProbe{}
	b := service.NewSecurityBucket(service.SecurityDeps{NewTicker: probe.newTicker, Prober: s, Interval: time.Millisecond, Now: s.now})
	ctx, cancel := context.WithCancel(context.Background())
	b.Start(ctx)
	securityWaitFor(t, func() bool { return s.started() >= 2 }, "the scheduler to tick")

	cancel()
	securityWaitFor(t, func() bool { return probe.stops.Load() == 1 }, "the scheduler to stop its ticker")
	stopped := s.started()
	yield()

	if got := s.started(); got != stopped {
		t.Fatalf("scheduler ran %d more time(s) after ctx cancel — goroutine leak", got-stopped)
	}
}

func TestANonPositiveIntervalFallsBackToTheDefault(t *testing.T) {
	for _, interval := range []time.Duration{0, -time.Second} {
		s := newScript(status(401))
		probe := &tickerProbe{}
		startBucketTicking(t, s, interval, probe.newTicker)
		securityWaitFor(t, func() bool { return s.started() >= 1 }, "the immediate run")
		securityWaitFor(t, func() bool { return len(probe.requested()) == 1 }, "the scheduler to create its ticker")
		if got := probe.requested(); got[0] != time.Hour {
			t.Errorf("interval %v: ticker every %v, want the hourly default", interval, got[0])
		}
	}
}

func TestStartingTwiceRunsOneScheduler(t *testing.T) {
	s := newScript(status(401))
	b, _ := startBucket(t, s, time.Hour)
	b.Start(context.Background())
	securityWaitFor(t, func() bool { return s.started() >= 1 }, "the immediate run")

	yield()
	if got := s.started(); got != 1 {
		t.Errorf("two Starts ran the suite %d times, want once", got)
	}
}
