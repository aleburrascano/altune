package unreleased

import "time"

const (
	BuildLasts    = 7 * 24 * time.Hour
	PartialLasts  = time.Hour
	WantLasts     = 30 * 24 * time.Hour
	AskedLasts    = 24 * time.Hour
	NotReadyWait  = time.Hour
	BuildDeadline = 5 * time.Minute
	MaxTries      = 8
	firstBackoff  = time.Minute
	maxBackoff    = time.Hour
)

const backoffSpreadLow = 0.5

type State int

const (
	StateWanted State = iota + 1
	StateBuilt
	StateGivenUp
)

type Build struct {
	State       State
	Name        string
	Complete    bool
	RequestedAt time.Time
	BuiltAt     time.Time
	NextAt      time.Time
	Tries       int
}

func Wanted(now time.Time) Build {
	return Build{State: StateWanted, RequestedAt: now, NextAt: now}
}

func (b Build) Asked(now time.Time) Build {
	b.RequestedAt = now
	if b.State == StateGivenUp {
		b.State, b.Tries, b.NextAt = StateWanted, 0, now
	}
	return b
}

func (b Build) Unasked(now time.Time) bool {
	return !now.Before(b.RequestedAt.Add(AskedLasts))
}

func (b Build) Due(now time.Time) bool {
	return !now.Before(b.NextAt) && now.Before(b.RequestedAt.Add(WantLasts))
}

func (b Build) Pending(now time.Time) bool {
	switch b.State {
	case StateWanted:
		return true
	case StateBuilt:
		return !now.Before(b.BuiltAt.Add(b.lasts()))
	case StateGivenUp:
		return false
	}
	return false
}

func (b Build) lasts() time.Duration {
	if b.Complete {
		return BuildLasts
	}
	return PartialLasts
}

func (b Build) Built(name string, complete bool, now time.Time) Build {
	b.State, b.Name, b.Complete, b.BuiltAt, b.Tries = StateBuilt, name, complete, now, 0
	b.NextAt = now.Add(b.lasts())
	return b
}

func (b Build) Failed(now time.Time, jitter float64) Build {
	b.Tries++
	if b.Tries >= MaxTries {
		return b.givenUp(now)
	}
	wait := firstBackoff << (b.Tries - 1)
	wait = min(wait, maxBackoff)
	b.NextAt = now.Add(time.Duration(float64(wait) * (backoffSpreadLow + jitter)))
	return b
}

func (b Build) givenUp(now time.Time) Build {
	b.Tries, b.NextAt = 0, now.Add(BuildLasts)
	if b.State == StateWanted {
		b.State = StateGivenUp
	}
	return b
}

func (b Build) Undetailed(now time.Time) Build {
	b.Tries++
	if b.Tries >= MaxTries {
		return b.givenUp(now)
	}
	return b.Later(now.Add(NotReadyWait))
}

func (b Build) Later(at time.Time) Build {
	b.NextAt = at
	return b
}
