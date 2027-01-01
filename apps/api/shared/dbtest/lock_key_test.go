package dbtest_test

import (
	"altune/api/shared/dbtest"
	"testing"
)

func TestLockKey_IsTheSameWithinATestAndDiffersBetweenTests(t *testing.T) {
	keys := map[string]int64{}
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
