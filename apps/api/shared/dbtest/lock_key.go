package dbtest

import (
	"altune/api/shared/database"
	"crypto/sha256"
	"encoding/binary"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

const terminateWaitMs = 5000

func LockKey(t testing.TB) database.LockKey {
	t.Helper()
	sum := sha256.Sum256([]byte(packageSchemaID() + "\x00" + t.Name()))
	return database.LockKey(binary.BigEndian.Uint64(sum[:8]) >> 1)
}

func TerminateLockHolder(t testing.TB, pool *pgxpool.Pool, key database.LockKey) {
	t.Helper()
	var ended bool
	err := pool.QueryRow(t.Context(), "select coalesce(bool_or(pg_terminate_backend(pid, $2)), false) from ("+database.AdvisoryLockHolders+") holders",
		int64(key), int64(terminateWaitMs)).Scan(&ended)
	if err != nil || !ended {
		t.Fatalf("could not end the backend that holds advisory lock %d within %dms (ended %v): %v", key, terminateWaitMs, ended, err)
	}
}
