package shell

import (
	"altune/api/platform/leader/internal/core"
	"altune/api/platform/leader/internal/ports"
	"time"
)

type standing interface {
	leadership() core.Leadership
	next(to core.Leadership, won ports.LockSession) (standing, moved)
}

type moved struct {
	began    bool
	ended    bool
	detached ports.LockSession
}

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
		return s, moved{}
	}
	return settling{hold{session: won, heldSince: to.HeldSince()}}, moved{}
}

func (s settling) next(to core.Leadership, _ ports.LockSession) (standing, moved) {
	switch to.Phase() {
	case core.Standby:
		return standby{}, moved{detached: s.session}
	case core.Settling:
		return s, moved{}
	case core.Leading:
		return leading{hold: s.hold, term: newTerm()}, moved{began: true}
	}
	return s, moved{}
}

func (l leading) next(to core.Leadership, _ ports.LockSession) (standing, moved) {
	switch to.Phase() {
	case core.Standby:
		l.term.end()
		return standby{}, moved{ended: true, detached: l.session}
	case core.Settling:
		l.term.end()
		return settling{l.hold}, moved{ended: true}
	case core.Leading:
		return l, moved{}
	}
	return l, moved{}
}

func sessionOf(s standing) ports.LockSession {
	switch s := s.(type) {
	case settling:
		return s.session
	case leading:
		return s.session
	}
	return nil
}
