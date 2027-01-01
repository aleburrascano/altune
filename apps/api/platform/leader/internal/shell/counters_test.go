package shell_test

import (
	"altune/api/platform/leader"
	"altune/api/platform/leader/leadertest"
	"altune/api/shared/telemetry"
	"errors"
	"testing"
	"testing/synctest"
)

func TestElection_WinningTheLockIsCountedAndHeldUntilShutdown(t *testing.T) {
	conn := newSession()
	e := newElection(t, leadertest.Deps(storeOf(conn).locks(), every(singleTick)))
	e.Start(t.Context())
	conn.locked.wait(t, "winning the lock")

	e.Shutdown(t.Context())

	if c := e.Counters(); c.Attempts != 1 || c.Wins != 1 || c.Contended != 0 || c.Failures != 0 {
		t.Errorf("counters = %+v, want one attempt counted as a win", c)
	}
	if _, unlocked, released, _ := conn.state(); !unlocked || !released {
		t.Error("shutdown did not unlock and return the connection it won")
	}
}

func TestElection_CountsWinsAndTermEnds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		conn := newSession()
		e := startLeader(t, leadertest.Deps(storeOf(conn).locks(), every(fastInterval)))

		conn.fail(errors.New("session terminated"))
		conn.releasedAt.wait(t, "releasing the dead session")
		e.Shutdown(t.Context())

		if c := e.Counters(); c.Wins != 1 || c.TermEnds != 1 || c.HoldsLost != 1 {
			t.Errorf("counters = %+v, want one win followed by one lost hold that ended the term", c)
		}
	})
}

func TestElection_CountsInTheRegistryItIsHanded(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		metrics := telemetry.NewRegistry()
		conn := newSession()
		conn.lockLost = true

		e := runOneTick(t, storeOf(conn), func(d *leader.Deps) { d.Metrics = metrics })

		attempts, contended := metrics.Counter("leader_attempts_total").Value(), metrics.Counter("leader_contended_total").Value()
		if attempts != 1 || contended != 1 {
			t.Errorf("the handed registry counted %d attempts and %d lost races, want 1 and 1", attempts, contended)
		}
		if got, want := e.Counters(), (leader.Counters{Attempts: 1, Contended: 1}); got != want {
			t.Errorf("Counters() = %+v, want %+v read back from the registry", got, want)
		}
	})
}
