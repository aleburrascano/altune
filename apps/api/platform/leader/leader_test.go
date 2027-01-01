package leader_test

import (
	"altune/api/platform/leader"
	"altune/api/shared/clock"
	"context"
	"errors"
	"testing"
	"time"
)

type noSession struct{}

func (noSession) TryAdvisoryLock(context.Context, int64) (bool, error) { return false, nil }
func (noSession) Ping(context.Context) error                           { return nil }
func (noSession) AdvisoryUnlock(context.Context, int64) error          { return nil }
func (noSession) Release()                                             {}
func (noSession) Discard(context.Context) error                        { return nil }

func completeDeps() leader.Deps {
	locks := leader.AdaptLocks(func(context.Context) (noSession, error) { return noSession{}, errors.New("unused") })
	return leader.Deps{Locks: locks, Key: 1, Interval: time.Second, Now: clock.Now, NewTimer: clock.NewTimer, NewTicker: clock.NewTicker}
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
		{"no timer", func(d *leader.Deps) { d.NewTimer = nil }, "leader: an election needs a timer"},
		{"no ticker", func(d *leader.Deps) { d.NewTicker = nil }, "leader: an election needs a ticker"},
		{"an interval above an hour", func(d *leader.Deps) { d.Interval = time.Hour + time.Nanosecond }, "leader: an election needs an interval of at most 1h0m0s (got 1h0m0.000000001s)"},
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
