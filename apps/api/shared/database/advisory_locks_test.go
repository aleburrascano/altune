package database_test

import (
	"altune/api/shared/database"
	"altune/api/shared/dbtest"
	"context"
	"strings"
	"testing"
)

func TestAdvisoryLocks_SessionLocksPingsUnlocksAndNamesWhatFailsOnceReleased(t *testing.T) {
	dbtest.RequireIntegration(t)
	ctx := t.Context()
	session, err := database.NewAdvisoryLocks(dbtest.Pool(t)).Acquire(ctx)
	if err != nil {
		t.Fatalf("Acquire = %v", err)
	}
	const key = int64(7_410_001)

	won, err := session.TryAdvisoryLock(ctx, key)
	if err != nil || !won {
		t.Fatalf("TryAdvisoryLock = %v, %v, want true, nil", won, err)
	}
	if err := session.Ping(ctx); err != nil {
		t.Fatalf("Ping = %v, want nil", err)
	}
	if err := session.AdvisoryUnlock(ctx, key); err != nil {
		t.Fatalf("AdvisoryUnlock = %v, want nil", err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if err := session.Ping(cancelled); err == nil || !strings.Contains(err.Error(), "ping the lock connection") {
		t.Errorf("Ping on a cancelled context = %v, want an error naming the ping", err)
	}
	if err := session.AdvisoryUnlock(cancelled, key); err == nil || !strings.Contains(err.Error(), "advisory unlock") {
		t.Errorf("AdvisoryUnlock on a cancelled context = %v, want an error naming the unlock", err)
	}
	if _, err := session.TryAdvisoryLock(cancelled, key); err == nil || !strings.Contains(err.Error(), "try advisory lock") {
		t.Errorf("TryAdvisoryLock on a cancelled context = %v, want an error naming the lock", err)
	}
	session.Release()
}

func TestAdvisoryLocks_DiscardEndsTheSessionSoItsLockFrees(t *testing.T) {
	dbtest.RequireIntegration(t)
	ctx := t.Context()
	pool := dbtest.Pool(t)
	const key = int64(7_410_002)
	holder, err := database.NewAdvisoryLocks(pool).Acquire(ctx)
	if err != nil {
		t.Fatalf("Acquire = %v", err)
	}
	if won, err := holder.TryAdvisoryLock(ctx, key); err != nil || !won {
		t.Fatalf("TryAdvisoryLock = %v, %v, want true, nil", won, err)
	}

	if err := holder.Discard(ctx); err != nil {
		t.Fatalf("Discard = %v, want nil", err)
	}

	rival, err := database.NewAdvisoryLocks(pool).Acquire(ctx)
	if err != nil {
		t.Fatalf("Acquire = %v", err)
	}
	defer rival.Release()
	won, err := rival.TryAdvisoryLock(ctx, key)
	if err != nil || !won {
		t.Fatalf("a rival's TryAdvisoryLock after Discard = %v, %v, want true, nil: the discarded session kept lock %d", won, err, key)
	}
	if err := rival.AdvisoryUnlock(ctx, key); err != nil {
		t.Fatalf("AdvisoryUnlock = %v", err)
	}
}

func TestAdvisoryLocks_UnlockOfAKeyTheSessionDoesNotHoldIsAnError(t *testing.T) {
	dbtest.RequireIntegration(t)
	ctx := t.Context()
	session, err := database.NewAdvisoryLocks(dbtest.Pool(t)).Acquire(ctx)
	if err != nil {
		t.Fatalf("Acquire = %v", err)
	}
	defer session.Release()
	const key = int64(7_410_003)

	err = session.AdvisoryUnlock(ctx, key)

	if err == nil || !strings.Contains(err.Error(), "advisory unlock 7410003") || !strings.Contains(err.Error(), "did not hold") {
		t.Fatalf("AdvisoryUnlock(%d) of a key the session never locked = %v, want an error naming the key and saying the session did not hold it", key, err)
	}
}
