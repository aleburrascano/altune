package leaderfromdatabase_test

import (
	"altune/api/app/internal/adapters/leaderfromdatabase"
	"altune/api/platform/leader"
	"altune/api/shared/database"
	"altune/api/shared/dbtest"
	"context"
	"strings"
	"testing"
)

func TestLockStore_GivesOneHolderTheKeyUntilItUnlocks(t *testing.T) {
	dbtest.RequireIntegration(t)
	ctx := t.Context()
	store := leaderfromdatabase.NewLockStore(database.NewAdvisoryLocks(dbtest.Pool(t)))
	key := leader.LockKey(dbtest.LockKey(t))
	holder, err := store.Acquire(ctx, key)
	if err != nil {
		t.Fatalf("Acquire = %v", err)
	}
	defer holder.Release()
	rival, err := store.Acquire(ctx, key)
	if err != nil {
		t.Fatalf("Acquire = %v", err)
	}
	defer rival.Release()

	if won, err := holder.TryLock(ctx); err != nil || !won {
		t.Fatalf("holder's lock = %v, %v, want true, nil", won, err)
	}
	if won, err := rival.TryLock(ctx); err != nil || won {
		t.Fatalf("rival's lock while held = %v, %v, want false, nil", won, err)
	}
	if err := holder.Unlock(ctx); err != nil {
		t.Fatalf("holder's unlock = %v", err)
	}
	if won, err := rival.TryLock(ctx); err != nil || !won {
		t.Fatalf("rival's lock after the unlock = %v, %v, want true, nil", won, err)
	}
	if err := rival.Unlock(ctx); err != nil {
		t.Fatalf("rival's unlock = %v", err)
	}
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
