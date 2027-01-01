package leadertest

import (
	"altune/api/platform/leader"
	"testing"
)

type LockStoreUnderTest struct {
	Locks      leader.LockStore
	Key        leader.LockKey
	EndSession func(t *testing.T)
}

func LockStoreContract(t *testing.T, newStore func(t *testing.T) LockStoreUnderTest) {
	t.Helper()
	contracts := []struct {
		name  string
		check func(*testing.T, LockStoreUnderTest)
	}{
		{"a lone session wins the key, holds it until it unlocks it, and then no longer holds it", contractALoneSessionWinsAndUnlocks},
		{"a second session loses while the key is held and wins once it is unlocked", contractASecondSessionWaitsForTheUnlock},
		{"unlocking a key the session does not hold is an error", contractUnlockingAKeyNotHeldIsAnError},
		{"once the session has ended, the check of the hold and the unlock fail and the key is free", contractAnEndedSessionFailsAndFreesTheKey},
		{"discarding a holding session frees the key for a rival", contractDiscardingAHoldingSessionFreesTheKey},
	}
	for _, c := range contracts {
		t.Run(c.name, func(t *testing.T) { c.check(t, newStore(t)) })
	}
}

func acquired(t *testing.T, s LockStoreUnderTest) leader.LockSession {
	t.Helper()
	session, err := s.Locks.Acquire(t.Context(), s.Key)
	if err != nil {
		t.Fatalf("Acquire(%d) = %v", s.Key, err)
	}
	return session
}

func mustWin(t *testing.T, session leader.LockSession, what string) {
	t.Helper()
	if won, err := session.TryLock(t.Context()); err != nil || !won {
		t.Fatalf("%s: TryLock = %v, %v, want true, nil", what, won, err)
	}
}

func mustUnlock(t *testing.T, session leader.LockSession, what string) {
	t.Helper()
	if err := session.Unlock(t.Context()); err != nil {
		t.Fatalf("%s: Unlock = %v, want nil", what, err)
	}
}

func contractALoneSessionWinsAndUnlocks(t *testing.T, s LockStoreUnderTest) {
	session := acquired(t, s)
	defer session.Release()

	mustWin(t, session, "a lone session")
	if err := session.CheckHeld(t.Context()); err != nil {
		t.Fatalf("CheckHeld while holding the key = %v, want nil", err)
	}
	mustUnlock(t, session, "the holder")
	if err := session.CheckHeld(t.Context()); err == nil {
		t.Errorf("CheckHeld after the session unlocked %d = nil, want an error: the connection lives but the key is free", s.Key)
	}
}

func contractASecondSessionWaitsForTheUnlock(t *testing.T, s LockStoreUnderTest) {
	holder, rival := acquired(t, s), acquired(t, s)
	defer holder.Release()
	defer rival.Release()

	mustWin(t, holder, "the holder")
	if won, err := rival.TryLock(t.Context()); err != nil || won {
		t.Fatalf("rival's TryLock while the key is held = %v, %v, want false, nil", won, err)
	}
	mustUnlock(t, holder, "the holder")
	mustWin(t, rival, "the rival after the holder unlocked")
	mustUnlock(t, rival, "the rival")
}

func contractUnlockingAKeyNotHeldIsAnError(t *testing.T, s LockStoreUnderTest) {
	session := acquired(t, s)
	defer session.Release()

	if err := session.Unlock(t.Context()); err == nil {
		t.Errorf("Unlock(%d) of a key the session never locked = nil, want an error", s.Key)
	}
	mustWin(t, session, "the session")
	mustUnlock(t, session, "the session")
	if err := session.Unlock(t.Context()); err == nil {
		t.Errorf("a second Unlock(%d) after the key was unlocked = nil, want an error", s.Key)
	}
}

func contractAnEndedSessionFailsAndFreesTheKey(t *testing.T, s LockStoreUnderTest) {
	holder := acquired(t, s)
	mustWin(t, holder, "the holder")

	s.EndSession(t)

	if err := holder.CheckHeld(t.Context()); err == nil {
		t.Errorf("CheckHeld after the session ended = nil, want an error")
	}
	if err := holder.Unlock(t.Context()); err == nil {
		t.Errorf("Unlock(%d) after the session ended = nil, want an error", s.Key)
	}
	if err := holder.Discard(t.Context()); err != nil {
		t.Errorf("Discard after the session ended = %v, want nil: closing a session that is already gone must not fail", err)
	}
	rival := acquired(t, s)
	defer rival.Release()
	mustWin(t, rival, "a rival after the holder's session ended")
	mustUnlock(t, rival, "the rival")
}

func contractDiscardingAHoldingSessionFreesTheKey(t *testing.T, s LockStoreUnderTest) {
	holder := acquired(t, s)
	mustWin(t, holder, "the holder")

	if err := holder.Discard(t.Context()); err != nil {
		t.Fatalf("Discard of the holding session = %v, want nil", err)
	}

	rival := acquired(t, s)
	defer rival.Release()
	if won, err := rival.TryLock(t.Context()); err != nil || !won {
		t.Fatalf("a rival's TryLock after the holder was discarded = %v, %v, want true, nil: the discarded session kept key %d", won, err, s.Key)
	}
	mustUnlock(t, rival, "the rival")
}
