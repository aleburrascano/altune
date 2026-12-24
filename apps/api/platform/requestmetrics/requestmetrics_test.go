package requestmetrics_test

import (
	"altune/api/platform/requestmetrics"
	"altune/api/shared/clock"
	"testing"
	"time"
)

func TestNewRegistry_StartsWithOnlyTheUnmatchedAndOverflowRoutesWhateverAnotherRegistrySaw(t *testing.T) {
	used := requestmetrics.New(requestmetrics.Deps{Now: clock.Now})
	used.Observe("/v1/used/{id}", time.Millisecond, 200)

	routes := requestmetrics.New(requestmetrics.Deps{Now: clock.Now}).Snapshot().Routes

	unmatched, hasUnmatched := routes["unmatched"]
	overflow, hasOverflow := routes["overflow"]
	if len(routes) != 2 || !hasUnmatched || !hasOverflow || unmatched.Count != 0 || overflow.Count != 0 {
		t.Fatalf("a new registry's routes = %+v, want only unmatched and overflow, both at zero", routes)
	}
}
