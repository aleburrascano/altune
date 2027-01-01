package shell_test

import (
	"altune/api/platform/leader/internal/core"
	"altune/api/platform/leader/internal/ports"
	"altune/api/platform/leader/internal/shell"
	"errors"
	"testing"
	"time"
)

var (
	phaseWonAt    = time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	phaseInterval = mustPhaseInterval(time.Second)
	settled       = phaseWonAt.Add(phaseInterval.Settle())
)

func mustPhaseInterval(length time.Duration) core.Interval {
	i, err := core.NewInterval(length)
	if err != nil {
		panic(err)
	}
	return i
}

func won() shell.Move { return shell.Move{Event: core.Won, At: phaseWonAt} }

func leadUp() []shell.Move { return []shell.Move{won(), {Event: core.Verified, At: settled}} }

func then(before []shell.Move, ev core.Event, at time.Time) []shell.Move {
	return append(before, shell.Move{Event: ev, At: at})
}

type wantStep struct {
	phase    core.Phase
	holds    bool
	began    bool
	ended    bool
	detached bool
	term     bool
}

func TestStanding_EveryPhaseChangeCarriesOnlyWhatItsPhaseHas(t *testing.T) {
	cases := []struct {
		name  string
		moves []shell.Move
		want  wantStep
	}{
		{"standby + Won settles with the won session", []shell.Move{won()}, wantStep{phase: core.Settling, holds: true}},
		{"standby + Verified stays standby", []shell.Move{{Event: core.Verified, At: settled}}, wantStep{phase: core.Standby}},
		{"standby + Lost stays standby", []shell.Move{{Event: core.Lost, At: settled}}, wantStep{phase: core.Standby}},
		{"standby + Halted stays standby", []shell.Move{{Event: core.Halted, At: settled}}, wantStep{phase: core.Standby}},
		{"settling + Won stays settling", then([]shell.Move{won()}, core.Won, settled), wantStep{phase: core.Settling, holds: true}},
		{"settling + Verified inside the window stays settling", then([]shell.Move{won()}, core.Verified, settled.Add(-time.Nanosecond)), wantStep{phase: core.Settling, holds: true}},
		{"settling + Verified at the window's end begins a term", leadUp(), wantStep{phase: core.Leading, holds: true, began: true, term: true}},
		{"settling + Lost detaches the session", then([]shell.Move{won()}, core.Lost, settled), wantStep{phase: core.Standby, detached: true}},
		{"settling + Halted stays settling", then([]shell.Move{won()}, core.Halted, settled), wantStep{phase: core.Settling, holds: true}},
		{"leading + Won keeps the term", then(leadUp(), core.Won, settled), wantStep{phase: core.Leading, holds: true, term: true}},
		{"leading + Verified keeps the term", then(leadUp(), core.Verified, settled.Add(time.Second)), wantStep{phase: core.Leading, holds: true, term: true}},
		{"leading + Lost ends the term and detaches the session", then(leadUp(), core.Lost, settled), wantStep{phase: core.Standby, ended: true, detached: true}},
		{"leading + Halted ends the term and keeps the session for release", then(leadUp(), core.Halted, settled), wantStep{phase: core.Settling, holds: true, ended: true}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			session := newSession()
			steps := shell.WalkPhases(t.Context(), phaseInterval, session, tc.moves...)
			checkStep(t, steps[len(steps)-1], session, tc.want)
			checkTermsOfEarlierSteps(t, steps)
		})
	}
}

func checkStep(t *testing.T, got shell.Step, session ports.LockSession, want wantStep) {
	t.Helper()
	if got.Phase != want.phase {
		t.Errorf("phase = %v, want %v", got.Phase, want.phase)
	}
	if holds := got.Session == session; holds != want.holds || (!want.holds && got.Session != nil) {
		t.Errorf("holds session %v (%v), want holding %v", holds, got.Session, want.holds)
	}
	if want.holds && !got.HeldSince.Equal(phaseWonAt) {
		t.Errorf("held since %v, want %v, when the lock was won", got.HeldSince, phaseWonAt)
	}
	if got.Began != want.began || got.Ended != want.ended {
		t.Errorf("began %v ended %v, want began %v ended %v", got.Began, got.Ended, want.began, want.ended)
	}
	if detached := got.Detached == session; detached != want.detached || (!want.detached && got.Detached != nil) {
		t.Errorf("detached %v (%v), want detached %v", detached, got.Detached, want.detached)
	}
	if hasTerm := got.TermJob != nil; hasTerm != want.term {
		t.Errorf("has a term %v, want %v", hasTerm, want.term)
	}
}

func checkTermsOfEarlierSteps(t *testing.T, steps []shell.Step) {
	t.Helper()
	last := steps[len(steps)-1]
	for i, step := range steps[:len(steps)-1] {
		if step.TermJob == nil {
			continue
		}
		cancelled := errors.Is(step.TermJob(), core.ErrLeadershipLost)
		if want := last.Ended; cancelled != want {
			t.Errorf("a job of the term of step %d: cancelled with ErrLeadershipLost %v, want %v (cause %v)", i, cancelled, want, step.TermJob())
		}
	}
}
