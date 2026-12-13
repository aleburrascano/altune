package domain

import "time"

type SLOName string

type SLOFeature string

type SLOTier string

type SLOState string

type SLOStatus struct {
	Name            SLOName
	Feature         SLOFeature
	Tier            SLOTier
	Target          float64
	WindowDays      int
	Good            uint64
	Total           uint64
	Attainment      *float64
	BudgetRemaining *float64
	Burn1h          float64
	Burn24h         float64
	State           SLOState
	EvaluatedAt     time.Time
}

type SLOReport struct {
	Evaluating bool
	Cadence    SLOCadence
	Statuses   []SLOStatus
}

type SLOCadence struct {
	LastLive         time.Time
	LastRollup       time.Time
	Lowered          bool
	LiveInterval     time.Duration
	SlowestQuery     string
	SlowestQueryTook time.Duration
}

func (c SLOCadence) LiveStale(now time.Time, missedIntervals int) bool {
	if c.LastLive.IsZero() || c.LiveInterval <= 0 {
		return false
	}
	return now.Sub(c.LastLive) > time.Duration(missedIntervals)*c.LiveInterval
}
