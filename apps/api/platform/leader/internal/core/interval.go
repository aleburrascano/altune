package core

import "time"

const MaxInterval = time.Hour

type Interval struct{ length time.Duration }

func NewInterval(length time.Duration) (Interval, bool) {
	if length <= 0 || length > MaxInterval {
		return Interval{}, false
	}
	return Interval{length: length}, true
}

func (i Interval) Duration() time.Duration { return i.length }

func (i Interval) Settle() time.Duration {
	return 2*i.length + (i.length+1)/2
}
