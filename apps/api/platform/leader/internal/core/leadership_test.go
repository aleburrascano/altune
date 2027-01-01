package core_test

import (
	"altune/api/platform/leader/internal/core"
	"testing"
	"time"
)

var (
	wonAt    = time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	interval = mustInterval(time.Second)
)

func mustInterval(length time.Duration) core.Interval {
	i, err := core.NewInterval(length)
	if err != nil {
		panic(err)
	}
	return i
}

func settling() core.Leadership {
	return core.Leadership{}.Next(core.Won, wonAt, interval)
}

func leading() core.Leadership {
	return settling().Next(core.Verified, wonAt.Add(interval.Settle()), interval)
}

func TestNext_AWonLockSettlesBeforeItLeads(t *testing.T) {
	if got := settling().Phase(); got != core.Settling {
		t.Fatalf("phase after Won = %v, want Settling", got)
	}
	if !settling().Holding() {
		t.Fatal("a settling election does not hold its lock")
	}
}

func TestNext_AVerifiedHoldLeadsOnlyOnceTheSettleWindowHasPassed(t *testing.T) {
	cases := []struct {
		name  string
		after time.Duration
		want  core.Phase
	}{
		{"just inside the window", interval.Settle() - time.Nanosecond, core.Settling},
		{"at the window's end", interval.Settle(), core.Leading},
		{"long after the window", 10 * interval.Settle(), core.Leading},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := settling().Next(core.Verified, wonAt.Add(tc.after), interval)

			if got.Phase() != tc.want {
				t.Fatalf("phase after a verify %v after the win = %v, want %v", tc.after, got.Phase(), tc.want)
			}
		})
	}
}

func TestNext_LosingTheHoldReturnsToStandbyFromEveryPhase(t *testing.T) {
	for name, from := range map[string]core.Leadership{"standby": {}, "settling": settling(), "leading": leading()} {
		t.Run(name, func(t *testing.T) {
			got := from.Next(core.Lost, wonAt.Add(time.Hour), interval)

			if got.Phase() != core.Standby || got.Holding() {
				t.Fatalf("phase after Lost from %s = %v (holding %v), want Standby", name, got.Phase(), got.Holding())
			}
		})
	}
}

func TestNext_AWinOrAVerifyOutOfTurnChangesNothing(t *testing.T) {
	cases := []struct {
		name string
		from core.Leadership
		ev   core.Event
	}{
		{"a verify in standby", core.Leadership{}, core.Verified},
		{"a second win while settling", settling(), core.Won},
		{"a win while leading", leading(), core.Won},
		{"a verify while leading", leading(), core.Verified},
		{"a halt in standby", core.Leadership{}, core.Halted},
		{"a halt while settling", settling(), core.Halted},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.from.Next(tc.ev, wonAt.Add(time.Hour), interval)

			if got != tc.from {
				t.Fatalf("Next = %+v, want %+v unchanged", got, tc.from)
			}
		})
	}
}

func TestNext_AHaltWhileLeadingEndsTheTermButKeepsTheHold(t *testing.T) {
	got := leading().Next(core.Halted, wonAt.Add(time.Hour), interval)

	if got.Phase() != core.Settling || !got.Holding() {
		t.Fatalf("after Halted from leading: phase %v, holding %v, want Settling and still holding the lock for Shutdown", got.Phase(), got.Holding())
	}
}
