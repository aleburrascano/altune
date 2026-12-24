package unreleased

import "time"

const (
	BuildLasts   = 7 * 24 * time.Hour
	PartialLasts = time.Hour
	WantLasts    = 30 * 24 * time.Hour
	NotReadyWait = time.Hour
	MaxTries     = 8
)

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

func Wanted(now time.Time) Build { return Build{} }

func (b Build) Asked(now time.Time) Build { return Build{} }

func (b Build) Due(now time.Time) bool { return false }

func (b Build) Pending(now time.Time) bool { return false }

func (b Build) Built(name string, complete bool, now time.Time) Build { return Build{} }

func (b Build) Failed(now time.Time, jitter float64) Build { return Build{} }

func (b Build) Later(at time.Time) Build { return Build{} }
