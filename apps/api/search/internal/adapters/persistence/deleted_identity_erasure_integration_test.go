package persistence_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/adapters/persistence"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/dbtest"
	"altune/api/shared/ids"
	"altune/api/shared/timingtest"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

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

func adoptStoredOwners(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	if _, err := pool.Exec(t.Context(), `
		INSERT INTO auth.users (id)
		SELECT user_id FROM search_history
		UNION SELECT user_id FROM search_favorites
		UNION SELECT user_id FROM search_events
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("adopt stored owners: %v", err)
	}
}

func forgetIdentity(t *testing.T, pool *pgxpool.Pool, owner ids.UserId) {
	t.Helper()
	if _, err := pool.Exec(t.Context(),
		`DELETE FROM auth.users WHERE id = $1`, owner.UUID()); err != nil {
		t.Fatalf("forget identity: %v", err)
	}
}

func registerIdentity(t *testing.T, pool *pgxpool.Pool, owner ids.UserId) {
	t.Helper()
	if _, err := pool.Exec(t.Context(),
		`INSERT INTO auth.users (id) VALUES ($1) ON CONFLICT DO NOTHING`, owner.UUID()); err != nil {
		t.Fatalf("register identity: %v", err)
	}
}

const seededQuery = "mac demarco"

type storedRowsOf struct {
	history   int
	favorites int
	events    int
}

func countStoredRows(t *testing.T, pool *pgxpool.Pool, owner ids.UserId) storedRowsOf {
	t.Helper()
	return storedRowsOf{
		history:   countSeededRows(t, pool, `SELECT COUNT(*) FROM search_history WHERE user_id = $1 AND query_norm = $2`, owner),
		favorites: countSeededRows(t, pool, `SELECT COUNT(*) FROM search_favorites WHERE user_id = $1 AND entity_key = $2`, owner),
		events:    countSeededRows(t, pool, `SELECT COUNT(*) FROM search_events WHERE user_id = $1 AND query_norm = $2`, owner),
	}
}

func countSeededRows(t *testing.T, pool *pgxpool.Pool, countSQL string, owner ids.UserId) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(t.Context(), countSQL, owner.UUID(), seededQuery).Scan(&n); err != nil {
		t.Fatalf("count seeded rows of %s: %v", owner.UUID(), err)
	}
	return n
}

func countOwnedRows(t *testing.T, pool *pgxpool.Pool, countSQL string, owner ids.UserId) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(t.Context(), countSQL, owner.UUID()).Scan(&n); err != nil {
		t.Fatalf("count rows of %s: %v", owner.UUID(), err)
	}
	return n
}

func seedEveryDiscoveryTableFor(t *testing.T, pool *pgxpool.Pool, owner ids.UserId) {
	t.Helper()
	ctx := t.Context()
	t.Cleanup(func() { deleteStoredRowsOf(t, pool, owner) })

	history := persistence.NewPostgresSearchHistoryRepository(pool)
	if err := history.Insert(ctx, &domain.SearchHistoryEntry{
		ID:         ids.NewEntityId(),
		UserId:     owner,
		Query:      "Mac DeMarco",
		QueryNorm:  seededQuery,
		ExecutedAt: clock.Now().UTC(),
	}); err != nil {
		t.Fatalf("seed search history: %v", err)
	}

	favorites := persistence.NewPostgresFavoritesRepository(pool)
	if _, err := favorites.Add(ctx, owner, domain.Favorite{
		Kind:  domain.ResultKindArtist,
		Key:   seededQuery,
		Title: "Mac DeMarco",
	}); err != nil {
		t.Fatalf("seed favorite: %v", err)
	}

	events := persistence.NewPostgresEventStore(pool, clock.Now)
	if err := events.Append(ctx, domain.InteractionEvent{
		OccurredAt: clock.Now().UTC(),
		UserId:     owner,
		Type:       domain.InteractionTypeSearchPerformed,
		QueryNorm:  seededQuery,
		Payload:    memory.Payload(map[string]any{}),
	}); err != nil {
		t.Fatalf("seed event: %v", err)
	}
}

func deleteStoredRowsOf(t *testing.T, pool *pgxpool.Pool, owner ids.UserId) {
	t.Helper()
	for _, deleteSQL := range []string{
		`DELETE FROM search_history WHERE user_id = $1 AND query_norm = $2`,
		`DELETE FROM search_favorites WHERE user_id = $1 AND entity_key = $2`,
		`DELETE FROM search_events WHERE user_id = $1 AND query_norm = $2`,
	} {
		if _, err := pool.Exec(timingtest.CleanupContext(t), deleteSQL, owner.UUID(), seededQuery); err != nil {
			t.Fatalf("clean up rows of %s: %v", owner.UUID(), err)
		}
	}
}

func deletedIdentityErasers(pool *pgxpool.Pool) []ports.DeletedUserDataEraser {
	return []ports.DeletedUserDataEraser{
		persistence.NewPostgresSearchHistoryRepository(pool),
		persistence.NewPostgresFavoritesRepository(pool),
		persistence.NewPostgresEventStore(pool, clock.Now),
	}
}

func sweepDeletedIdentities(t *testing.T, pool *pgxpool.Pool) int64 {
	t.Helper()
	var erased int64
	for _, eraser := range deletedIdentityErasers(pool) {
		rows, err := eraser.EraseRowsOfDeletedIdentities(t.Context())
		if err != nil {
			t.Fatalf("EraseRowsOfDeletedIdentities: %v", err)
		}
		erased += rows
	}
	return erased
}

func TestDeletedIdentitySweep_ErasesAGoneAccountAndKeepsALiveOne(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	standUpIdentityStore(t, pool)
	deleted := ids.NewUserId(ids.Real())
	stillRegistered := ids.NewUserId(ids.Real())
	seedEveryDiscoveryTableFor(t, pool, deleted)
	seedEveryDiscoveryTableFor(t, pool, stillRegistered)
	adoptStoredOwners(t, pool)
	forgetIdentity(t, pool, deleted)

	erased := sweepDeletedIdentities(t, pool)

	if erased < 3 {
		t.Errorf("sweep erased %d rows, want at least 3 (one per discovery table)", erased)
	}
	if got := countStoredRows(t, pool, deleted); got != (storedRowsOf{}) {
		t.Errorf("the deleted account still has %+v stored, want every table empty", got)
	}
	want := storedRowsOf{history: 1, favorites: 1, events: 1}
	if got := countStoredRows(t, pool, stillRegistered); got != want {
		t.Errorf("the live account has %+v stored, want %+v (untouched)", got, want)
	}
}

func TestDeletedIdentitySweep_KeepsTheSystemIdentitysServerEmittedRows(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	standUpIdentityStore(t, pool)
	system := ids.SystemUserId()
	deleted := ids.NewUserId(ids.Real())
	seedEveryDiscoveryTableFor(t, pool, system)
	seedEveryDiscoveryTableFor(t, pool, ids.NewUserId(ids.Real()))
	seedEveryDiscoveryTableFor(t, pool, deleted)
	adoptStoredOwners(t, pool)
	forgetIdentity(t, pool, system)
	forgetIdentity(t, pool, deleted)

	erased := sweepDeletedIdentities(t, pool)

	if erased != 3 {
		t.Fatalf("sweep erased %d rows, want 3 (the deleted account's, and only those)", erased)
	}
	want := storedRowsOf{history: 1, favorites: 1, events: 1}
	if got := countStoredRows(t, pool, system); got != want {
		t.Errorf("system identity rows = %+v, want %+v (never a deleted account)", got, want)
	}
}

func TestDeletedIdentitySweep_AnEmptyIdentityStoreErasesNothing(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	standUpIdentityStore(t, pool)
	owner := ids.NewUserId(ids.Real())
	seedEveryDiscoveryTableFor(t, pool, owner)

	erased := sweepDeletedIdentities(t, pool)

	if erased != 0 {
		t.Errorf("sweep erased %d rows against an identity store showing no identities, want 0", erased)
	}
	want := storedRowsOf{history: 1, favorites: 1, events: 1}
	if got := countStoredRows(t, pool, owner); got != want {
		t.Errorf("stored rows = %+v, want %+v (nothing erased)", got, want)
	}
}

func TestDeletedIdentitySweep_AnUnreadableIdentityStoreIsNotEveryAccountDeleted(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	var existing *string
	if err := pool.QueryRow(t.Context(),
		`SELECT to_regclass('auth.users')::text`).Scan(&existing); err != nil {
		t.Fatalf("look up the identity store: %v", err)
	}
	if existing != nil {
		t.Skip("auth.users exists here; the unreadable case cannot be reached")
	}
	owner := ids.NewUserId(ids.Real())
	seedEveryDiscoveryTableFor(t, pool, owner)

	for _, eraser := range deletedIdentityErasers(pool) {
		erased, err := eraser.EraseRowsOfDeletedIdentities(t.Context())
		if !errors.Is(err, domain.ErrIdentityStoreUnavailable) {
			t.Errorf("error = %v, want one satisfying ErrIdentityStoreUnavailable", err)
		}
		if erased != 0 {
			t.Errorf("erased = %d with no identity store to read, want 0", erased)
		}
	}
	want := storedRowsOf{history: 1, favorites: 1, events: 1}
	if got := countStoredRows(t, pool, owner); got != want {
		t.Errorf("stored rows = %+v, want %+v (nothing erased)", got, want)
	}
}

func TestMigrations_NoTableKeepsPerUserSearchClicks(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)

	var found *string
	if err := pool.QueryRow(t.Context(),
		`SELECT to_regclass('discovery_search_clicks')::text`).Scan(&found); err != nil {
		t.Fatalf("look up discovery_search_clicks: %v", err)
	}
	if found != nil {
		t.Errorf("discovery_search_clicks still exists as %q; no writer and no erase path covers it", *found)
	}
}
