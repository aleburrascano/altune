package resilience_test

import (
	"altune/go-api/internal/shared/background"
	"altune/go-api/internal/shared/resilience"
	"altune/go-api/internal/shared/timingtest"
	"errors"
	"math"
	"strings"
	"testing"
	"time"
)

var policy = resilience.MustCappedBackoff(100*time.Millisecond, time.Second, resilience.BackoffSettings{})

func panicError(build func()) error {
	var panicked *background.PanicError
	if errors.As(background.Try("build", build), &panicked) {
		err, _ := panicked.Value.(error)
		return err
	}
	return nil
}

func TestMustCapped_RefusesAnythingThatCannotBeAWait(t *testing.T) {
	cases := map[string]struct {
		build func()
		want  string
	}{
		"zero cap":         {func() { resilience.MustCappedBackoff(time.Second, 0, resilience.BackoffSettings{}) }, "backoff: cap must be positive"},
		"negative cap":     {func() { resilience.MustCappedBackoff(time.Second, -time.Second, resilience.BackoffSettings{}) }, "backoff: cap must be positive"},
		"cap below base":   {func() { resilience.MustCappedBackoff(time.Minute, time.Second, resilience.BackoffSettings{}) }, "backoff: cap must not be below the base"},
		"zero base":        {func() { resilience.MustCappedBackoff(0, time.Second, resilience.BackoffSettings{}) }, "backoff: base must be positive"},
		"negative base":    {func() { resilience.MustUncappedBackoff(-time.Second, resilience.BackoffSettings{}) }, "backoff: base must be positive"},
		"factor of one":    {func() { resilience.MustUncappedBackoff(time.Second, resilience.BackoffSettings{Factor: 1}) }, "backoff: factor must be at least 2"},
		"negative factor":  {func() { resilience.MustUncappedBackoff(time.Second, resilience.BackoffSettings{Factor: -3}) }, "backoff: factor must be at least 2"},
		"negative spread":  {func() { resilience.MustUncappedBackoff(time.Second, resilience.BackoffSettings{Spread: -0.1}) }, "backoff: spread must be within [0, 1]"},
		"spread above one": {func() { resilience.MustUncappedBackoff(time.Second, resilience.BackoffSettings{Spread: 1.5}) }, "backoff: spread must be within [0, 1]"},
		"spread not a number": {func() {
			resilience.MustUncappedBackoff(time.Second, resilience.BackoffSettings{Spread: math.NaN()})
		}, "backoff: spread must be within [0, 1]"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			err := panicError(tc.build)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("panic error = %v, want one containing %q", err, tc.want)
			}
		})
	}
}

func TestMustCapped_PanicsOnABadPolicyAtStartup(t *testing.T) {
	timingtest.ExpectPanic(t, "MustCapped with a zero cap did not panic", func() {
		resilience.MustCappedBackoff(time.Second, 0, resilience.BackoffSettings{})
	})
}

func TestPolicy_CeilingDoublesFromTheBaseAndStopsAtTheCap(t *testing.T) {
	want := []time.Duration{
		100 * time.Millisecond, 200 * time.Millisecond, 400 * time.Millisecond,
		800 * time.Millisecond, time.Second, time.Second,
	}
	for i, w := range want {
		if got := policy.Ceiling(i + 1); got != w {
			t.Errorf("Ceiling(%d) = %v, want %v", i+1, got, w)
		}
	}
}

func TestPolicy_CeilingGrowsByTheFactorWhenOneIsSet(t *testing.T) {
	quadrupling := resilience.MustCappedBackoff(30*time.Second, 8*time.Minute, resilience.BackoffSettings{Factor: 4})
	want := []time.Duration{30 * time.Second, 2 * time.Minute, 8 * time.Minute, 8 * time.Minute}
	for i, w := range want {
		if got := quadrupling.Ceiling(i + 1); got != w {
			t.Errorf("Ceiling(%d) = %v, want %v", i+1, got, w)
		}
	}
}

