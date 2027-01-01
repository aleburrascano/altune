package core

import (
	"fmt"
	"time"
)

const MaxInterval = time.Hour

type Interval struct{ length time.Duration }

func NewInterval(length time.Duration) (Interval, error) {
	if length <= 0 {
		return Interval{}, fmt.Errorf("%w (got %v)", ErrIntervalTooLow, length)
	}
	if length > MaxInterval {
		return Interval{}, fmt.Errorf("%w (got %v)", ErrIntervalTooHigh, length)
	}
	return Interval{length: length}, nil
}

func (i Interval) Duration() time.Duration { return i.length }

func (i Interval) Settle() time.Duration {
	return 2*i.length + (i.length+1)/2
}
