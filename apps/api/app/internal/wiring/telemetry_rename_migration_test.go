package wiring_test

import (
	"altune/api/shared/dbtest"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	renameMigration = "067_rename_telemetry_event_names.sql"
	renameTestUser  = "6f1c2f6e-8f3a-4f0e-9d1c-0a3b6a8c9d10"
)

type storedEvent struct{ eventType, payload string }

var renameSeed = []struct{ before, after storedEvent }{
	{storedEvent{"detail_health", `{"ok": 5}`}, storedEvent{"search_detail_health", `{"ok": 5}`}},
	{storedEvent{"acquisition_ui", `{"action": "retry_tapped"}`}, storedEvent{"download_ui", `{"action": "retry_tapped"}`}},
	{storedEvent{"user_action", `{"action": "detail.save", "outcome": "tapped"}`}, storedEvent{"user_action", `{"action": "search.detail.save", "outcome": "tapped"}`}},
	{storedEvent{"user_action", `{"action": "discover.history.clear"}`}, storedEvent{"user_action", `{"action": "search.history.clear"}`}},
	{storedEvent{"user_action", `{"action": "acquisition.downloads_bar.expand"}`}, storedEvent{"user_action", `{"action": "download.downloads_bar.expand"}`}},
	{storedEvent{"user_action", `{"action": "playlists.create.confirm"}`}, storedEvent{"user_action", `{"action": "library.playlists.create.confirm"}`}},
	{storedEvent{"user_action", `{"action": "library.retry"}`}, storedEvent{"user_action", `{"action": "library.retry"}`}},
	{storedEvent{"user_action", `{"action": "search.detail.save"}`}, storedEvent{"user_action", `{"action": "search.detail.save"}`}},
	{storedEvent{"user_action", `{"action": "detailed.thing"}`}, storedEvent{"user_action", `{"action": "detailed.thing"}`}},
	{storedEvent{"user_action", `{"action": 42}`}, storedEvent{"user_action", `{"action": 42}`}},
	{storedEvent{"user_action", `{}`}, storedEvent{"user_action", `{}`}},
	{storedEvent{"playback_health", `{"action": "detail.save"}`}, storedEvent{"playback_health", `{"action": "detail.save"}`}},
}

func seedRenameRows(ctx context.Context, t *testing.T, tx pgx.Tx, table string) {
	t.Helper()
	at := time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)
	for i, r := range renameSeed {
		if _, err := tx.Exec(ctx,
			"INSERT INTO "+table+" (user_id, event_type, payload, occurred_at) VALUES ($1, $2, $3::jsonb || jsonb_build_object('n', $4::int), $5)",
			renameTestUser, r.before.eventType, r.before.payload, i, at); err != nil {
			t.Fatalf("seed %s: %v", table, err)
		}
	}
}

func storedRenameRows(ctx context.Context, t *testing.T, tx pgx.Tx, table string) []storedEvent {
	t.Helper()
	rows, err := tx.Query(ctx,
		"SELECT event_type, (payload - 'n')::text FROM "+table+" WHERE user_id = $1 ORDER BY (payload->>'n')::int", renameTestUser)
	if err != nil {
		t.Fatalf("read %s: %v", table, err)
	}
	defer rows.Close()
	var out []storedEvent
	for rows.Next() {
		var e storedEvent
		if err := rows.Scan(&e.eventType, &e.payload); err != nil {
			t.Fatalf("scan %s: %v", table, err)
		}
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read %s: %v", table, err)
	}
	return out
}

func TestTelemetryRenameMigration_RenamesStoredHistoryInBothTablesAndLeavesTheRestAlone(t *testing.T) {
	dbtest.RequireIntegration(t)
	tx := dbtest.Tx(t)
	script, err := os.ReadFile(filepath.Join("..", "..", "..", "migrations", renameMigration))
	if err != nil {
		t.Fatalf("read the migration: %v", err)
	}
	tables := []string{"search_events", "client_events"}
	for _, table := range tables {
		seedRenameRows(t.Context(), t, tx, table)
	}

	for run := 1; run <= 2; run++ {
		if _, err := tx.Exec(t.Context(), string(script)); err != nil {
			t.Fatalf("run %d of the migration: %v", run, err)
		}
	}

	for _, table := range tables {
		got := storedRenameRows(t.Context(), t, tx, table)
		if len(got) != len(renameSeed) {
			t.Fatalf("%s holds %d seeded rows, want %d", table, len(got), len(renameSeed))
		}
		for i, r := range renameSeed {
			if got[i] != r.after {
				t.Errorf("%s row %d = %v, want %v", table, i, got[i], r.after)
			}
		}
	}
}
