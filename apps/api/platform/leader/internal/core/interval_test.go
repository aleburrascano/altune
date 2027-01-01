package core_test

import (
	"altune/api/platform/leader/internal/core"
	"errors"
	"math"
	"testing"
	"testing/quick"
	"time"
)

const (
	longestInterval = 3_689_348_814_741_910_322 * time.Nanosecond

	longestSettle = 9_223_372_036_854_775_805 * time.Nanosecond
)

func TestNewInterval_RefusesZeroAndLessAndMoreThanTheSettleWindowCanHold(t *testing.T) {
	cases := map[time.Duration]error{
		0:                                 core.ErrIntervalTooLow,
		-time.Nanosecond:                  core.ErrIntervalTooLow,
		-time.Hour:                        core.ErrIntervalTooLow,
		longestInterval + time.Nanosecond: core.ErrIntervalTooHigh,
		math.MaxInt64:                     core.ErrIntervalTooHigh,
	}
	for length, bound := range cases {
		if _, err := core.NewInterval(length); !errors.Is(err, bound) {
			t.Errorf("NewInterval(%v) = %v, want it refused with %q", length, err, bound)
		}
	}
}

func TestNewInterval_KeepsTheLengthItAccepts(t *testing.T) {
	i, err := core.NewInterval(10 * time.Second)

	if err != nil || i.Duration() != 10*time.Second {
		t.Fatalf("NewInterval(10s) = %v, %v, want 10s accepted", i.Duration(), err)
	}
}

func TestNewInterval_AcceptsTheLongestIntervalWhoseSettleWindowFitsADuration(t *testing.T) {
	i, err := core.NewInterval(longestInterval)

	if err != nil || i.Settle() != longestSettle {
		t.Fatalf("NewInterval(%v) settles for %v (refused with %v), want it accepted with a settle window of %v", longestInterval, i.Settle(), err, longestSettle)
	}
}

func settleOutlastsTwoIntervals(length time.Duration) bool {
	i, err := core.NewInterval(length)
	if err != nil {
		return true
	}
	return i.Settle() > 2*i.Duration() && i.Settle() > 0
}

func TestInterval_EveryAcceptedIntervalSettlesLongerThanTwoIntervals(t *testing.T) {
	edges := []time.Duration{time.Nanosecond, 2 * time.Nanosecond, 3 * time.Nanosecond, time.Microsecond + 1, time.Hour, longestInterval, longestInterval + 1, math.MaxInt64 / 2, math.MaxInt64}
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
		time.Hour:              150 * time.Minute,
		longestInterval:        longestSettle,
		100 * time.Millisecond: 250 * time.Millisecond,
	}
	for length, want := range cases {
		i, err := core.NewInterval(length)
		if err != nil || i.Settle() != want {
			t.Errorf("interval %v settles for %v (refused with %v), want %v", length, i.Settle(), err, want)
		}
	}
}
