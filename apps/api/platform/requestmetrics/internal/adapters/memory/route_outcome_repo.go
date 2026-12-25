package memory

import (
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/platform/requestmetrics/internal/ports"
	"context"
	"fmt"
	"maps"
	"math"
	"sync"
	"time"
	"unicode/utf8"
)

var _ ports.OutcomeStore = (*OutcomeStore)(nil)

type outcomeKey struct {
	row  core.RowName
	hour time.Time
}

type OutcomeStore struct {
	mu   sync.Mutex
	rows map[outcomeKey]*core.OutcomeDelta
	fail error
}

func NewOutcomeStore() *OutcomeStore {
	return &OutcomeStore{rows: map[outcomeKey]*core.OutcomeDelta{}}
}

func (s *OutcomeStore) FailWith(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.fail = err
}

func (s *OutcomeStore) Add(ctx context.Context, deltas []core.OutcomeDelta) error {
	if len(deltas) == 0 {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("add %d route outcomes: %w", len(deltas), err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.fail != nil {
		return s.fail
	}
	if err := s.refusedIn(deltas); err != nil {
		return err
	}
	for _, d := range deltas {
		key := outcomeKey{row: d.Row, hour: core.HourOf(d.Hour)}
		row, ok := s.rows[key]
		if !ok {
			row = &core.OutcomeDelta{Hour: key.hour, Row: key.row, Buckets: map[string]uint64{}, Reasons: map[string]uint64{}}
			s.rows[key] = row
		}
		row.Merge(d)
	}
	return nil
}

const (
	maxRouteChars = 200
	maxBigint     = math.MaxInt64
)

func (s *OutcomeStore) refusedIn(deltas []core.OutcomeDelta) error {
	seen := make(map[outcomeKey]bool, len(deltas))
	for _, d := range deltas {
		key := outcomeKey{row: d.Row, hour: core.HourOf(d.Hour)}
		if chars := utf8.RuneCountInString(string(d.Row)); chars < 1 || chars > maxRouteChars {
			return fmt.Errorf("add route outcomes: route %q at %s has %d characters, not 1 to %d: %w",
				d.Row.InError(), key.hour.Format(time.RFC3339), chars, maxRouteChars, core.ErrOutcomeRefused)
		}
		if seen[key] {
			return fmt.Errorf("add route outcomes: route %q at %s comes twice in one add: %w", d.Row.InError(), key.hour.Format(time.RFC3339), core.ErrOutcomeRefused)
		}
		seen[key] = true
		if s.passesTheLargestBigint(key, d) {
			return fmt.Errorf("add route outcomes: route %q at %s would hold a count past the largest bigint: %w", d.Row.InError(), key.hour.Format(time.RFC3339), core.ErrOutcomeRefused)
		}
	}
	return nil
}

func (s *OutcomeStore) passesTheLargestBigint(key outcomeKey, d core.OutcomeDelta) bool {
	stored, ok := s.rows[key]
	if !ok {
		stored = &core.OutcomeDelta{}
	}
	sums := [][2]uint64{{stored.Count2xx, d.Count2xx}, {stored.Count4xx, d.Count4xx}, {stored.Count5xx, d.Count5xx}, {stored.SumMs, d.SumMs}}
	for label, n := range d.Buckets {
		sums = append(sums, [2]uint64{stored.Buckets[label], n})
	}
	for reason, n := range d.Reasons {
		sums = append(sums, [2]uint64{stored.Reasons[reason], n})
	}
	for _, sum := range sums {
		if sum[1] > maxBigint || sum[0] > maxBigint-sum[1] {
			return true
		}
	}
	return false
}

func (s *OutcomeStore) Counts(ctx context.Context, q core.OutcomeQuery) (core.OutcomeCounts, error) {
	if err := ctx.Err(); err != nil {
		return core.OutcomeCounts{}, fmt.Errorf("count the route outcomes of %q: %w", q.Row().InError(), err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var total, bad uint64
	for key, row := range s.rows {
		if key.row != q.Row() || key.hour.Before(q.FirstHour()) || !key.hour.Before(q.Until()) {
			continue
		}
		total += row.Count2xx + row.Count4xx + row.Count5xx
		bad += row.Reasons[q.BadReason()]
	}
	counts, err := core.NewOutcomeCounts(total, bad)
	if err != nil {
		return core.OutcomeCounts{}, fmt.Errorf("count the route outcomes of %q: %w", q.Row().InError(), err)
	}
	return counts, nil
}

func (s *OutcomeStore) Stored(_ context.Context, name core.RowName, hour time.Time) (core.OutcomeDelta, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	row, ok := s.rows[outcomeKey{row: name, hour: core.HourOf(hour)}]
	if !ok {
		return core.OutcomeDelta{Hour: core.HourOf(hour), Row: name}, nil
	}
	stored := *row
	stored.Buckets, stored.Reasons = maps.Clone(row.Buckets), maps.Clone(row.Reasons)
	return stored, nil
}
