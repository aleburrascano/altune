package persistence_test

import (
	"altune/api/playback/internal/contracttest"
	"altune/api/shared/dbtest"
	"altune/api/shared/ids"
	"testing"

	"github.com/jackc/pgx/v5"
)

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
		tx := dbtest.TxWithIdentityStore(t)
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
