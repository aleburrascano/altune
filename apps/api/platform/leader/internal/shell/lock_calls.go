package shell

import (
	"altune/api/platform/leader/internal/core"
	"altune/api/platform/leader/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/telemetry"
	"context"
)

const lockCallsTotal = "leader_lock_calls_total"

type lockMetrics struct {
	now   clock.Func
	calls *telemetry.LabeledCounter
	ms    map[string]*telemetry.Histogram
}

func newLockMetrics(metrics *telemetry.Registry, now clock.Func) lockMetrics {
	boundsMs := []int64{1, 5, 10, 25, 50, 100, 250, 500, 1000, 2500, 5000}
	m := lockMetrics{now: now, calls: metrics.LabeledCounter(lockCallsTotal), ms: map[string]*telemetry.Histogram{}}
	for _, call := range []string{"acquire", "try_lock", "ping", "check_held", "unlock", "discard"} {
		m.ms[call] = metrics.Histogram("leader_lock_"+call+"_ms", boundsMs)
	}
	return m
}

func (m lockMetrics) measure(ctx context.Context, call string, do func(context.Context) (result string, err error)) error {
	ctx, stage := telemetry.StartStage(ctx, m.now, "leader.lock."+call)
	result, err := do(ctx)
	m.ms[call].Observe(stage.End(err).Milliseconds())
	m.calls.Add(call+"."+result, 1)
	return err
}

func (m lockMetrics) measureErr(ctx context.Context, call string, do func(context.Context) error) error {
	return m.measure(ctx, call, func(ctx context.Context) (string, error) {
		err := do(ctx)
		return resultOf(err), err
	})
}

func resultOf(err error) string {
	if err != nil {
		return "error"
	}
	return "ok"
}

type measuredLocks struct {
	store   ports.LockStore
	metrics lockMetrics
}

func (l measuredLocks) Acquire(ctx context.Context, key core.LockKey) (ports.LockSession, error) {
	var session ports.LockSession
	err := l.metrics.measureErr(ctx, "acquire", func(ctx context.Context) error {
		var err error
		session, err = l.store.Acquire(ctx, key)
		return err
	})
	if err != nil {
		return nil, err
	}
	return measuredSession{session: session, metrics: l.metrics}, nil
}

type measuredSession struct {
	session ports.LockSession
	metrics lockMetrics
}

func (s measuredSession) TryLock(ctx context.Context) (bool, error) {
	var won bool
	err := s.metrics.measure(ctx, "try_lock", func(ctx context.Context) (string, error) {
		var err error
		won, err = s.session.TryLock(ctx)
		if err == nil && !won {
			return "contended", nil
		}
		return resultOf(err), err
	})
	return won, err
}

func (s measuredSession) Ping(ctx context.Context) error {
	return s.metrics.measureErr(ctx, "ping", s.session.Ping)
}

func (s measuredSession) CheckHeld(ctx context.Context) error {
	return s.metrics.measure(ctx, "check_held", func(ctx context.Context) (string, error) {
		err := s.session.CheckHeld(ctx)
		return resultOf(err), err
	})
}

func (s measuredSession) Unlock(ctx context.Context) error {
	return s.metrics.measureErr(ctx, "unlock", s.session.Unlock)
}

func (s measuredSession) Discard(ctx context.Context) error {
	return s.metrics.measureErr(ctx, "discard", s.session.Discard)
}

func (s measuredSession) Release() { s.session.Release() }
