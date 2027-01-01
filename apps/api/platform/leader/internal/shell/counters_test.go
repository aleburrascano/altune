package shell_test

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestElection_WinningTheLockIsCountedAndHeldUntilShutdown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		conn := newSession()

		e := runOneTick(t, storeOf(conn))

		if c := e.Counters(); c.Attempts != 1 || c.Wins != 1 || c.Contended != 0 || c.Failures != 0 {
			t.Errorf("counters = %+v, want one attempt counted as a win", c)
		}
		if _, unlocked, released, _ := conn.state(); !unlocked || !released {
			t.Error("shutdown did not unlock and return the connection it won")
		}
	})
}

func TestElection_CountsWinsAndTermEnds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		conn := newSession()
		e := startLeader(t, storeOf(conn).locks(), fastInterval)

		conn.fail(errors.New("session terminated"))
		conn.releasedAt.wait(t, 2*time.Second, "releasing the dead session")
		e.Shutdown(t.Context())

		if c := e.Counters(); c.Wins != 1 || c.TermEnds != 1 || c.HoldsLost != 1 {
			t.Errorf("counters = %+v, want one win followed by one lost hold that ended the term", c)
		}
	})
}
