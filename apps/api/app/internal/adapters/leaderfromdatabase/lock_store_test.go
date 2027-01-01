package leaderfromdatabase_test

import (
	"altune/api/app/internal/adapters/leaderfromdatabase"
	"altune/api/platform/leader"
	"altune/api/platform/leader/leadertest"
	"altune/api/shared/database"
	"altune/api/shared/dbtest"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestLockStore_KeepsTheLockStoreContract(t *testing.T) {
	dbtest.RequireIntegration(t)
	leadertest.LockStoreContract(t, func(t *testing.T) leadertest.LockStoreUnderTest {
		pool := dbtest.Pool(t)
		key := dbtest.LockKey(t)
		return leadertest.LockStoreUnderTest{
			Locks:      leaderfromdatabase.NewLockStore(database.NewAdvisoryLocks(pool)),
			Key:        leader.LockKey(key),
			EndSession: func(t *testing.T) { dbtest.TerminateLockHolder(t, pool, key) },
		}
	})
}

func checkNoDriverError(t *testing.T, call string, err error, says string) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s = nil, want an error", call)
	}
	if errors.As(err, new(*pgconn.PgError)) {
		t.Errorf("%s = %v, a *pgconn.PgError the leader can reach, want the store's own error", call, err)
	}
	if !strings.Contains(err.Error(), says) {
		t.Errorf("%s = %v, want it to say %q", call, err, says)
	}
}

func TestLockStore_NoDriverErrorLeavesTheStoreAndEachErrorNamesItsCallAndKey(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)

	t.Run("acquire", func(t *testing.T) {
		config := pool.Config().Copy()
		config.ConnConfig.Database = "no_such_database_for_the_lock_store"
		unreachable, err := pgxpool.NewWithConfig(t.Context(), config)
		if err != nil {
			t.Fatalf("pgxpool.NewWithConfig = %v", err)
		}
		defer unreachable.Close()
		key := dbtest.LockKey(t)

		session, err := leaderfromdatabase.NewLockStore(database.NewAdvisoryLocks(unreachable)).Acquire(t.Context(), leader.LockKey(key))

		if session != nil {
			t.Errorf("Acquire on a database that does not exist handed back a session %v, want none", session)
		}
		checkNoDriverError(t, "Acquire on a database that does not exist", err, fmt.Sprintf("lock store: acquire key %d: ", key))
	})

	calls := []struct {
		name string
		says string
		call func(context.Context, leader.LockSession) error
	}{
		{"TryLock", "try advisory lock %d", func(ctx context.Context, s leader.LockSession) error { _, err := s.TryLock(ctx); return err }},
		{"CheckHeld", "check advisory lock %d", func(ctx context.Context, s leader.LockSession) error { return s.CheckHeld(ctx) }},
		{"Unlock", "advisory unlock %d", func(ctx context.Context, s leader.LockSession) error { return s.Unlock(ctx) }},
	}
	for _, c := range calls {
		t.Run(c.name, func(t *testing.T) {
			key := dbtest.LockKey(t)
			session, err := leaderfromdatabase.NewLockStore(database.NewAdvisoryLocks(pool)).Acquire(t.Context(), leader.LockKey(key))
			if err != nil {
				t.Fatalf("Acquire = %v", err)
			}
			defer func() { _ = session.Discard(t.Context()) }()
			if won, err := session.TryLock(t.Context()); err != nil || !won {
				t.Fatalf("TryLock = %v, %v, want true, nil", won, err)
			}
			dbtest.TerminateLockHolder(t, pool, key)

			err = c.call(t.Context(), session)

			checkNoDriverError(t, c.name+" on a session the server ended", err, fmt.Sprintf(c.says, key))
		})
	}
}
