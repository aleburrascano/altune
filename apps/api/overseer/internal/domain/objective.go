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
	LastLiveAt time.Time
	Statuses   []SLOStatus
}
