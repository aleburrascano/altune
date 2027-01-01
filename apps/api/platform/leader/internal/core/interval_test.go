package core_test

import (
	"altune/api/platform/leader/internal/core"
	"math"
	"testing"
	"testing/quick"
	"time"
)

func TestNewInterval_RefusesZeroAndLess(t *testing.T) {
	for _, length := range []time.Duration{0, -time.Nanosecond, -time.Hour} {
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
