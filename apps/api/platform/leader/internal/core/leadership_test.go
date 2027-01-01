package core_test

import (
	"altune/api/platform/leader/internal/core"
	"testing"
	"testing/quick"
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

func leadsExactlyOnceSettled(length, elapsed time.Duration) bool {
	i := mustInterval(length)
	got := settling().Next(core.Verified, wonAt.Add(elapsed), i).Phase()
	return (got == core.Leading) == (elapsed >= i.Settle())
}

func TestNext_AVerifiedHoldLeadsOnlyOnceTheSettleWindowHasPassed(t *testing.T) {
	const year = 365 * 24 * time.Hour
	nearTheWindowsEnd := func(n uint64, offset int8) bool {
		length := time.Duration(n%uint64(year)) + 1
		return leadsExactlyOnceSettled(length, mustInterval(length).Settle()+time.Duration(offset))
	}
	anyTime := func(n uint16, elapsed int64) bool {
		return leadsExactlyOnceSettled(time.Duration(n)+1, time.Duration(elapsed))
	}
	for name, property := range map[string]any{"near the window's end": nearTheWindowsEnd, "at any time": anyTime} {
		if err := quick.Check(property, &quick.Config{MaxCount: 10_000}); err != nil {
			t.Errorf("a verify %s does not lead exactly when the time since the win has reached the settle window: %v", name, err)
		}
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

func TestNext_TheHoldDatesFromTheWinUntilItIsLost(t *testing.T) {
	halted := leading().Next(core.Halted, wonAt.Add(time.Hour), interval)
	cases := []struct {
		name string
		got  core.Leadership
		want time.Time
	}{
		{"after Won", settling(), wonAt},
		{"after Verified", leading(), wonAt},
		{"after Halted", halted, wonAt},
		{"after Lost while settling", settling().Next(core.Lost, wonAt.Add(time.Hour), interval), time.Time{}},
		{"after Lost while leading", leading().Next(core.Lost, wonAt.Add(time.Hour), interval), time.Time{}},
		{"after Lost from halted", halted.Next(core.Lost, wonAt.Add(2*time.Hour), interval), time.Time{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.got.HeldSince(); !got.Equal(tc.want) {
				t.Fatalf("HeldSince %s = %v, want %v", tc.name, got, tc.want)
			}
		})
	}
}
