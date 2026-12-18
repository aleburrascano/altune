package persistence_test

import (
	"altune/api/platform/monitoring/internal/adapters/persistence"
	"altune/api/platform/monitoring/internal/domain"
	"altune/api/shared/clock"
	"altune/api/shared/dbtest"
	"altune/api/shared/ids"
	"altune/api/shared/timingtest"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestClientEvents_TheTelemetryRenameMigrationMovesStoredHistoryToTheNewNames(t *testing.T) {
	dbtest.RequireIntegration(t)
	tx := dbtest.Tx(t)
	script, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "..", "migrations", "067_rename_telemetry_event_names.sql"))
	if err != nil {
		t.Fatalf("read the migration: %v", err)
	}
	owner := newOwner()
	seeded := []struct{ eventType, payload, wantType, wantPayload string }{
		{"detail_health", `{"ok": 5}`, "search_detail_health", `{"ok": 5}`},
		{"acquisition_ui", `{"action": "retry_tapped"}`, "download_ui", `{"action": "retry_tapped"}`},
		{"user_action", `{"action": "detail.save"}`, "user_action", `{"action": "search.detail.save"}`},
		{"user_action", `{"action": "discover.history.clear"}`, "user_action", `{"action": "search.history.clear"}`},
		{"user_action", `{"action": "acquisition.paused"}`, "user_action", `{"action": "download.paused"}`},
		{"user_action", `{"action": "playlists.create.confirm"}`, "user_action", `{"action": "library.playlists.create.confirm"}`},
		{"user_action", `{"action": "library.retry"}`, "user_action", `{"action": "library.retry"}`},
		{"user_action", `{"action": 42}`, "user_action", `{"action": 42}`},
		{"playback_health", `{"action": "detail.save"}`, "playback_health", `{"action": "search.detail.save"}`},
		{"failure_shown", `{"surface": "detail.lateral_nav", "message": "detail.x"}`, "failure_shown", `{"message": "detail.x", "surface": "search.detail.lateral_nav"}`},
		{"failure_shown", `{"surface": "alert.delete_track"}`, "failure_shown", `{"surface": "alert.delete_track"}`},
	}
	for i, s := range seeded {
		if _, err := tx.Exec(t.Context(),
			`INSERT INTO client_events (user_id, event_type, payload, occurred_at)
			 VALUES ($1, $2, $3::jsonb || jsonb_build_object('n', $4::int), now())`,
			owner.UUID(), s.eventType, s.payload, i); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}

	for run := 1; run <= 2; run++ {
		if _, err := tx.Exec(t.Context(), string(script)); err != nil {
			t.Fatalf("run %d of the migration: %v", run, err)
		}
	}

	var got []string
	if err := tx.QueryRow(t.Context(),
		`SELECT array_agg(event_type || ' ' || (payload - 'n')::text ORDER BY (payload->>'n')::int)
		 FROM client_events WHERE user_id = $1`, owner.UUID()).Scan(&got); err != nil {
		t.Fatalf("read back: %v", err)
	}
	var want []string
	for _, s := range seeded {
		want = append(want, s.wantType+" "+s.wantPayload)
	}
	if !slices.Equal(got, want) {
		t.Errorf("stored rows = %q, want %q", got, want)
	}
}

func newOwner() ids.UserId { return ids.NewUserId(ids.Real()) }

func countClientEvents(t *testing.T, pool *pgxpool.Pool, owner ids.UserId) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(t.Context(), `SELECT COUNT(*) FROM client_events WHERE user_id = $1`, owner.UUID()).Scan(&n); err != nil {
		t.Fatalf("count client events: %v", err)
	}
	return n
}

func TestPostgresClientEventStore_AppendStoresTheEventAndIgnoresARepeatedEventId(t *testing.T) {
	ctx := t.Context()
	pool := dbtest.Pool(t)
	store := persistence.NewPostgresClientEventStore(pool)
	owner := newOwner()
	event := domain.ClientEvent{
		UserId:           owner,
		Type:             domain.ClientEventClientError,
		EventId:          domain.ClientEventID(ids.Real().String()),
		CorrelationId:    "corr-1",
		ClientOccurredAt: time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC),
		OccurredAt:       time.Date(2026, 11, 27, 10, 0, 1, 0, time.UTC),
		Payload:          domain.Payload{"message": json.RawMessage(`"boom"`)},
	}

	for range 2 {
		if err := store.Append(ctx, event); err != nil {
			t.Fatalf("Append: %v", err)
		}
	}

	if got := countClientEvents(t, pool, owner); got != 1 {
		t.Fatalf("rows after a repeated event id = %d, want 1", got)
	}
	var kind, correlation, message string
	if err := pool.QueryRow(ctx,
		`SELECT event_type, correlation_id, payload->>'message' FROM client_events WHERE user_id = $1`, owner.UUID(),
	).Scan(&kind, &correlation, &message); err != nil {
		t.Fatalf("read the row back: %v", err)
	}
	if kind != "client_error" || correlation != "corr-1" || message != "boom" {
		t.Errorf("row = (%q, %q, %q), want (client_error, corr-1, boom)", kind, correlation, message)
	}
}

func TestPostgresClientEventStore_ABatchTheDatabaseRefusesStoresNoneOfIt(t *testing.T) {
	store := persistence.NewPostgresClientEventStore(dbtest.Pool(t))
	owner := newOwner()
	good := domain.ClientEvent{UserId: owner, Type: domain.ClientEventClientError, OccurredAt: clock.Now()}
	bad := good
	bad.Payload = domain.Payload{"message": json.RawMessage(`"\u0000"`)}

	err := store.Append(t.Context(), good, bad)

	if err == nil {
		t.Errorf("Append = %v, want the database's refusal of the null byte", err)
	}
	if got := countClientEvents(t, dbtest.Pool(t), owner); got != 0 {
		t.Errorf("rows = %d after a refused batch, want 0 so a retry one by one is safe", got)
	}
}

