package domain

import "time"

type SLOState string

const (
	SLOStateOK            SLOState = "ok"
	SLOStateBurning       SLOState = "burning"
	SLOStatePendingEvents SLOState = "pending-events"
	SLOStateNotEvaluating SLOState = "not-evaluating"
	SLOStateStale         SLOState = "stale"
)

type SLOQueryRow struct {
	Platform   string
	AppVersion string
	Total      uint64
	Good       map[string]uint64
}

type SLODailyRow struct {
	SLO        string
	Platform   string
	AppVersion string
	Good       uint64
	Total      uint64
}

type SLODailyTotal struct {
	SLO   string
	Good  uint64
	Total uint64
}

type SLOStatus struct {
	Spec        SLOSpec
	Counts      WindowCounts
	Burn1h      float64
	Burn24h     float64
	State       SLOState
	EvaluatedAt time.Time
}

type SLOReport struct {
	Evaluating         bool
	Statuses           []SLOStatus
	LiveInterval       time.Duration
	SlowestQuery       SLOQueryID
	SlowestQueryTook   time.Duration
	LastLiveAt         time.Time
	LastRollupAt       time.Time
	LiveCadenceLowered bool
}

func Attainment(c WindowCounts) (float64, bool) {
	if c.Total == 0 {
		return 0, false
	}
	return float64(c.Total-c.Bad()) / float64(c.Total), true
}

func BudgetRemaining(c WindowCounts, target float64) (float64, bool) {
	if c.Total == 0 {
		return 0, false
	}
	return 1 - BurnRate(c, target), true
}

func NotEvaluatingReport(specs []SLOSpec) SLOReport {
	statuses := make([]SLOStatus, 0, len(specs))
	for _, spec := range specs {
		state := SLOStateNotEvaluating
		if HasPendingEvents(spec) {
			state = SLOStatePendingEvents
		}
		statuses = append(statuses, SLOStatus{Spec: spec, State: state})
	}
	return SLOReport{Statuses: statuses}
}
