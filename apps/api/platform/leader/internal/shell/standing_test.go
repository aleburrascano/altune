package shell_test

import (
	"altune/api/platform/leader/leadertest"
	"altune/api/shared/clock"
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestElection_WonLockSettlesBeforeLeadership(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const interval = 200 * time.Millisecond
		session := newSession()
		e := startElection(t, leadertest.Deps(storeOf(session).locks(), every(interval)))
		session.locked.wait(t, "winning the lock")
		won := clock.Now()

		if _, _, ok := e.LeaderContext(t.Context()); ok {
			t.Fatal("LeaderContext issued inside the settle window")
		}
		if !awaitLeader(t, e, 5*time.Second) {
			t.Fatal("election never settled into leadership after winning the lock")
		}

		if settled := clock.Now().Sub(won); settled <= predecessorDetectionIntervals*interval {
			t.Fatalf("leadership came %v after the lock, want longer than the predecessor's %v detection window", settled, predecessorDetectionIntervals*interval)
		}
		if !isLeader(t, e) {
			t.Fatal("a settled leader was refused a LeaderContext")
		}
	})
}

func TestElection_RegainsLeadershipAfterALostHold(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		session := newSession()
		e := startLeader(t, leadertest.Deps(storeOf(session).locks(), every(fastInterval)))
		session.fail(errors.New("session terminated"))
		session.releasedAt.wait(t, "releasing the dead session")

		session.heal()

		if !awaitLeader(t, e, 5*time.Second) || !isLeader(t, e) {
			t.Fatal("no second term after the lock was free again")
		}
		if c := e.Counters(); c.Wins != 2 || c.HoldsLost != 1 || c.TermEnds != 1 {
			t.Fatalf("counters = %+v, want a second win after one lost hold that ended one term", c)
		}
	})
}

func TestElection_AwaitAnswersALeaderAtOnceEvenOnAContextThatHasEnded(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		e := startLeader(t, leadertest.Deps(storeOf(newSession()).locks(), every(fastInterval)))
		ended, cancel := context.WithCancel(t.Context())
		cancel()

		for call := range 20 {
			if !e.Await(ended) {
				t.Fatalf("Await call %d on a leader with an ended context = false, want true: it leads now", call+1)
			}
		}
	})
}

func TestElection_AwaitWaitsForTheNextTermOnceATermHasEnded(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		session := newSession()
		e := startLeader(t, leadertest.Deps(storeOf(session).locks(), every(fastInterval)))
		session.fail(errors.New("session terminated"))
		session.releasedAt.wait(t, "releasing the dead session")

		if awaitLeader(t, e, time.Second) {
			t.Fatal("Await said leader after the term ended, while LeaderContext refuses")
		}
		session.heal()
		if !awaitLeader(t, e, 5*time.Second) {
			t.Fatal("Await did not see the second term")
		}
	})
}

func TestElection_WhenItsStartContextEndsTheTermEndsAndTheLockWaitsForShutdown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		session := newSession()
		e := newElection(t, leadertest.Deps(storeOf(session).locks(), every(fastInterval)))
		startCtx, stopServing := context.WithCancel(t.Context())
		e.Start(startCtx)
		if !awaitLeader(t, e, time.Minute) {
			t.Fatal("election never settled into leadership")
		}
		job, release, ok := e.LeaderContext(t.Context())
		if !ok {
			t.Fatal("the leader was refused a LeaderContext")
		}
		defer release()

		stopServing()
		synctest.Wait()

		if job.Err() == nil || !errors.Is(context.Cause(job), leadertest.ErrLeadershipLost) {
			t.Errorf("a job context still runs after the loop that verifies the lock stopped: err %v, cause %v", job.Err(), context.Cause(job))
		}
		if isLeader(t, e) {
			t.Error("LeaderContext is still granted after the loop that verifies the lock stopped")
		}
		if calls := session.callsMade(); calls.unlocks != 0 {
			t.Errorf("the lock was given back before Shutdown: %+v", calls)
		}
		e.Shutdown(t.Context())
		if calls := session.callsMade(); calls.unlocks != 1 || calls.releases != 1 {
			t.Errorf("Shutdown after the loop stopped made %+v, want one unlock and one release", calls)
		}
	})
}
