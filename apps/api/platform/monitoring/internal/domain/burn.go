package domain

import (
	"math"
	"time"
)

const (
	SLOWindowDays = 28
	burnRounding  = 1e-9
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

type BurnPolicy struct {
	Threshold float64
	Long      time.Duration
	Short     time.Duration
	MinTotal  uint64
	MinBad    uint64
}

func (p BurnPolicy) EffectiveThreshold(target float64) float64 {
	return math.Min(p.Threshold, 1/(1-target))
}

func (p BurnPolicy) Latch() time.Duration {
	return p.Long
}

func (p BurnPolicy) SampleRetention() time.Duration {
	return p.Long + time.Minute
}

func (p BurnPolicy) Burning(long, short WindowCounts, target float64) bool {
	if long.Total < p.MinTotal || long.Bad() < p.MinBad || short.Total == 0 {
		return false
	}
	threshold := p.EffectiveThreshold(target)
	return BurnRate(long, target)+burnRounding >= threshold && BurnRate(short, target)+burnRounding >= threshold
}
