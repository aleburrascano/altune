package dbtest

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

const acquisitionQueueLockKey int64 = 0x61637175

func ExclusiveAcquisitionQueue(t testing.TB, pool *pgxpool.Pool) (holderPID int) {
	t.Helper()
	return holdAdvisoryLock(t, pool, acquisitionQueueLockKey, "the acquisition queue")
}

func holdAdvisoryLock(t testing.TB, pool *pgxpool.Pool, key int64, what string) int {
	t.Helper()
	ctx := context.Background()
	conn, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatalf("acquire a connection for the lock on %s: %v", what, err)
	}
	pid := int(conn.Conn().PgConn().PID())
	if _, err := conn.Exec(ctx, "SELECT pg_advisory_lock($1)", key); err != nil {
		conn.Release()
		t.Fatalf("lock %s: %v", what, err)
	}
	t.Cleanup(func() { _ = conn.Hijack().Close(context.Background()) })
	return pid
}
