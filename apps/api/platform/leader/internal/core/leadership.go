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
)

type Leadership struct {
	interval  Interval
	phase     Phase
	heldSince time.Time
}

func NewLeadership(interval Interval) Leadership { return Leadership{interval: interval} }

func (l Leadership) Phase() Phase { return l.phase }

func (l Leadership) Holding() bool { return l.phase != Standby }

func (l Leadership) Next(ev Event, at time.Time) Leadership {
	switch ev {
	case Won:
		return l.won(at)
	case Verified:
		return l.verified(at)
	case Lost:
		return NewLeadership(l.interval)
	}
	return l
}

func (l Leadership) won(at time.Time) Leadership {
	if l.phase != Standby {
		return l
	}
	return Leadership{interval: l.interval, phase: Settling, heldSince: at}
}

func (l Leadership) verified(at time.Time) Leadership {
	if l.phase != Settling || at.Sub(l.heldSince) < l.interval.Settle() {
		return l
	}
	return Leadership{interval: l.interval, phase: Leading, heldSince: l.heldSince}
}
