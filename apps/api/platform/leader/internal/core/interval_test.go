package core_test

import (
	"altune/api/platform/leader/internal/core"
	"math"
	"testing"
	"testing/quick"
	"time"
)

func TestNewInterval_RefusesZeroAndLessAndMoreThanAnHour(t *testing.T) {
	for _, length := range []time.Duration{0, -time.Nanosecond, -time.Hour, core.MaxInterval + time.Nanosecond, math.MaxInt64} {
		if _, ok := core.NewInterval(length); ok {
			t.Errorf("NewInterval(%v) was accepted, want it refused", length)
		}
	}
}

func TestNewInterval_KeepsTheLengthItAccepts(t *testing.T) {
	i, ok := core.NewInterval(10 * time.Second)

	if !ok || i.Duration() != 10*time.Second {
		t.Fatalf("NewInterval(10s) = %v, %v, want 10s accepted", i.Duration(), ok)
	}
}

func settleOutlastsTwoIntervals(length time.Duration) bool {
	i, ok := core.NewInterval(length)
	if !ok {
		return true
	}
	return i.Settle() > 2*i.Duration() && i.Settle() > 0
}

func TestInterval_EveryAcceptedIntervalSettlesLongerThanTwoIntervals(t *testing.T) {
	edges := []time.Duration{time.Nanosecond, 2 * time.Nanosecond, 3 * time.Nanosecond, time.Microsecond + 1, time.Hour, math.MaxInt64 / 2, math.MaxInt64}
	for _, length := range edges {
		if !settleOutlastsTwoIntervals(length) {
			i, _ := core.NewInterval(length)
			t.Errorf("interval %v settles for %v, want longer than two intervals", length, i.Settle())
		}
	}
	if err := quick.Check(func(n int64) bool { return settleOutlastsTwoIntervals(time.Duration(n)) }, &quick.Config{MaxCount: 10_000}); err != nil {
		t.Error(err)
	}
	small := func(n uint16) bool { return settleOutlastsTwoIntervals(time.Duration(n)) }
	if err := quick.Check(small, &quick.Config{MaxCount: 10_000}); err != nil {
		t.Error(err)
	}
}

func TestInterval_SettlesForTwoAndAHalfIntervalsRoundedUp(t *testing.T) {
	cases := map[time.Duration]time.Duration{
		time.Nanosecond:        3 * time.Nanosecond,
		2 * time.Nanosecond:    5 * time.Nanosecond,
		10 * time.Second:       25 * time.Second,
		core.MaxInterval:       150 * time.Minute,
		100 * time.Millisecond: 250 * time.Millisecond,
	}
	for length, want := range cases {
		i, ok := core.NewInterval(length)
		if !ok || i.Settle() != want {
			t.Errorf("interval %v settles for %v (accepted %v), want %v", length, i.Settle(), ok, want)
		}
	}
}
