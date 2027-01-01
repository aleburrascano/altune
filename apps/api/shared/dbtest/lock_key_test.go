package dbtest_test

import (
	"altune/api/shared/database"
	"altune/api/shared/dbtest"
	"testing"
)

func TestLockKey_IsTheSameWithinATestAndDiffersBetweenTests(t *testing.T) {
	keys := map[string]database.LockKey{}
	for _, name := range []string{"first", "second"} {
		t.Run(name, func(t *testing.T) {
			key := dbtest.LockKey(t)
			if again := dbtest.LockKey(t); again != key || key <= 0 {
				t.Fatalf("LockKey gave %d, then %d, want one key above zero for the whole test", key, again)
			}
			keys[name] = key
		})
	}
	if keys["first"] == keys["second"] {
		t.Fatalf("two tests of one process got the same lock key %d", keys["first"])
	}
}

func TestTerminateLockHolder_EndsTheBackendThatHoldsTheKeyAndFreesIt(t *testing.T) {
	pool := dbtest.Pool(t)
	key := dbtest.LockKey(t)
	holder, err := pool.Acquire(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer holder.Release()
	if _, err := holder.Exec(t.Context(), "select pg_advisory_lock($1)", key); err != nil {
		t.Fatal(err)
	}

	dbtest.TerminateLockHolder(t, pool, key)

	if err := holder.Ping(t.Context()); err == nil {
		t.Error("the holder's connection still answers after its backend was ended")
	}
	var won bool
	if err := pool.QueryRow(t.Context(), "select pg_try_advisory_lock($1)", key).Scan(&won); err != nil || !won {
		t.Fatalf("a rival's try of lock %d after the holder was ended = %v, %v, want true, nil", key, won, err)
	}
}
