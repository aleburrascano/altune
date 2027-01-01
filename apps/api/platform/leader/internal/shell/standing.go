package shell

import (
	"altune/api/platform/leader/internal/core"
	"altune/api/platform/leader/internal/ports"
	"time"
)

type standing interface {
	leadership() core.Leadership
	heldSession() ports.LockSession
	next(to core.Leadership, won ports.LockSession) (standing, moved)
}

type moved uint8

const (
	stayed moved = iota
	termBegan
	termEnded
	holdLost
	termEndedAndHoldLost
)

func (m moved) began() bool { return m == termBegan }

func (m moved) ended() bool { return m == termEnded || m == termEndedAndHoldLost }

func (m moved) lostHold() bool { return m == holdLost || m == termEndedAndHoldLost }

type hold struct {
	session   ports.LockSession
	heldSince time.Time
}

type standby struct{}

type settling struct{ hold }

type leading struct {
	hold
	term *term
}

func (standby) leadership() core.Leadership { return core.Leadership{} }

func (s settling) leadership() core.Leadership { return core.SettlingSince(s.heldSince) }

func (l leading) leadership() core.Leadership { return core.LeadingSince(l.heldSince) }

func (s standby) next(to core.Leadership, won ports.LockSession) (standing, moved) {
	if to.Phase() != core.Settling {
		return s, stayed
	}
	return settling{hold{session: won, heldSince: to.HeldSince()}}, stayed
}

func (s settling) next(to core.Leadership, _ ports.LockSession) (standing, moved) {
	switch to.Phase() {
	case core.Standby:
		return standby{}, holdLost
	case core.Settling:
		return s, stayed
	case core.Leading:
		return leading{hold: s.hold, term: newTerm()}, termBegan
	}
	return s, stayed
}

func (l leading) next(to core.Leadership, _ ports.LockSession) (standing, moved) {
	switch to.Phase() {
	case core.Standby:
		l.term.end()
		return standby{}, termEndedAndHoldLost
	case core.Settling:
		l.term.end()
		return settling{l.hold}, termEnded
	case core.Leading:
		return l, stayed
	}
	return l, stayed
}

func (standby) heldSession() ports.LockSession { return nil }

func (h hold) heldSession() ports.LockSession { return h.session }
