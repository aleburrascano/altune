package requestmetrics_test

import (
	"altune/api/platform/requestmetrics"
	"testing"
	"time"
)

func TestNewRegistry_StartsWithOnlyTheUnmatchedAndOverflowRoutesWhateverAnotherRegistrySaw(t *testing.T) {
	used := requestmetrics.New()
	used.Observe("/v1/used/{id}", time.Millisecond, 200)

	routes := requestmetrics.New().Snapshot().Routes

	unmatched, hasUnmatched := routes["unmatched"]
	overflow, hasOverflow := routes["overflow"]
	if len(routes) != 2 || !hasUnmatched || !hasOverflow || unmatched.Count != 0 || overflow.Count != 0 {
		t.Fatalf("a new registry's routes = %+v, want only unmatched and overflow, both at zero", routes)
	}
}
