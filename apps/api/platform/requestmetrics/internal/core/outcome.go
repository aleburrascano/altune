package core

import (
	"strconv"
	"strings"
	"time"
)

type OutcomeDelta struct {
	Hour     time.Time
	Row      RowName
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

type OutcomeFilter struct {
	Row       RowName
	NotStatus int
	NotReason string
	Since     time.Time
	Until     time.Time
}

type OutcomeQuery struct {
	row       RowName
	badReason string
	firstHour time.Time
	until     time.Time
}

func ParseOutcomeQuery(f OutcomeFilter) (OutcomeQuery, error) {
	badReason := f.NotReason
	if badReason == "" {
		badReason = StatusReason(f.NotStatus)
	}
	return OutcomeQuery{row: f.Row, badReason: badReason, firstHour: HourOf(f.Since), until: f.Until.UTC()}, nil
}

func (q OutcomeQuery) Row() RowName { return q.row }

func (q OutcomeQuery) BadReason() string { return q.badReason }

func (q OutcomeQuery) FirstHour() time.Time { return q.firstHour }

func (q OutcomeQuery) Until() time.Time { return q.until }

type OutcomeCounts struct {
	Total uint64
	Bad   uint64
}

func (c OutcomeCounts) Good() uint64 {
	return c.Total - min(c.Bad, c.Total)
}

const statusReasonPrefix = "status_"

func StatusReason(status int) string {
	return statusReasonPrefix + strconv.Itoa(status)
}

func ParseStatusReason(name string) (int, bool) {
	digits, ok := strings.CutPrefix(name, statusReasonPrefix)
	if !ok {
		return 0, false
	}
	status, err := strconv.Atoi(digits)
	return status, err == nil
}

func HourOf(t time.Time) time.Time {
	return t.UTC().Truncate(time.Hour)
}
