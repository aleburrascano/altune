package persistence_test

import (
	"altune/api/shared/dbtest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func readMigration(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "..", "migrations", name))
	if err != nil {
		t.Fatalf("read the migration: %v", err)
	}
	return string(raw)
}

func rejected(t *testing.T, pool *pgxpool.Pool, why, sql string, args ...any) {
	t.Helper()
	tx := dbtest.TxOn(t.Context(), t, pool)
	if _, err := tx.Exec(t.Context(), sql, args...); err == nil {
		t.Errorf("%s: the insert was accepted, want it refused", why)
	}
}

func TestSLOTablesMigration_RunsTwiceAndKeepsWhatItHolds(t *testing.T) {
	dbtest.RequireIntegration(t)
	tx := dbtest.Tx(t)
	script := readMigration(t, "069_slo_rollup_tables.sql")
	if strings.Contains(strings.ToUpper(script), "COMMIT") || strings.Contains(strings.ToUpper(script), "BEGIN") {
		t.Fatalf("the runner wraps the file in its own transaction, so it must not open or end one:\n%s", script)
	}
	const slo = "migration-rerun-probe"
	if _, err := tx.Exec(t.Context(),
		`INSERT INTO slo_daily (slo, day, good, total) VALUES ($1, '2026-12-01', 3, 4)`, slo); err != nil {
		t.Fatalf("seed: %v", err)
	}

	for run := 1; run <= 2; run++ {
		if _, err := tx.Exec(t.Context(), script); err != nil {
			t.Fatalf("run %d of the migration: %v", run, err)
		}
	}

	var good, total int
	if err := tx.QueryRow(t.Context(), `SELECT good, total FROM slo_daily WHERE slo = $1`, slo).Scan(&good, &total); err != nil {
		t.Fatalf("read back: %v", err)
	}
	if good != 3 || total != 4 {
		t.Errorf("row after a rerun = (%d, %d), want (3, 4)", good, total)
	}
}

func TestSLODaily_AddsCountsOnConflictAndRefusesRowsThatCannotBeTrue(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	tx := dbtest.TxOn(t.Context(), t, pool)
	upsert := `INSERT INTO slo_daily (slo, day, platform, app_version, good, total)
		VALUES ('playback-start-1s', '2026-12-01', 'web', 'abc', $1, $2)
		ON CONFLICT (slo, day, platform, app_version)
		DO UPDATE SET good = slo_daily.good + EXCLUDED.good, total = slo_daily.total + EXCLUDED.total`
	for _, counts := range [][2]int{{3, 4}, {1, 1}} {
		if _, err := tx.Exec(t.Context(), upsert, counts[0], counts[1]); err != nil {
			t.Fatalf("upsert %v: %v", counts, err)
		}
	}

	var rows, good, total int
	if err := tx.QueryRow(t.Context(), `SELECT count(*), sum(good), sum(total) FROM slo_daily WHERE day = '2026-12-01'`).Scan(&rows, &good, &total); err != nil {
		t.Fatalf("read back: %v", err)
	}
	if rows != 1 || good != 4 || total != 5 {
		t.Errorf("(rows, good, total) = (%d, %d, %d), want (1, 4, 5)", rows, good, total)
	}

	insert := `INSERT INTO slo_daily (slo, day, good, total) VALUES ($1, '2026-12-02', $2, $3)`
	rejected(t, pool, "more good than total", insert, "search-results-1s", 5, 4)
	rejected(t, pool, "a negative count", insert, "search-results-1s", -1, 4)
	rejected(t, pool, "a name that is not an SLO name", insert, "Search Results; DROP", 1, 1)
	rejected(t, pool, "an empty name", insert, "", 1, 1)
	rejected(t, pool, "an elapsed histogram that is not an object",
		`INSERT INTO slo_daily (slo, day, elapsed_hist) VALUES ('search-results-1s', '2026-12-02', '[1]'::jsonb)`)
	rejected(t, pool, "a platform over 32 characters",
		`INSERT INTO slo_daily (slo, day, platform) VALUES ('search-results-1s', '2026-12-02', $1)`, strings.Repeat("p", 33))
}

