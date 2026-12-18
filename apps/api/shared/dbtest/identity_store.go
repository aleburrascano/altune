package dbtest

import (
	"testing"

	"github.com/jackc/pgx/v5"
)

func TxWithIdentityStore(t testing.TB) pgx.Tx {
	t.Helper()
	tx := Tx(t)
	var existing *string
	if err := tx.QueryRow(t.Context(), `SELECT to_regclass('auth.users')::text`).Scan(&existing); err != nil {
		t.Fatalf("look up the identity store: %v", err)
	}
	if existing != nil {
		t.Skip("auth.users is the real identity store here; this test will not write to it")
	}
	if _, err := tx.Exec(t.Context(), `CREATE SCHEMA auth; CREATE TABLE auth.users (id UUID PRIMARY KEY);
		CREATE VIEW public.auth_user_ids AS SELECT id FROM auth.users`); err != nil {
		t.Fatalf("create the identity store: %v", err)
	}
	return tx
}
