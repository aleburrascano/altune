package domain

import (
	"strconv"
	"time"
)

type OutcomeDelta struct {
	Route    string
	Count2xx uint64
	Count4xx uint64
	Count5xx uint64
	SumMs    uint64
	Buckets  map[string]uint64
	Reasons  map[string]uint64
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
