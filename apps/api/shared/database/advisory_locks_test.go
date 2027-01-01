package database_test

import (
	"altune/api/shared/database"
	"altune/api/shared/dbtest"
	"context"
	"fmt"
	"strings"
	"testing"
)

func TestAdvisoryLocks_SessionLocksPingsUnlocksAndNamesWhatFailsOnceReleased(t *testing.T) {
	dbtest.RequireIntegration(t)
	ctx := t.Context()
	key := database.LockKey(dbtest.LockKey(t))
	session, err := database.NewAdvisoryLocks(dbtest.Pool(t)).Acquire(ctx, key)
	if err != nil {
		t.Fatalf("Acquire = %v", err)
	}

	won, err := session.TryLock(ctx)
	if err != nil || !won {
		t.Fatalf("TryLock = %v, %v, want true, nil", won, err)
	}
	if err := session.Ping(ctx); err != nil {
		t.Fatalf("Ping = %v, want nil", err)
	}
	if err := session.CheckHeld(ctx); err != nil {
		t.Fatalf("CheckHeld while holding = %v, want nil", err)
	}
	if err := session.Unlock(ctx); err != nil {
		t.Fatalf("Unlock = %v, want nil", err)
	}
	if err := session.CheckHeld(ctx); err == nil || !strings.Contains(err.Error(), fmt.Sprintf("check advisory lock %d: the session does not hold the lock", key)) {
		t.Errorf("CheckHeld after the unlock, on a live connection = %v, want an error naming the key and saying the session does not hold it", err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if err := session.Ping(cancelled); err == nil || !strings.Contains(err.Error(), "ping the lock connection") {
		t.Errorf("Ping on a cancelled context = %v, want an error naming the ping", err)
	}
	if err := session.Unlock(cancelled); err == nil || !strings.Contains(err.Error(), "advisory unlock") {
		t.Errorf("Unlock on a cancelled context = %v, want an error naming the unlock", err)
	}
	if err := session.CheckHeld(cancelled); err == nil || !strings.Contains(err.Error(), "check advisory lock") {
		t.Errorf("CheckHeld on a cancelled context = %v, want an error naming the check", err)
	}
	if _, err := session.TryLock(cancelled); err == nil || !strings.Contains(err.Error(), "try advisory lock") {
		t.Errorf("TryLock on a cancelled context = %v, want an error naming the lock", err)
	}
	session.Release()
}

func TestAdvisoryLocks_DiscardEndsTheSessionSoItsLockFrees(t *testing.T) {
	dbtest.RequireIntegration(t)
	ctx := t.Context()
	pool := dbtest.Pool(t)
	key := database.LockKey(dbtest.LockKey(t))
	holder, err := database.NewAdvisoryLocks(pool).Acquire(ctx, key)
	if err != nil {
		t.Fatalf("Acquire = %v", err)
	}
	if won, err := holder.TryLock(ctx); err != nil || !won {
		t.Fatalf("TryLock = %v, %v, want true, nil", won, err)
	}

	if err := holder.Discard(ctx); err != nil {
		t.Fatalf("Discard = %v, want nil", err)
	}

	rival, err := database.NewAdvisoryLocks(pool).Acquire(ctx, key)
	if err != nil {
		t.Fatalf("Acquire = %v", err)
	}
	defer rival.Release()
	won, err := rival.TryLock(ctx)
	if err != nil || !won {
		t.Fatalf("a rival's TryLock after Discard = %v, %v, want true, nil: the discarded session kept lock %d", won, err, key)
	}
	if err := rival.Unlock(ctx); err != nil {
		t.Fatalf("Unlock = %v", err)
	}
}

func TestAdvisoryLocks_UnlockOfAKeyTheSessionDoesNotHoldIsAnError(t *testing.T) {
	dbtest.RequireIntegration(t)
	ctx := t.Context()
	key := database.LockKey(dbtest.LockKey(t))
	session, err := database.NewAdvisoryLocks(dbtest.Pool(t)).Acquire(ctx, key)
	if err != nil {
		t.Fatalf("Acquire = %v", err)
	}
	defer session.Release()

	err = session.Unlock(ctx)

	if err == nil || !strings.Contains(err.Error(), fmt.Sprintf("advisory unlock %d", key)) || !strings.Contains(err.Error(), "does not hold") {
		t.Fatalf("Unlock(%d) of a key the session never locked = %v, want an error naming the key and saying the session did not hold it", key, err)
	}
}
