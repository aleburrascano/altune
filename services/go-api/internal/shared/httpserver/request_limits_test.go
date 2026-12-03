package httpserver_test

import (
	"altune/go-api/internal/shared/httpserver"
	"altune/go-api/internal/shared/timingtest"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"
)

func TestRequestTimeout_CancelsRequestContextAfterBudget(t *testing.T) {
	const budget = 50 * time.Millisecond
	synctest.Test(t, func(t *testing.T) {
		var cause error
		h := httpserver.RequestTimeout(budget)(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			select {
			case <-r.Context().Done():
				cause = r.Context().Err()
			case <-timingtest.After(cutoffWait):
			}
		}))

		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil))

		if !errors.Is(cause, context.DeadlineExceeded) {
			t.Fatalf("context error = %v, want deadline exceeded", cause)
		}
	})
}
