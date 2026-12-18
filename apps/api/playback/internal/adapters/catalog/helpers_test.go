package catalog_test

import (
	"altune/api/playback/internal/adapters/catalog"
	"altune/api/playback/internal/ports"
	"testing"
	"time"
)

func newGuard(t *testing.T, tracks ports.TrackSource, metrics ports.EnrichmentMetrics, now func() time.Time, lookupTimeout time.Duration) *catalog.GuardedSource {
	t.Helper()
	guarded, err := catalog.NewGuardedSource(catalog.GuardedSourceDeps{Tracks: tracks, Metrics: metrics, Clock: now, LookupTimeout: lookupTimeout})
	if err != nil {
		t.Fatalf("NewGuardedSource: %v", err)
	}
	return guarded
}