func TestPostgresClientEventStore_AppendStoresPlatformAndAppVersionOrNull(t *testing.T) {
	ctx := t.Context()
	pool := dbtest.Pool(t)
	store := persistence.NewPostgresClientEventStore(pool)
	withClient, bare := newOwner(), newOwner()
	for owner, client := range map[ids.UserId][2]string{withClient: {"web", "abc/1.4.0"}, bare: {"", ""}} {
		event := domain.ClientEvent{UserId: owner, Type: domain.ClientEventPlayStart, OccurredAt: clock.Now(), Platform: client[0], AppVersion: client[1]}
		if err := store.Append(ctx, event); err != nil {
			t.Fatalf("Append: %v", err)
		}
	}

	var platform, version *string
	read := `SELECT platform, app_version FROM client_events WHERE user_id = $1`
	if err := pool.QueryRow(ctx, read, withClient.UUID()).Scan(&platform, &version); err != nil {
		t.Fatalf("read the row back: %v", err)
	}
	if platform == nil || *platform != "web" || version == nil || *version != "abc/1.4.0" {
		t.Errorf("row = (%v, %v), want (web, abc/1.4.0)", platform, version)
	}
	if err := pool.QueryRow(ctx, read, bare.UUID()).Scan(&platform, &version); err != nil {
		t.Fatalf("read the bare row back: %v", err)
	}
	if platform != nil || version != nil {
		t.Errorf("row = (%v, %v), want NULLs for a client that sent no headers", platform, version)
	}
}

func TestPostgresClientEventStore_EventsWithoutAnIdAreAllKept(t *testing.T) {
	ctx := t.Context()
	pool := dbtest.Pool(t)
	store := persistence.NewPostgresClientEventStore(pool)
	owner := newOwner()
	event := domain.ClientEvent{UserId: owner, Type: domain.ClientEventScreenView, OccurredAt: clock.Now()}

	for range 3 {
		if err := store.Append(ctx, event); err != nil {
			t.Fatalf("Append: %v", err)
		}
	}

	if got := countClientEvents(t, pool, owner); got != 3 {
		t.Errorf("rows = %d, want 3: events with no event id are never deduplicated", got)
	}
}

func TestPostgresClientEventStore_PruneRemovesOnlyRowsOlderThanTheRetention(t *testing.T) {
	ctx := t.Context()
	pool := dbtest.Pool(t)
	store := persistence.NewPostgresClientEventStore(pool)
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	stale, fresh := newOwner(), newOwner()
	for owner, at := range map[ids.UserId]time.Time{
		stale: now.Add(-domain.ClientEventRetention - time.Minute),
		fresh: now.Add(-domain.ClientEventRetention + time.Minute),
	} {
		if err := store.Append(ctx, domain.ClientEvent{UserId: owner, Type: domain.ClientEventScreenView, OccurredAt: at}); err != nil {
			t.Fatalf("Append: %v", err)
		}
	}

	pruned, err := store.Prune(ctx, now)
	if err != nil {
		t.Fatalf("Prune: %v", err)
	}

	if countClientEvents(t, pool, stale) != 0 || countClientEvents(t, pool, fresh) != 1 {
		t.Errorf("rows stale=%d fresh=%d, want 0 and 1", countClientEvents(t, pool, stale), countClientEvents(t, pool, fresh))
	}
	if pruned < 1 {
		t.Errorf("pruned = %d, want at least the stale row", pruned)
	}
}

func TestPostgresClientEventStore_ErasesOnlyTheRowsOfDeletedIdentities(t *testing.T) {
	ctx := t.Context()
	pool := dbtest.Pool(t)
	standUpIdentityStore(t, pool)
	store := persistence.NewPostgresClientEventStore(pool)
	kept, gone := newOwner(), newOwner()
	for _, owner := range []ids.UserId{kept, gone} {
		if err := store.Append(ctx, domain.ClientEvent{UserId: owner, Type: domain.ClientEventScreenView, OccurredAt: clock.Now()}); err != nil {
			t.Fatalf("Append: %v", err)
		}
	}
	if _, err := pool.Exec(ctx, `INSERT INTO auth.users (id) VALUES ($1)`, kept.UUID()); err != nil {
		t.Fatalf("register the surviving identity: %v", err)
	}

	erased, err := store.EraseRowsOfDeletedIdentities(ctx)
	if err != nil {
		t.Fatalf("EraseRowsOfDeletedIdentities: %v", err)
	}

	if countClientEvents(t, pool, gone) != 0 || countClientEvents(t, pool, kept) != 1 {
		t.Errorf("rows kept=%d gone=%d, want 1 and 0", countClientEvents(t, pool, kept), countClientEvents(t, pool, gone))
	}
	if erased < 1 {
		t.Errorf("erased = %d, want at least the deleted identity's row", erased)
	}
}

func standUpIdentityStore(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	ctx := t.Context()
	var existing *string
	if err := pool.QueryRow(ctx, `SELECT to_regclass('auth.users')::text`).Scan(&existing); err != nil {
		t.Fatalf("look up the identity store: %v", err)
	}
	if existing != nil {
		t.Skip("auth.users is the real identity store here; this test will not write to it")
	}
	if _, err := pool.Exec(ctx, `CREATE SCHEMA auth; CREATE TABLE auth.users (id UUID PRIMARY KEY);
		CREATE VIEW public.auth_user_ids AS SELECT id FROM auth.users`); err != nil {
		t.Fatalf("create the identity store: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(timingtest.CleanupContext(t), `DROP SCHEMA IF EXISTS auth CASCADE`)
	})
}
