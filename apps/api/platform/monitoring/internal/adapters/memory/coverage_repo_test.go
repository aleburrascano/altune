package memory_test

import (
	"altune/api/platform/monitoring/internal/adapters/memory"
	"altune/api/platform/monitoring/internal/core"
	"testing"
	"time"
)

func TestCoverageRepo_CountsTheWindowByFoldedPlatformAndChannelWithItsRefusals(t *testing.T) {
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	refusals := memory.NewRefusalRepo()
	if err := refusals.Add(t.Context(), []core.RefusalDelta{
		{Key: core.RefusalKey{Hour: now.Add(-2 * time.Hour).Truncate(time.Hour), Channel: core.RefusalChannelClient, Platform: core.RefusalPlatformWeb, Reason: core.RefusalInvalid}, Count: 6},
		{Key: core.RefusalKey{Hour: now.Add(-72 * time.Hour).Truncate(time.Hour), Channel: core.RefusalChannelClient, Platform: core.RefusalPlatformWeb, Reason: core.RefusalInvalid}, Count: 50},
	}); err != nil {
		t.Fatalf("Add: %v", err)
	}
	repo := memory.NewCoverageRepo(refusals)
	repo.Record(core.RefusalChannelClient, "web", "screen_view", now.Add(-time.Hour))
	repo.Record(core.RefusalChannelClient, "web", "play_requested", now.Add(-time.Hour))
	repo.Record(core.RefusalChannelClient, "web", "screen_view", now.Add(-time.Hour))
	repo.Record(core.RefusalChannelClient, "android", "screen_view", now.Add(-time.Hour))
	repo.Record(core.RefusalChannelClient, "server", "grade_written", now.Add(-time.Hour))
	repo.Record(core.RefusalChannelClient, "web", "screen_view", now.Add(-48*time.Hour))

	report, err := repo.Coverage(t.Context(), now.Add(-24*time.Hour), now)
	if err != nil {
		t.Fatalf("Coverage: %v", err)
	}

	web, server, other := report.Platforms[0], report.Platforms[3], report.Platforms[4]
	if server.Platform != core.CoveragePlatformServer || server.Channels[0].Events != 1 {
		t.Errorf("server = %+v, want its one grade_written event", server)
	}
	if web.Channels[0].Events != 3 || web.Channels[0].EventTypes != 2 || web.Refusals[core.RefusalInvalid] != 6 {
		t.Errorf("web = %+v, want 3 events of 2 types and 6 invalid refusals", web)
	}
	if other.EventsTotal != 1 {
		t.Errorf("other total = %d, want the folded android event", other.EventsTotal)
	}
}
