package shell_test

import (
	"altune/api/platform/leader"
	"altune/api/shared/telemetry"
	"testing"
	"testing/synctest"
)

func TestElection_WinningTheLockIsCountedAndHeldUntilShutdown(t *testing.T) {
	session := newSession()
	e, hand := startOnAManualClock(t, storeOf(session).locks())

	hand.shutdown(t, e, t.Context())

	if c := e.Counters(); c.Attempts != 1 || c.Wins != 1 || c.Contended != 0 || c.Failures != 0 {
		t.Errorf("counters = %+v, want one attempt counted as a win", c)
	}
	if _, unlocked, released, _ := session.state(); !unlocked || !released {
		t.Error("shutdown did not unlock and hand back the session it won")
	}
}

func TestElection_CountsInTheRegistryItIsHanded(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		metrics := telemetry.NewRegistry()
		session := newSession()
		session.lockLost = true

		e := runOneTick(t, storeOf(session), func(d *leader.Deps) { d.Metrics = metrics })

		attempts, contended := metrics.Counter("leader_attempts_total").Value(), metrics.Counter("leader_contended_total").Value()
		if attempts != 1 || contended != 1 {
			t.Errorf("the handed registry counted %d attempts and %d lost races, want 1 and 1", attempts, contended)
		}
		if got, want := e.Counters(), (leader.Counters{Attempts: 1, Contended: 1}); got != want {
			t.Errorf("Counters() = %+v, want %+v read back from the registry", got, want)
		}
	})
}
