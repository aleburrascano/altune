package catalog_test

import (
	"altune/api/playback/internal/adapters/catalog"
	"altune/api/playback/internal/ports"
	"altune/api/playback/internal/service"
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

func newReader(tracks ports.TrackSource, metrics ports.EnrichmentMetrics, now func() time.Time, lookupTimeout time.Duration) *service.NowPlayingReader {
	return service.MustNewNowPlayingReader(catalog.MustNewGuardedSource(catalog.GuardedSourceDeps{Tracks: tracks, Metrics: metrics, Clock: now, LookupTimeout: lookupTimeout}))
}
