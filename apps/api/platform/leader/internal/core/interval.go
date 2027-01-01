package core

import (
	"fmt"
	"math"
	"time"
)

const (
	halfIntervalsPerSettle = 5

	maxInterval = time.Duration(math.MaxInt64) / halfIntervalsPerSettle * 2
)

type Interval struct{ length time.Duration }

func NewInterval(length time.Duration) (Interval, error) {
	if length <= 0 {
		return Interval{}, fmt.Errorf("%w (got %v)", ErrIntervalTooLow, length)
	}
	if length > maxInterval {
		return Interval{}, fmt.Errorf("%w (got %v)", ErrIntervalTooHigh, length)
	}
	return Interval{length: length}, nil
}

func (i Interval) Duration() time.Duration { return i.length }

func (i Interval) Settle() time.Duration {
	return halfIntervalsPerSettle/2*i.length + halfIntervalsPerSettle%2*((i.length+1)/2)
}
