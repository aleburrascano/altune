package core

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

type OutcomeDelta struct {
	Hour     Hour
	Row      RowName
	Count2xx uint64
	Count4xx uint64
	Count5xx uint64
	SumMs    uint64
	Buckets  map[string]uint64
	Reasons  map[string]uint64
}

const maxStoredCount uint64 = math.MaxInt64

func (d OutcomeDelta) Storable() bool {
	return OutcomeDelta{}.fitsWith(d)
}

func (d OutcomeDelta) fitsWith(from OutcomeDelta) bool {
	sums := [][2]uint64{{d.Count2xx, from.Count2xx}, {d.Count4xx, from.Count4xx}, {d.Count5xx, from.Count5xx}, {d.SumMs, from.SumMs}}
	for label, n := range from.Buckets {
		sums = append(sums, [2]uint64{d.Buckets[label], n})
	}
	for reason, n := range from.Reasons {
		sums = append(sums, [2]uint64{d.Reasons[reason], n})
	}
	for _, sum := range sums {
		if sum[1] > maxStoredCount || sum[0] > maxStoredCount-sum[1] {
			return false
		}
	}
	return true
}

func (d *OutcomeDelta) Merge(from OutcomeDelta) error {
	if !d.fitsWith(from) {
		return fmt.Errorf("a count would pass the largest stored count, %d: %w", maxStoredCount, ErrOutcomeRefused)
	}
	d.Count2xx += from.Count2xx
	d.Count4xx += from.Count4xx
	d.Count5xx += from.Count5xx
	d.SumMs += from.SumMs
	if d.Buckets == nil {
		d.Buckets = make(map[string]uint64, len(from.Buckets))
	}
	if d.Reasons == nil {
		d.Reasons = make(map[string]uint64, len(from.Reasons))
	}
	for label, n := range from.Buckets {
		d.Buckets[label] += n
	}
	for reason, n := range from.Reasons {
		d.Reasons[reason] += n
	}
	return nil
}

func ByHourThenRow(a, b OutcomeDelta) int {
	if byHour := a.Hour.Compare(b.Hour); byHour != 0 {
		return byHour
	}
	return strings.Compare(string(a.Row), string(b.Row))
}

func HoursOf(deltas []OutcomeDelta) (first, last Hour) {
	first, last = deltas[0].Hour, deltas[0].Hour
	for _, d := range deltas[1:] {
		if d.Hour.Compare(first) < 0 {
			first = d.Hour
		}
		if d.Hour.Compare(last) > 0 {
			last = d.Hour
		}
	}
	return first, last
}

type OutcomeFilter struct {
	Row   RowName
	Bad   BadRequests
	Since time.Time
	Until time.Time
}

type BadRequests interface {
	storedReason() (string, bool)
}

type (
	BadStatus       int
	BadRejectReason string
)

func (s BadStatus) storedReason() (string, bool) {
	return statusReason(int(s)), s >= firstRejectedStatus && s < pastTheLastStatus
}

func (r BadRejectReason) storedReason() (string, bool) {
	return string(r), r != "" && !reservedReasonName(string(r))
}

type OutcomeQuery struct {
	row       RowName
	badReason string
	firstHour Hour
	until     time.Time
}

func ParseOutcomeQuery(f OutcomeFilter) (OutcomeQuery, error) {
	badReason, err := badReasonOf(f)
	if err != nil {
		return OutcomeQuery{}, err
	}
	switch {
	case f.Row == "":
		return OutcomeQuery{}, fmt.Errorf("a count names no row: %w", errInvalidOutcomeQuery)
	case f.Since.IsZero() || f.Until.IsZero():
		return OutcomeQuery{}, fmt.Errorf("a count of %q runs from %s to %s, and both must be set: %w", f.Row.InError(), f.Since, f.Until, errInvalidOutcomeQuery)
	case f.Until.Before(f.Since):
		return OutcomeQuery{}, fmt.Errorf("a count of %q ends at %s, before its start at %s: %w", f.Row.InError(), f.Until, f.Since, errInvalidOutcomeQuery)
	}
	return OutcomeQuery{row: f.Row, badReason: badReason, firstHour: HourOf(f.Since), until: f.Until.UTC()}, nil
}

func badReasonOf(f OutcomeFilter) (string, error) {
	if f.Bad == nil {
		return "", fmt.Errorf("a count of %q names no bad requests, and must name a rejected status or a reason: %w", f.Row.InError(), errInvalidOutcomeQuery)
	}
	reason, ok := f.Bad.storedReason()
	if !ok {
		return "", fmt.Errorf("a count of %q names %#v as bad, which is neither a rejected status nor a reason: %w", f.Row.InError(), f.Bad, errInvalidOutcomeQuery)
	}
	return reason, nil
}

func (q OutcomeQuery) Row() RowName { return q.row }

func (q OutcomeQuery) BadReason() string { return q.badReason }

func (q OutcomeQuery) FirstHour() Hour { return q.firstHour }

func (q OutcomeQuery) Until() time.Time { return q.until }

type OutcomeCounts struct {
	total uint64
	bad   uint64
}

func NewOutcomeCounts(total, bad uint64) (OutcomeCounts, error) {
	if bad > total {
		return OutcomeCounts{}, fmt.Errorf("%d bad of %d in all: %w", bad, total, ErrOutcomeUnreadable)
	}
	return OutcomeCounts{total: total, bad: bad}, nil
}

func (c OutcomeCounts) Total() uint64 { return c.total }

func (c OutcomeCounts) Bad() uint64 { return c.bad }

func (c OutcomeCounts) Good() uint64 {
	return c.total - c.bad
}

const statusReasonPrefix = "status_"

func statusReason(status int) string {
	return statusReasonPrefix + strconv.Itoa(status)
}

const overflowReasonName = "other"

func reservedReasonName(name string) bool {
	return name == overflowReasonName || strings.HasPrefix(name, statusReasonPrefix)
}

type Hour struct {
	start time.Time
}

func HourOf(t time.Time) Hour {
	return Hour{start: t.UTC().Truncate(time.Hour)}
}

func (h Hour) Start() time.Time { return h.start }

func (h Hour) Compare(other Hour) int { return h.start.Compare(other.start) }

func (h Hour) String() string { return h.start.Format(time.RFC3339) }
