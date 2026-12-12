package persistence_test

import (
	"altune/api/platform/monitoring/internal/adapters/persistence"
	"altune/api/platform/monitoring/internal/domain"
	"altune/api/shared/clock"
	"altune/api/shared/dbtest"
	"altune/api/shared/ids"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func clearCoverageTables(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	for _, table := range []string{"client_events", "search_events", "open_client_events", "telemetry_refusals"} {
		if _, err := pool.Exec(t.Context(), `DELETE FROM `+table); err != nil {
			t.Fatalf("clear %s: %v", table, err)
		}
	}
}

func seedCoverageRows(t *testing.T, pool *pgxpool.Pool, user ids.UserId, now time.Time) {
	t.Helper()
	clearCoverageTables(t, pool)
	inWindow := now.Add(-2 * time.Hour)
	outside := now.Add(-48 * time.Hour)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(t.Context(), sql, args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	const client = `INSERT INTO client_events (user_id, event_type, occurred_at, platform, synced_from_prod) VALUES ($1, $2, $3, $4, $5)`
	exec(client, user.UUID(), "screen_view", inWindow, "web", false)
	exec(client, user.UUID(), "screen_view", inWindow, "web", false)
	exec(client, user.UUID(), "play_requested", inWindow, "web", false)
	exec(client, user.UUID(), "screen_view", inWindow, "ios", false)
	exec(client, user.UUID(), "screen_view", inWindow, "synthetic", false)
	exec(client, user.UUID(), "grade_written", inWindow, "server", false)
	exec(client, user.UUID(), "length_measured", inWindow, "server", false)
	exec(client, user.UUID(), "screen_view", inWindow, "android", false)
	exec(client, user.UUID(), "screen_view", inWindow, nil, false)
	exec(client, user.UUID(), "screen_view", inWindow, "web", true)
	exec(client, user.UUID(), "screen_view", outside, "web", false)
	const search = `INSERT INTO search_events (user_id, event_type, occurred_at, platform, synced_from_prod) VALUES ($1, $2, $3, $4, $5)`
	exec(search, user.UUID(), "results_shown", inWindow, "ios", false)
	exec(search, user.UUID(), "results_shown", inWindow, "ios", true)
	exec(`INSERT INTO open_client_events (event_type, event_id, occurred_at, platform, app_version) VALUES ('signin_submitted', $1, $2, 'web', '1.0.0')`, ids.Real(), inWindow)
	exec(`INSERT INTO telemetry_refusals (hour, channel, platform, reason, count) VALUES
		($1, 'client_events', 'web', 'rate_limited', 9),
		($1, 'open_client_events', 'ios', 'invalid', 4),
		($2, 'client_events', 'web', 'rate_limited', 100)`, now.Add(-2*time.Hour).Truncate(time.Hour), now.Add(-72*time.Hour).Truncate(time.Hour))
}

func platformOf(report domain.CoverageReport, p domain.RefusalPlatform) domain.CoveragePlatform {
	for _, got := range report.Platforms {
		if got.Platform == p {
			return got
		}
	}
	return domain.CoveragePlatform{}
}

func TestCoverageReader_CountsEventsPerPlatformAndChannelInsideTheWindowAndSkipsCopiedProdRows(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	now := clock.Now()
	seedCoverageRows(t, pool, newOwner(), now)
	reader := persistence.NewPostgresCoverageReader(pool, clock.Now)

	report, err := reader.Coverage(t.Context(), now.Add(-24*time.Hour), now)
	if err != nil {
		t.Fatalf("Coverage: %v", err)
	}

	web := platformOf(report, domain.RefusalPlatformWeb)
	if web.Channels[0].Channel != domain.RefusalChannelClient || web.Channels[0].Events != 3 || web.Channels[0].EventTypes != 2 {
		t.Errorf("web client channel = %+v, want 3 events of 2 types", web.Channels[0])
	}
	if open := web.Channels[2]; open.Channel != domain.RefusalChannelOpen || open.Events != 1 {
		t.Errorf("web open channel = %+v, want 1 event", open)
	}
	if ios := platformOf(report, domain.RefusalPlatformIOS); ios.Channels[1].Channel != domain.RefusalChannelSearch || ios.Channels[1].Events != 1 || ios.Channels[0].Events != 1 {
		t.Errorf("ios channels = %+v, want 1 search and 1 client event, the copied prod row left out", ios.Channels)
	}
	if synthetic := platformOf(report, domain.RefusalPlatformSynthetic); synthetic.EventsTotal != 1 {
		t.Errorf("synthetic total = %d, want 1", synthetic.EventsTotal)
	}
	if server := platformOf(report, domain.CoveragePlatformServer); server.EventsTotal != 2 || server.Channels[0].EventTypes != 2 {
		t.Errorf("server = %+v, want 2 client events of 2 types", server)
	}
	if other := platformOf(report, domain.RefusalPlatformOther); other.EventsTotal != 2 {
		t.Errorf("other total = %d, want the unknown platform and the missing one", other.EventsTotal)
	}
}

func TestCoverageReader_SumsRefusalsOfTheWindowByPlatformAndReason(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	now := clock.Now()
	seedCoverageRows(t, pool, newOwner(), now)
	reader := persistence.NewPostgresCoverageReader(pool, clock.Now)

	report, err := reader.Coverage(t.Context(), now.Add(-24*time.Hour), now)
	if err != nil {
		t.Fatalf("Coverage: %v", err)
	}

	web := platformOf(report, domain.RefusalPlatformWeb)
	if web.Refusals[domain.RefusalRateLimited] != 9 || web.RefusalsTotal != 9 {
		t.Errorf("web refusals = %v (total %d), want 9 rate_limited and the 72 hour old row left out", web.Refusals, web.RefusalsTotal)
	}
	if ios := platformOf(report, domain.RefusalPlatformIOS); ios.Refusals[domain.RefusalInvalid] != 4 {
		t.Errorf("ios refusals = %v, want 4 invalid", ios.Refusals)
	}
}

func TestCoverageReader_AnEmptyDatabaseGivesTheFullShapeOfZerosAndAMeasuredQueryTime(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	clearCoverageTables(t, pool)
	reader := persistence.NewPostgresCoverageReader(pool, clock.Now)

	report, err := reader.Coverage(t.Context(), clock.Now().Add(-time.Hour), clock.Now())
	if err != nil {
		t.Fatalf("Coverage: %v", err)
	}

	if len(report.Platforms) != 5 || report.QueryMs < 0 {
		t.Fatalf("report = %+v, want five platforms and a non-negative query time", report)
	}
	for _, p := range report.Platforms {
		if p.EventsTotal != 0 || p.RefusalsTotal != 0 {
			t.Errorf("%s = %+v, want zeros", p.Platform, p)
		}
	}
}
