package core

import "time"

type Phase uint8

const (
	Standby Phase = iota
	Settling
	Leading
)

type Event uint8

const (
	Won Event = iota
	Verified
	Lost
	Halted
)

type Leadership struct {
	phase     Phase
	heldSince time.Time
}

func (l Leadership) Phase() Phase { return l.phase }

func (l Leadership) Holding() bool { return l.phase != Standby }

func (l Leadership) HeldSince() time.Time { return l.heldSince }

func SettlingSince(heldSince time.Time) Leadership {
	return Leadership{phase: Settling, heldSince: heldSince}
}

func LeadingSince(heldSince time.Time) Leadership {
	return Leadership{phase: Leading, heldSince: heldSince}
}

type guard uint8

const (
	always guard = iota
	settled
)

func (g guard) holds(l Leadership, at time.Time, interval Interval) bool {
	switch g {
	case always:
		return true
	case settled:
		return at.Sub(l.heldSince) >= interval.Settle()
	}
	return false
}

type move struct {
	from  Phase
	event Event
	guard guard
	to    Phase
}

var moves = [...]move{
	{from: Standby, event: Won, guard: always, to: Settling},
	{from: Settling, event: Verified, guard: settled, to: Leading},
	{from: Settling, event: Lost, guard: always, to: Standby},
	{from: Leading, event: Lost, guard: always, to: Standby},
	{from: Leading, event: Halted, guard: always, to: Settling},
	{from: Standby, event: Lost, guard: always, to: Standby},
}

func (l Leadership) Next(ev Event, at time.Time, interval Interval) Leadership {
	for _, m := range moves {
		if m.from == l.phase && m.event == ev && m.guard.holds(l, at, interval) {
			return l.enter(m.to, at)
		}
	}
	return l
}

func (l Leadership) enter(to Phase, at time.Time) Leadership {
	switch {
	case to == Standby:
		return Leadership{}
	case !l.Holding():
		return Leadership{phase: to, heldSince: at}
	}
	return Leadership{phase: to, heldSince: l.heldSince}
}
