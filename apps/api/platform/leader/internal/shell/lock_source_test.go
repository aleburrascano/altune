package shell_test

import (
	"altune/api/platform/leader/internal/shell"
	"altune/api/shared/timingtest"
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

type hangingStore struct{}

func (hangingStore) acquire(ctx context.Context) (lockConn, error) {
	<-ctx.Done()
	return nil, ctx.Err()
}

func TestElection_PoolFailureIsLoggedAndCounted(t *testing.T) {
	logged := captureWarnings(t)

	e := runOneTick(t, &store{err: errors.New("pool exhausted"), acquired: newSignal()})

	if !strings.Contains(logged.String(), "leader.acquire_failed") {
		t.Errorf("a failed pool acquire emitted no warning, got: %q", logged.String())
	}
	if !strings.Contains(logged.String(), "pool exhausted") {
		t.Errorf("the acquire warning did not carry the cause, got: %q", logged.String())
	}
	if !strings.Contains(logged.String(), "stage=pool_acquire") || !strings.Contains(logged.String(), "key=8246113907441099") {
		t.Errorf("the acquire warning did not name the pool_acquire stage and the key, got: %q", logged.String())
	}
	if c := e.Counters(); c.Attempts != 1 || c.Failures != 1 || c.Contended != 0 || c.Wins != 0 {
		t.Errorf("counters = %+v, want one attempt counted as a failure, not as contention", c)
	}
}

func TestElection_StuckAcquireIsCutAtTheIntervalAndCounted(t *testing.T) {
	logged := captureWarnings(t)
	e := startElection(t, shell.AdaptLocks(hangingStore{}.acquire), fastInterval)

	timingtest.Until(t, 2*time.Second, "a hung pool acquire to be cut at its deadline and warned", func() bool {
		return e.Counters().Failures >= 1 && strings.Contains(logged.String(), "leader.acquire_failed")
	})

	if !strings.Contains(logged.String(), "stage=pool_acquire") || !strings.Contains(logged.String(), "deadline exceeded") {
		t.Errorf("the cut acquire was not warned as a pool_acquire deadline, got: %q", logged.String())
	}
}
