package requestmetrics_test

import (
	"altune/api/platform/requestmetrics/requestmetricstest"
	"altune/api/shared/clock"
	"altune/api/shared/httpserver"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNewRegistry_StartsWithOnlyTheUnmatchedAndOverflowRoutesWhateverAnotherRegistrySaw(t *testing.T) {
	used := requestmetricstest.New(requestmetricstest.Deps{Now: clock.Now})
	_, done := used.Observe(httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/used/1", http.NoBody))
	done(httpserver.Outcome{Method: http.MethodGet, Route: "/v1/used/{id}", Status: http.StatusOK, Duration: time.Millisecond})

	routes := requestmetricstest.New(requestmetricstest.Deps{Now: clock.Now}).Snapshot().Routes

	unmatched, hasUnmatched := routes["unmatched"]
	overflow, hasOverflow := routes["overflow"]
	if len(routes) != 2 || !hasUnmatched || !hasOverflow || unmatched.Count != 0 || overflow.Count != 0 {
		t.Fatalf("a new registry's routes = %+v, want only unmatched and overflow, both at zero", routes)
	}
}
