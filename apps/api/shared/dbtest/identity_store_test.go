package dbtest_test

import (
	"altune/api/shared/dbtest"
	"testing"

	"github.com/google/uuid"
)

func TestTxWithIdentityStore_PublishesRegisteredAccountsThroughTheView(t *testing.T) {
	dbtest.RequireIntegration(t)
	tx := dbtest.TxWithIdentityStore(t)
	account := uuid.New()
	if _, err := tx.Exec(t.Context(), `INSERT INTO auth.users (id) VALUES ($1)`, account); err != nil {
		t.Fatalf("register an account: %v", err)
	}

	var seen uuid.UUID
	if err := tx.QueryRow(t.Context(), `SELECT id FROM auth_user_ids`).Scan(&seen); err != nil {
		t.Fatalf("read the identity view: %v", err)
	}

	if seen != account {
		t.Errorf("auth_user_ids holds %s, want the registered account %s", seen, account)
	}
}
