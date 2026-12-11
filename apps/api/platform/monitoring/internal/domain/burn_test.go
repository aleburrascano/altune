package domain_test

import (
	"altune/api/platform/monitoring/internal/domain"
	"math"
	"testing"
	"time"
)

func counts(total, bad uint64) domain.WindowCounts {
	return domain.WindowCounts{Good: total - bad, Total: total}
}

func TestBurnRate_IsTheBadShareOverTheErrorBudget(t *testing.T) {
	cases := []struct {
		name   string
		counts domain.WindowCounts
		target float64
		want   float64
	}{
		{"no events", domain.WindowCounts{}, 0.995, 0},
		{"all good", counts(100, 0), 0.995, 0},
		{"half bad at 99.5%", counts(100, 50), 0.995, 100},
		{"72% bad at 95%", counts(1000, 720), 0.95, 14.4},
		{"all bad at 50%", counts(10, 10), 0.5, 2},
		{"more good than total counts as no bad", domain.WindowCounts{Good: 9, Total: 5}, 0.95, 0},
	}
	for _, tc := range cases {
		if got := domain.BurnRate(tc.counts, tc.target); math.Abs(got-tc.want) > 1e-6 {
			t.Errorf("%s: burn rate = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestBurnPolicy_FiresAtTheThresholdAndNotBelowItWhenBothWindowsAgree(t *testing.T) {
	policy := domain.BurnPolicy{Threshold: 14.4, Long: time.Hour, Short: 5 * time.Minute, MinTotal: 20, MinBad: 3}
	cases := []struct {
		name        string
		long, short domain.WindowCounts
		target      float64
		want        bool
	}{
		{"exactly at 14.4x of 95%", counts(1000, 720), counts(100, 72), 0.95, true},
		{"one bad event below 14.4x", counts(1000, 719), counts(1000, 719), 0.95, false},
		{"long burning, short recovered", counts(1000, 900), counts(100, 10), 0.95, false},
		{"short burning, long below", counts(1000, 300), counts(100, 100), 0.95, false},
		{"no events in the short window", counts(1000, 1000), domain.WindowCounts{}, 0.95, false},
		{"one below the evidence floor of total", counts(19, 19), counts(19, 19), 0.95, false},
		{"exactly the evidence floor of total", counts(20, 20), counts(5, 5), 0.95, true},
		{"two bad events is below the bad floor even at a huge burn", counts(20, 2), counts(2, 2), 0.995, false},
		{"three bad events meets the bad floor at 99.5%", counts(20, 3), counts(3, 3), 0.995, true},
		{"healthy", counts(1000, 10), counts(100, 1), 0.995, false},
		{"target 0.5 can burn only 2x, so a total outage pages", counts(20, 20), counts(5, 5), 0.5, true},
		{"target 0.5 half bad does not page", counts(20, 10), counts(5, 3), 0.5, false},
	}
	for _, tc := range cases {
		if got := policy.Burning(tc.long, tc.short, tc.target); got != tc.want {
			t.Errorf("%s: Burning = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestBurnPolicy_ThresholdComesFromThePolicyAndIsNeverBeyondATotalOutage(t *testing.T) {
	policy := domain.BurnPolicy{Threshold: 14.4}
	cases := []struct{ target, want float64 }{
		{0.999, 14.4},
		{0.995, 14.4},
		{0.95, 14.4},
		{0.9, 10},
		{0.5, 2},
	}
	for _, tc := range cases {
		if got := policy.EffectiveThreshold(tc.target); math.Abs(got-tc.want) > 1e-6 {
			t.Errorf("threshold at target %v = %v, want %v", tc.target, got, tc.want)
		}
	}
	if got := (domain.BurnPolicy{Threshold: 6}).EffectiveThreshold(0.95); got != 6 {
		t.Errorf("a policy with threshold 6 gave %v, want 6", got)
	}
}

func TestBurnPolicy_SamplesAreKeptOneMinuteBeyondTheLongWindow(t *testing.T) {
	if got := (domain.BurnPolicy{Long: 90 * time.Minute}).SampleRetention(); got != 91*time.Minute {
		t.Errorf("retention = %v, want 1h31m", got)
	}
}

func TestBurnPolicy_TheLatchIsOneLongWindow(t *testing.T) {
	if got := (domain.BurnPolicy{Long: 90 * time.Minute}).Latch(); got != 90*time.Minute {
		t.Errorf("latch = %v, want 1h30m", got)
	}
}