func TestRouteOutcomes_AddsCountsOnConflictAndRefusesRowsThatCannotBeTrue(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	tx := dbtest.TxOn(t.Context(), t, pool)
	upsert := `INSERT INTO route_outcomes (route, hour, count_2xx, count_5xx, reject_reasons)
		VALUES ('/v1/discovery/search', '2026-12-01 10:00:00+00', $1, $2, $3::jsonb)
		ON CONFLICT (route, hour)
		DO UPDATE SET count_2xx = route_outcomes.count_2xx + EXCLUDED.count_2xx, count_5xx = route_outcomes.count_5xx + EXCLUDED.count_5xx`
	for _, counts := range [][2]int{{10, 1}, {5, 2}} {
		if _, err := tx.Exec(t.Context(), upsert, counts[0], counts[1], `{"expired_token": 1}`); err != nil {
			t.Fatalf("upsert %v: %v", counts, err)
		}
	}

	var rows, ok, failed int
	if err := tx.QueryRow(t.Context(), `SELECT count(*), sum(count_2xx), sum(count_5xx) FROM route_outcomes`).Scan(&rows, &ok, &failed); err != nil {
		t.Fatalf("read back: %v", err)
	}
	if rows != 1 || ok != 15 || failed != 3 {
		t.Errorf("(rows, 2xx, 5xx) = (%d, %d, %d), want (1, 15, 3)", rows, ok, failed)
	}

	if _, err := tx.Exec(t.Context(), `SET LOCAL TimeZone = 'Asia/Kolkata'`); err != nil {
		t.Fatalf("set the session zone: %v", err)
	}
	if _, err := tx.Exec(t.Context(),
		`INSERT INTO route_outcomes (route, hour) VALUES ('/v1/other', '2026-12-01 10:00:00+00')`); err != nil {
		t.Errorf("a UTC hour boundary was refused in a session with a half-hour zone: %v", err)
	}

	insert := `INSERT INTO route_outcomes (route, hour, count_4xx) VALUES ($1, $2::timestamptz, $3)`
	rejected(t, pool, "latency buckets that are not an object",
		`INSERT INTO route_outcomes (route, hour, latency_buckets) VALUES ('/v1/x', '2026-12-01 10:00:00+00', '[]'::jsonb)`)
	rejected(t, pool, "reject reasons that are not an object",
		`INSERT INTO route_outcomes (route, hour, reject_reasons) VALUES ('/v1/x', '2026-12-01 10:00:00+00', '5'::jsonb)`)
	rejected(t, pool, "a time that is not on the hour", insert, "/v1/x", "2026-12-01 10:30:00+00", 1)
	rejected(t, pool, "a negative count", insert, "/v1/x", "2026-12-01 10:00:00+00", -1)
	rejected(t, pool, "an empty route", insert, "", "2026-12-01 10:00:00+00", 1)
	rejected(t, pool, "a route over 200 characters", insert, strings.Repeat("r", 201), "2026-12-01 10:00:00+00", 1)
}

func TestSLOMigrations_TheNewTablesHaveRowLevelSecurityOn(t *testing.T) {
	dbtest.RequireIntegration(t)
	tx := dbtest.Tx(t)
	var off []string
	rows, err := tx.Query(t.Context(),
		`SELECT c.relname FROM pg_class c
		 WHERE c.relnamespace = current_schema()::regnamespace
		   AND c.relname IN ('slo_daily', 'route_outcomes') AND NOT c.relrowsecurity`)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	off, err = pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatalf("collect: %v", err)
	}
	if len(off) != 0 {
		t.Errorf("tables without row level security: %v", off)
	}
}

func TestClientEventsCorrelationIndex_IsPartialOnUserAndCorrelationAndBuiltWithoutALock(t *testing.T) {
	dbtest.RequireIntegration(t)
	tx := dbtest.Tx(t)
	script := readMigration(t, "070_client_events_correlation_index.sql")
	if !strings.Contains(script, "CREATE INDEX CONCURRENTLY IF NOT EXISTS") {
		t.Fatalf("the index must be built CONCURRENTLY and IF NOT EXISTS so it cannot lock writes to client_events:\n%s", script)
	}
	inline := strings.ReplaceAll(script, "CONCURRENTLY ", "")
	for run := 1; run <= 2; run++ {
		if _, err := tx.Exec(t.Context(), inline); err != nil {
			t.Fatalf("run %d of the migration: %v", run, err)
		}
	}

	var def string
	if err := tx.QueryRow(t.Context(),
		`SELECT indexdef FROM pg_indexes WHERE schemaname = current_schema() AND indexname = 'idx_client_events_user_correlation'`).Scan(&def); err != nil {
		t.Fatalf("the index is missing: %v", err)
	}
	for _, part := range []string{"(user_id, correlation_id)", "WHERE (correlation_id IS NOT NULL)"} {
		if !strings.Contains(def, part) {
			t.Errorf("index definition %q lacks %q", def, part)
		}
	}
}

