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

func (l Leadership) Next(ev Event, at time.Time, interval Interval) Leadership {
	switch ev {
	case Won:
		return l.won(at)
	case Verified:
		return l.verified(at, interval)
	case Lost:
		return Leadership{}
	case Halted:
		return l.halted()
	}
	return l
}

func (l Leadership) won(at time.Time) Leadership {
	if l.phase != Standby {
		return l
	}
	return SettlingSince(at)
}

func (l Leadership) verified(at time.Time, interval Interval) Leadership {
	if l.phase != Settling || at.Sub(l.heldSince) < interval.Settle() {
		return l
	}
	return LeadingSince(l.heldSince)
}

func (l Leadership) halted() Leadership {
	if l.phase != Leading {
		return l
	}
	return SettlingSince(l.heldSince)
}
