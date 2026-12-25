package memory

import (
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/platform/requestmetrics/internal/ports"
	"context"
	"fmt"
	"maps"
	"sync"
	"unicode/utf8"
)

var _ ports.OutcomeStore = (*OutcomeStore)(nil)

type outcomeKey struct {
	row  core.RowName
	hour core.Hour
}

type OutcomeStore struct {
	mu   sync.Mutex
	rows map[outcomeKey]*core.OutcomeDelta
}

func NewOutcomeStore() *OutcomeStore {
	return &OutcomeStore{rows: map[outcomeKey]*core.OutcomeDelta{}}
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
	merged := make(map[outcomeKey]*core.OutcomeDelta, len(deltas))
	for _, d := range deltas {
		key := outcomeKey{row: d.Row, hour: d.Hour}
		if chars := utf8.RuneCountInString(string(d.Row)); chars < 1 || chars > core.MaxRowNameChars {
			return fmt.Errorf("add route outcomes: row %q at %s has %d characters, not 1 to %d: %w",
				d.Row.InError(), key.hour, chars, core.MaxRowNameChars, core.ErrOutcomeRefused)
		}
		if _, twice := merged[key]; twice {
			return fmt.Errorf("add route outcomes: row %q at %s comes twice in one add: %w", d.Row.InError(), key.hour, core.ErrOutcomeRefused)
		}
		row := s.copyOf(key)
		if err := row.Merge(d); err != nil {
			return fmt.Errorf("add route outcomes: row %q at %s: %w", d.Row.InError(), key.hour, err)
		}
		merged[key] = row
	}
	maps.Copy(s.rows, merged)
	return nil
}

func (s *OutcomeStore) copyOf(key outcomeKey) *core.OutcomeDelta {
	stored, ok := s.rows[key]
	if !ok {
		return &core.OutcomeDelta{Hour: key.hour, Row: key.row, Buckets: map[string]uint64{}, Reasons: map[string]uint64{}}
	}
	row := *stored
	row.Buckets, row.Reasons = maps.Clone(stored.Buckets), maps.Clone(stored.Reasons)
	return &row
}

func (s *OutcomeStore) Counts(ctx context.Context, q core.OutcomeQuery) (core.OutcomeCounts, error) {
	if err := ctx.Err(); err != nil {
		return core.OutcomeCounts{}, countError(q, err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var total, bad uint64
	for key, row := range s.rows {
		if key.row != q.Row() || key.hour.Compare(q.FirstHour()) < 0 || !key.hour.Start().Before(q.Until()) {
			continue
		}
		total += row.Count2xx + row.Count4xx + row.Count5xx
		bad += row.Reasons[q.BadReason()]
	}
	counts, err := core.NewOutcomeCounts(total, bad)
	if err != nil {
		return core.OutcomeCounts{}, countError(q, err)
	}
	return counts, nil
}

func countError(q core.OutcomeQuery, err error) error {
	return fmt.Errorf("count the route outcomes of %q: %w", q.Row().InError(), err)
}
