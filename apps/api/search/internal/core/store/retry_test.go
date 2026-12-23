package store_test

import (
	"altune/api/search/internal/core/store"
	"testing"
	"time"
)

const midJitter = 0.5

func waitOf(retryAfter time.Duration, attempt int, jitter float64) time.Duration {
	return store.RetryAt(fillNow, retryAfter, attempt, jitter).Sub(fillNow)
}

func TestRetryAt_TheWaitDoublesWithEachTryFromTwoSeconds(t *testing.T) {
	got := []time.Duration{waitOf(0, 1, midJitter), waitOf(0, 2, midJitter), waitOf(0, 3, midJitter)}

	want := []time.Duration{2 * time.Second, 4 * time.Second, 8 * time.Second}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("wait at try %d = %v, want %v", i+1, got[i], want[i])
		}
	}
}

func TestRetryAt_JitterSpreadsTheWaitByAFifthEitherWay(t *testing.T) {
	low, high := waitOf(0, 3, 0), waitOf(0, 3, 1)

	if low != 6400*time.Millisecond || high != 9600*time.Millisecond {
		t.Errorf("waits at try 3 = %v and %v, want 6.4s and 9.6s", low, high)
	}
}

func TestRetryAt_ARetryAfterLongerThanTheBackoffIsHonoured(t *testing.T) {
	got := waitOf(30*time.Second, 1, midJitter)

	if got != 30*time.Second {
		t.Errorf("wait = %v, want the 30s the host asked for", got)
	}
}

func TestRetryAt_ARetryAfterShorterThanTheBackoffKeepsTheBackoff(t *testing.T) {
	got := waitOf(time.Second, 2, midJitter)

	if got != 4*time.Second {
		t.Errorf("wait = %v, want the 4s backoff", got)
	}
}

func TestRetryAt_NoWaitPassesAnHour(t *testing.T) {
	asked, late := waitOf(2*time.Hour, 1, midJitter), waitOf(0, 30, 1)

	if asked != time.Hour || late != time.Hour {
		t.Errorf("waits = %v and %v, want both capped at 1h", asked, late)
	}
}