func TestClientEventsCorrelationAloneIndex_ServesAJoinOnTheCorrelationIdOfAnyOwner(t *testing.T) {
	dbtest.RequireIntegration(t)
	tx := dbtest.Tx(t)
	script := readMigration(t, "075_client_events_correlation_alone_index.sql")
	if !strings.Contains(script, "CREATE INDEX CONCURRENTLY IF NOT EXISTS") {
		t.Fatalf("the index must be built CONCURRENTLY and IF NOT EXISTS so it cannot lock writes to client_events:\n%s", script)
	}
	inline := strings.ReplaceAll(script, "CONCURRENTLY ", "")
	for run := 1; run <= 2; run++ {
		if _, err := tx.Exec(t.Context(), inline); err != nil {
			t.Fatalf("run %d of the migration: %v", run, err)
		}
	}
	if _, err := tx.Exec(t.Context(), `SET LOCAL enable_seqscan = off`); err != nil {
		t.Fatalf("steer the planner: %v", err)
	}

	rows, err := tx.Query(t.Context(),
		`EXPLAIN SELECT 1 FROM client_events WHERE correlation_id = 'journey-1'`)
	if err != nil {
		t.Fatalf("explain the join: %v", err)
	}
	defer rows.Close()
	var plan strings.Builder
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			t.Fatalf("read the plan: %v", err)
		}
		plan.WriteString(line + "\n")
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read the plan: %v", err)
	}
	if !strings.Contains(plan.String(), "idx_client_events_correlation") {
		t.Errorf("a join on the correlation id alone does not use idx_client_events_correlation:\n%s", plan.String())
	}
}

func TestEventOriginMigration_RunsTwiceAndMarksNoExistingRowAsCopied(t *testing.T) {
	dbtest.RequireIntegration(t)
	tx := dbtest.Tx(t)
	script := readMigration(t, "071_event_origin_and_search_client.sql")
	const user = "00000000-0000-4000-8000-000000000071"
	for _, table := range []string{"client_events", "search_events"} {
		if _, err := tx.Exec(t.Context(),
			`INSERT INTO `+table+` (user_id, event_type, occurred_at) VALUES ($1, 'probe', now())`, user); err != nil {
			t.Fatalf("seed %s: %v", table, err)
		}
	}

	for run := 1; run <= 2; run++ {
		if _, err := tx.Exec(t.Context(), script); err != nil {
			t.Fatalf("run %d of the migration: %v", run, err)
		}
	}

	for _, table := range []string{"client_events", "search_events"} {
		var rows, copied int
		if err := tx.QueryRow(t.Context(),
			`SELECT count(*), count(*) FILTER (WHERE synced_from_prod) FROM `+table+` WHERE user_id = $1`, user).Scan(&rows, &copied); err != nil {
			t.Fatalf("read back %s: %v", table, err)
		}
		if rows != 1 || copied != 0 {
			t.Errorf("%s holds %d rows of which %d are flagged as copied, want 1 and 0", table, rows, copied)
		}
	}
}

func TestSearchEventsCorrelationIndex_IsPartialOnUserAndCorrelationAndBuiltWithoutALock(t *testing.T) {
	dbtest.RequireIntegration(t)
	tx := dbtest.Tx(t)
	script := readMigration(t, "072_search_events_correlation_index.sql")
	if !strings.Contains(script, "CREATE INDEX CONCURRENTLY IF NOT EXISTS") {
		t.Fatalf("the index must be built CONCURRENTLY and IF NOT EXISTS so it cannot lock writes to search_events:\n%s", script)
	}
	inline := strings.ReplaceAll(script, "CONCURRENTLY ", "")
	for run := 1; run <= 2; run++ {
		if _, err := tx.Exec(t.Context(), inline); err != nil {
			t.Fatalf("run %d of the migration: %v", run, err)
		}
	}

	var def string
	if err := tx.QueryRow(t.Context(),
		`SELECT indexdef FROM pg_indexes WHERE schemaname = current_schema() AND indexname = 'idx_search_events_user_correlation'`).Scan(&def); err != nil {
		t.Fatalf("the index is missing: %v", err)
	}
	for _, part := range []string{"(user_id, correlation_id)", "WHERE (correlation_id IS NOT NULL)"} {
		if !strings.Contains(def, part) {
			t.Errorf("index definition %q lacks %q", def, part)
		}
	}
}
