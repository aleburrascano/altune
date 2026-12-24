package core

import (
	"strconv"
	"time"
)

type OutcomeDelta struct {
	Hour     time.Time
	Route    string
	Count2xx uint64
	Count4xx uint64
	Count5xx uint64
	SumMs    uint64
	Buckets  map[string]uint64
	Reasons  map[string]uint64
}

func (d *OutcomeDelta) Merge(from OutcomeDelta) {
	d.Count2xx += from.Count2xx
	d.Count4xx += from.Count4xx
	d.Count5xx += from.Count5xx
	d.SumMs += from.SumMs
	for label, n := range from.Buckets {
		d.Buckets[label] += n
	}
	for reason, n := range from.Reasons {
		d.Reasons[reason] += n
	}
}

type OutcomeQuery struct {
	Route     string
	NotStatus int
	NotReason string
	Since     time.Time
	Until     time.Time
}

type OutcomeCounts struct {
	Total uint64
	Bad   uint64
}

func (c OutcomeCounts) Good() uint64 {
	return c.Total - min(c.Bad, c.Total)
}

func StatusReason(status int) string {
	return "status_" + strconv.Itoa(status)
}

func (q OutcomeQuery) BadReason() string {
	if q.NotReason != "" {
		return q.NotReason
	}
	return StatusReason(q.NotStatus)
}

func HourOf(t time.Time) time.Time {
	return t.UTC().Truncate(time.Hour)
}