func TestPolicy_DelayAtWithASpreadIsSymmetricAroundTheCeiling(t *testing.T) {
	spread := resilience.MustCappedBackoff(250*time.Millisecond, time.Second, resilience.BackoffSettings{Spread: 0.2})
	cases := []struct {
		attempt int
		unit    float64
		want    time.Duration
	}{
		{1, 0.25, 225 * time.Millisecond},
		{1, 0.5, 250 * time.Millisecond},
		{1, 0.75, 275 * time.Millisecond},
		{2, 0.5, 500 * time.Millisecond},
	}
	for _, tc := range cases {
		if got := spread.DelayAt(tc.attempt, tc.unit); got != tc.want {
			t.Errorf("DelayAt(%d, %v) = %v, want %v", tc.attempt, tc.unit, got, tc.want)
		}
	}
}

func TestPolicy_ASpreadOnAnUncappedCeilingSaturatesInsteadOfWrappingNegative(t *testing.T) {
	wide := resilience.MustUncappedBackoff(time.Second, resilience.BackoffSettings{Spread: 0.5})

	for _, unit := range []float64{0, 0.5, 0.99, 1} {
		if got := wide.DelayAt(1000, unit); got <= 0 {
			t.Errorf("DelayAt(1000, %v) = %v, want a positive wait", unit, got)
		}
	}
}

func TestUncapped_GrowsWithoutALimitAndSaturatesInsteadOfOverflowing(t *testing.T) {
	uncapped := resilience.MustUncappedBackoff(time.Second, resilience.BackoffSettings{})

	if got := uncapped.Ceiling(4); got != 8*time.Second {
		t.Errorf("Ceiling(4) = %v, want 8s", got)
	}
	if got := uncapped.Ceiling(10_000); got <= 0 {
		t.Errorf("Ceiling(10000) = %v, want a positive saturated wait", got)
	}
}

func TestPolicy_CeilingTreatsAnAttemptBelowOneAsTheFirst(t *testing.T) {
	for _, attempt := range []int{0, -3} {
		if got := policy.Ceiling(attempt); got != 100*time.Millisecond {
			t.Errorf("Ceiling(%d) = %v, want the base 100ms", attempt, got)
		}
	}
}

func TestPolicy_CeilingSurvivesAnAttemptCountThatWouldOverflowAShift(t *testing.T) {
	if got := policy.Ceiling(10_000); got != time.Second {
		t.Errorf("Ceiling(10000) = %v, want the cap 1s", got)
	}
}

func TestPolicy_CeilingNeverOverflowsPastACapNearTheLargestDuration(t *testing.T) {
	huge := resilience.MustCappedBackoff(time.Hour, time.Duration(math.MaxInt64), resilience.BackoffSettings{})

	for attempt := 1; attempt <= 100; attempt++ {
		if got := huge.Ceiling(attempt); got < time.Hour || got > time.Duration(math.MaxInt64) {
			t.Fatalf("Ceiling(%d) = %v, want within [1h, max]", attempt, got)
		}
	}
}

func TestPolicy_DelayAtSpansHalfTheCeilingToTheCeiling(t *testing.T) {
	cases := map[string]struct {
		unit float64
		want time.Duration
	}{
		"lowest draw":  {0, 200 * time.Millisecond},
		"middle draw":  {0.5, 300 * time.Millisecond},
		"highest draw": {0.999999, 400*time.Millisecond - 1},
	}
	for name, tc := range cases {
		got := policy.DelayAt(3, tc.unit)
		if got < tc.want-time.Microsecond || got > tc.want+time.Microsecond {
			t.Errorf("%s: DelayAt(3, %v) = %v, want %v", name, tc.unit, got, tc.want)
		}
	}
}

func TestPolicy_DelayAtStaysWithinEqualJitterBounds(t *testing.T) {
	for attempt := 1; attempt <= 8; attempt++ {
		ceiling := policy.Ceiling(attempt)
		for step := range 200 {
			unit := float64(step) / 200
			if got := policy.DelayAt(attempt, unit); got < ceiling/2 || got > ceiling {
				t.Fatalf("DelayAt(%d, %v) = %v, want within [%v, %v]", attempt, unit, got, ceiling/2, ceiling)
			}
		}
	}
}
