package shell

import (
	"altune/api/platform/leader/internal/core"
	"altune/api/platform/leader/internal/ports"
	"context"
	"time"
)

type Move struct {
	Event core.Event
	At    time.Time
}

type Step struct {
	Phase     core.Phase
	HeldSince time.Time
	Session   ports.LockSession
	Began     bool
	Ended     bool
	Detached  ports.LockSession
	TermJob   func() error
}

func WalkPhases(parent context.Context, interval core.Interval, won ports.LockSession, moves ...Move) []Step {
	var s standing = standby{}
	steps := make([]Step, 0, len(moves))
	for _, mv := range moves {
		next, m := s.next(s.leadership().Next(mv.Event, mv.At, interval), won)
		s = next
		step := Step{
			Phase:     s.leadership().Phase(),
			HeldSince: s.leadership().HeldSince(),
			Session:   sessionOf(s),
			Began:     m.began,
			Ended:     m.ended,
			Detached:  m.detached,
		}
		if l, leads := s.(leading); leads {
			job, _, _ := l.term.issue(parent)
			step.TermJob = func() error { return context.Cause(job) }
		}
		steps = append(steps, step)
	}
	return steps
}
