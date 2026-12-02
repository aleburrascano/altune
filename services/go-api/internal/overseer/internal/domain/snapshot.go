package domain

import "time"

type State string

const (
	StateLive       State = "live"
	StateStale      State = "stale"
	StateSourceDown State = "source_down"
)

type Severity string

const (
	SeverityOK       Severity = "ok"
	SeverityWarn     Severity = "warn"
	SeverityCritical Severity = "critical"
)

func (s Severity) Worse(other Severity) bool {
	return severityRank(s) > severityRank(other)
}

func severityRank(s Severity) int {
	switch s {
	case SeverityCritical:
		return 2
	case SeverityWarn:
		return 1
	case SeverityOK:
		return 0
	default:
		return 0
	}
}

type BucketData interface {
	IsBucketData()
}

type Snapshot struct {
	ID        BucketID
	Title     string
	State     State
	Severity  Severity
	Headline  string
	Reason    string
	UpdatedAt time.Time
	Data      BucketData
	Spark     []SparkPoint
}

type SparkPoint struct {
	At time.Time
	V  float64
}

func StaleState(unreachable, haveData bool) State {
	switch {
	case unreachable:
		return StateSourceDown
	case haveData:
		return StateLive
	default:
		return StateStale
	}
}
