package leader_test

import (
	"altune/api/platform/leader"
	"altune/api/shared/clock"
	"altune/api/shared/telemetry"
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"
)

type noLocks struct{}

func (noLocks) Acquire(context.Context, leader.LockKey) (leader.LockSession, error) {
	return nil, errors.New("unused")
}

func completeDeps() leader.Deps {
	return leader.Deps{Locks: noLocks{}, Key: 1, Interval: time.Second, Now: clock.Now, NewTicker: clock.NewTicker, Timeout: clock.NewTimeout, Logger: slog.New(slog.DiscardHandler), Metrics: telemetry.NewRegistry()}
}

func TestNew_RefusesEachMissingPartWithOneMessageThatNamesTheModuleOnce(t *testing.T) {
	cases := []struct {
		name string
		drop func(*leader.Deps)
		want string
	}{
		{"no lock store", func(d *leader.Deps) { d.Locks = nil }, "leader: an election needs a lock store"},
		{"an interval of zero", func(d *leader.Deps) { d.Interval = 0 }, "leader: an election needs an interval above zero (got 0s)"},
		{"a negative interval", func(d *leader.Deps) { d.Interval = -time.Second }, "leader: an election needs an interval above zero (got -1s)"},
		{"no clock", func(d *leader.Deps) { d.Now = nil }, "leader: an election needs a clock"},
		{"no ticker", func(d *leader.Deps) { d.NewTicker = nil }, "leader: an election needs a ticker"},
		{"no timeout", func(d *leader.Deps) { d.Timeout = nil }, "leader: an election needs a timeout"},
		{"no logger", func(d *leader.Deps) { d.Logger = nil }, "leader: an election needs a logger"},
		{"no metrics registry", func(d *leader.Deps) { d.Metrics = nil }, "leader: an election needs a metrics registry"},
		{"an interval whose settle window no duration can hold", func(d *leader.Deps) { d.Interval = 3_689_348_814_741_910_323 }, "leader: an election needs an interval of at most 1024819h6m54.741910322s (got 1024819h6m54.741910323s)"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := completeDeps()
			c.drop(&d)

			e, err := leader.New(d)

			if e != nil || err == nil || err.Error() != c.want {
				t.Fatalf("got (%v, %v), want a nil election and the error %q", e, err, c.want)
			}
		})
	}
}

func TestNew_AcceptsTheSmallestInterval(t *testing.T) {
	d := completeDeps()
	d.Interval = time.Nanosecond

	e, err := leader.New(d)

	if e == nil || err != nil {
		t.Fatalf("got (%v, %v), want an election for an interval of 1ns", e, err)
	}
}
