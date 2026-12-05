package domain

import (
	"time"
)

type EvalStatus struct {
	Enabled  bool
	Paused   bool
	State    string
	Score    *float64
	Baseline *float64
	LastRun  *time.Time
	Error    string
	Queries  []EvalQuery
}

type EvalQuery struct {
	Query    string
	Expect   string
	Passed   bool
	Position int
}

func (e EvalStatus) Scored() bool { return e.Score != nil }

func (e EvalStatus) Age(now time.Time) (time.Duration, bool) {
	if e.LastRun == nil {
		return 0, false
	}
	return now.Sub(*e.LastRun), true
}

func (e EvalStatus) StaleByAge(now time.Time, threshold time.Duration) bool {
	age, known := e.Age(now)
	return known && age > threshold
}

type AcquisitionStatus struct {
	InFlight      int
	Succeeded     uint64
	Failed        uint64
	Rejected      uint64
	QueueDepth    int
	QueueCapacity int
}

func (a AcquisitionStatus) SuccessRateSince(prev AcquisitionStatus) (float64, bool) {
	if a.Succeeded < prev.Succeeded || a.Failed < prev.Failed {
		return 0, false
	}
	succeeded := float64(a.Succeeded - prev.Succeeded)
	failed := float64(a.Failed - prev.Failed)
	return completedRate(succeeded, failed)
}

func completedRate(succeeded, failed float64) (float64, bool) {
	completed := succeeded + failed
	if completed == 0 {
		return 0, false
	}
	return succeeded / completed, true
}
