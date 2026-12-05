package domain

import (
	"math"
	"time"
)

const (
	SLOWindowDays       = 28
	FastBurnLongWindow  = time.Hour
	FastBurnShortWindow = FastBurnLongWindow / 12
	FastBurnBudgetShare = 0.02
	FastBurnMinTotal    = 20
	burnRounding        = 1e-9
)

type WindowCounts struct {
	Good  uint64
	Total uint64
}

func (c WindowCounts) Bad() uint64 {
	return c.Total - min(c.Good, c.Total)
}

func BurnRate(c WindowCounts, target float64) float64 {
	if c.Total == 0 {
		return 0
	}
	return float64(c.Bad()) / float64(c.Total) / (1 - target)
}

func FastBurnThreshold(target float64) float64 {
	workbook := FastBurnBudgetShare * SLOWindowDays * 24 * float64(time.Hour) / float64(FastBurnLongWindow)
	return math.Min(workbook, 1/(1-target))
}

func FastBurning(long, short WindowCounts, target float64) bool {
	if long.Total < FastBurnMinTotal || short.Total == 0 {
		return false
	}
	threshold := FastBurnThreshold(target)
	return BurnRate(long, target)+burnRounding >= threshold && BurnRate(short, target)+burnRounding >= threshold
}
