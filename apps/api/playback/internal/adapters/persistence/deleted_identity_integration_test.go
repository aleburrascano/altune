package persistence_test

import (
	"altune/api/playback/internal/contracttest"
	"altune/api/shared/dbtest"
	"altune/api/shared/ids"
	"testing"

	"github.com/jackc/pgx/v5"
)

func identityStoreTx(t *testing.T) pgx.Tx {
	t.Helper()
	ctx := t.Context()
	tx := dbtest.Tx(t)

	var existing *string
	if err := tx.QueryRow(ctx, `SELECT to_regclass('auth.users')::text`).Scan(&existing); err != nil {
		t.Fatalf("look up the identity store: %v", err)
	}
	if existing != nil {
		t.Skip("auth.users is the real identity store here; this test will not write to it")
	}
	if _, err := tx.Exec(ctx, `CREATE SCHEMA auth; CREATE TABLE auth.users (id UUID PRIMARY KEY);
		CREATE VIEW public.auth_user_ids AS SELECT id FROM auth.users`); err != nil {
		t.Fatalf("create the identity store: %v", err)
	}
	return tx
}

func storeQueueOf(t *testing.T, tx pgx.Tx, owner ids.UserId) {
	t.Helper()
	_, err := tx.Exec(t.Context(),
		`INSERT INTO playback_queue_state (user_id, track_ids, source_id) VALUES ($1, $2, $3)`,
		owner.UUID(), []string{"a", "b"}, "search:mac demarco")
	if err != nil {
		t.Fatalf("store queue state: %v", err)
	}
}

func registerIdentity(t *testing.T, tx pgx.Tx, owner ids.UserId) {
	t.Helper()
	if _, err := tx.Exec(t.Context(), `INSERT INTO auth.users (id) VALUES ($1)`, owner.UUID()); err != nil {
		t.Fatalf("register identity: %v", err)
	}
}

func TestPostgresDeletedIdentityRepository_KeepsTheListerContract(t *testing.T) {
	dbtest.RequireIntegration(t)
	contracttest.DeletedUserDataListerContract(t, func(t *testing.T) contracttest.DeletedUserDataSubject {
		tx := identityStoreTx(t)
		if _, err := tx.Exec(t.Context(), `DELETE FROM playback_queue_state`); err != nil {
			t.Fatalf("clear queue states: %v", err)
		}
		return contracttest.DeletedUserDataSubject{
			Lister:     newDeletedIdentityRepo(t, tx),
			StoreQueue: func(t *testing.T, owner ids.UserId) { storeQueueOf(t, tx, owner) },
			Register:   func(t *testing.T, owner ids.UserId) { registerIdentity(t, tx, owner) },
		}
	})
}
