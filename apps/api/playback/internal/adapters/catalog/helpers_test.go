package catalog_test

import (
	"altune/api/playback/internal/adapters/catalog"
	"altune/api/playback/internal/ports"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"log/slog"
	"testing"
	"time"
)

func testUser() ids.UserId {
	return ids.NewUserId(ids.Real())
}

func captureLogs(t *testing.T) *logging.Capture {
	t.Helper()
	return logging.CaptureJSON(t, slog.LevelDebug)
}

func newGuard(t *testing.T, tracks ports.TrackSource, metrics ports.EnrichmentMetrics, now func() time.Time, lookupTimeout time.Duration) *catalog.GuardedSource {
	t.Helper()
	guarded, err := catalog.NewGuardedSource(catalog.GuardedSourceDeps{Tracks: tracks, Metrics: metrics, Clock: now, LookupTimeout: lookupTimeout})
	if err != nil {
		t.Fatalf("NewGuardedSource: %v", err)
	}
	return guarded
}
