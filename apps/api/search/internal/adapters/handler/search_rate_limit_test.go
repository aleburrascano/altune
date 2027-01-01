package handler_test

import (
	"altune/api/search/internal/adapters/handler"
	"altune/api/shared/httpserver"
	"net/http"
	"testing"
	"time"
)

func historyLimitedTo(t *testing.T, limit handler.RequestLimit, now *time.Time) searchPaths {
	t.Helper()
	return newSearchPathsWith(t, pathsSetup{
		signIn: discAsTokenUser,
		limits: handler.DiscoveryRateLimits{History: limit, Favorites: limit},
		now:    func() time.Time { return *now },
	})
}

func TestRequestLimit_TheBucketAdmitsItsBurstThenRefillsAtTheWindowRate(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	p := historyLimitedTo(t, handler.RequestLimit{Max: 2, Window: time.Minute}, &now)
	serve := func() int { return serveAs(t, p.router, "first", http.MethodGet, historyPath).Code }

	for i := range 2 {
		if got := serve(); got != http.StatusOK {
			t.Fatalf("burst request %d = %d, want 200", i+1, got)
		}
	}
	if got := serve(); got != http.StatusTooManyRequests {
		t.Fatalf("request past the burst = %d, want 429", got)
	}
	now = now.Add(30 * time.Second)
	if got := serve(); got != http.StatusOK {
		t.Fatalf("after Window/Max the bucket refilled one token, got %d", got)
	}
	if got := serve(); got != http.StatusTooManyRequests {
		t.Fatalf("only one token refilled, second request = %d, want 429", got)
	}
}

func TestRequestLimit_AdmitsAgainAfterTheWindow(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	p := historyLimitedTo(t, handler.RequestLimit{Max: 1, Window: time.Minute}, &now)

	discAssertStatus(t, serveAs(t, p.router, "first", http.MethodGet, historyPath), http.StatusOK)
	assertRateLimited(t, serveAs(t, p.router, "first", http.MethodGet, historyPath))

	now = now.Add(time.Minute)
	discAssertStatus(t, serveAs(t, p.router, "first", http.MethodGet, historyPath), http.StatusOK)
}

func TestRequestLimit_BudgetsArePerUserAndPerRoute(t *testing.T) {
	for _, method := range []string{http.MethodGet, http.MethodDelete} {
		t.Run(method, func(t *testing.T) {
			now := time.Unix(1_700_000_000, 0)
			p := historyLimitedTo(t, handler.RequestLimit{Max: 1, Window: time.Hour}, &now)

			if rec := serveAs(t, p.router, "first", method, historyPath); rec.Code == http.StatusTooManyRequests {
				t.Fatal("first request throttled inside the budget")
			}
			assertRateLimited(t, serveAs(t, p.router, "first", method, historyPath))
			if rec := serveAs(t, p.router, "first", http.MethodGet, favoritesPath); rec.Code == http.StatusTooManyRequests {
				t.Fatal("the favourites budget was spent by the history route")
			}
			if rec := serveAs(t, p.router, "other", method, historyPath); rec.Code == http.StatusTooManyRequests {
				t.Fatal("second user throttled by the first user's budget")
			}
		})
	}
}

func TestRetryAfterSeconds_RoundsUpToAtLeastOne(t *testing.T) {
	for wait, want := range map[time.Duration]string{
		0:                       "1",
		time.Millisecond:        "1",
		time.Second:             "1",
		1500 * time.Millisecond: "2",
	} {
		if got := httpserver.RetryAfterSeconds(wait); got != want {
			t.Errorf("RetryAfterSeconds(%v) = %q, want %q", wait, got, want)
		}
	}
}
