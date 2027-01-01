package core

import "time"

const settleIntervals = 2.5

type Interval struct{ length time.Duration }

func NewInterval(length time.Duration) (Interval, bool) {
	if length <= 0 {
		return Interval{}, false
	}
	return Interval{length: length}, true
}

func (i Interval) Duration() time.Duration { return i.length }

func (i Interval) Settle() time.Duration {
	return time.Duration(settleIntervals * float64(i.length))
}
