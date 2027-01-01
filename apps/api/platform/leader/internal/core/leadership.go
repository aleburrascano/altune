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
	phase     Phase
	heldSince time.Time
}

func (l Leadership) Phase() Phase { return l.phase }

func (l Leadership) Holding() bool { return l.phase != Standby }

func Next(l Leadership, ev Event, at time.Time, interval Interval) Leadership {
	switch ev {
	case Won:
		return won(l, at)
	case Verified:
		return verified(l, at, interval)
	case Lost:
		return Leadership{}
	}
	return l
}

func won(l Leadership, at time.Time) Leadership {
	if l.phase != Standby {
		return l
	}
	return Leadership{phase: Settling, heldSince: at}
}

func verified(l Leadership, at time.Time, interval Interval) Leadership {
	if l.phase != Settling || at.Sub(l.heldSince) < interval.Settle() {
		return l
	}
	return Leadership{phase: Leading, heldSince: l.heldSince}
}
