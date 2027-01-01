package leaderfromdatabase_test

import (
	"altune/api/app/internal/adapters/leaderfromdatabase"
	"altune/api/platform/leader"
	"altune/api/platform/leader/leadertest"
	"altune/api/shared/database"
	"altune/api/shared/dbtest"
	"context"
	"strings"
	"testing"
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

func TestLockStore_NamesTheStoreWhenNoSessionCanBeHad(t *testing.T) {
	dbtest.RequireIntegration(t)
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	store := leaderfromdatabase.NewLockStore(database.NewAdvisoryLocks(dbtest.Pool(t)))

	session, err := store.Acquire(cancelled, leader.LockKey(dbtest.LockKey(t)))

	if session != nil || err == nil || !strings.HasPrefix(err.Error(), "lock store: acquire a connection for the advisory lock: ") {
		t.Fatalf("Acquire on a cancelled context = (%v, %v), want no session and an error naming the store and the acquire", session, err)
	}
}
