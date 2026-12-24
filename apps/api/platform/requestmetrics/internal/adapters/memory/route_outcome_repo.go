package memory

import (
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/platform/requestmetrics/internal/ports"
	"context"
	"maps"
	"sync"
	"time"
)

var _ ports.OutcomeStore = (*OutcomeStore)(nil)

type outcomeKey struct {
	route string
	hour  time.Time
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

func (s *OutcomeStore) Add(_ context.Context, deltas []core.OutcomeDelta) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.fail != nil {
		return s.fail
	}
	for _, d := range deltas {
		key := outcomeKey{route: d.Route, hour: core.HourOf(d.Hour)}
		row, ok := s.rows[key]
		if !ok {
			row = &core.OutcomeDelta{Hour: key.hour, Route: key.route, Buckets: map[string]uint64{}, Reasons: map[string]uint64{}}
			s.rows[key] = row
		}
		row.Count2xx += d.Count2xx
		row.Count4xx += d.Count4xx
		row.Count5xx += d.Count5xx
		for reason, n := range d.Reasons {
			row.Reasons[reason] += n
		}
	}
	return nil
}

func (s *OutcomeStore) Counts(_ context.Context, q core.OutcomeQuery) (core.OutcomeCounts, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.fail != nil {
		return core.OutcomeCounts{}, s.fail
	}
	var counts core.OutcomeCounts
	from := core.HourOf(q.Since)
	for key, row := range s.rows {
		if key.route != q.Route || key.hour.Before(from) || !key.hour.Before(q.Until) {
			continue
		}
		counts.Total += row.Count2xx + row.Count4xx + row.Count5xx
		counts.Bad += row.Reasons[q.BadReason()]
	}
	return counts, nil
}

func (s *OutcomeStore) Stored(_ context.Context, route string, hour time.Time) (core.OutcomeDelta, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	row, ok := s.rows[outcomeKey{route: route, hour: core.HourOf(hour)}]
	if !ok {
		return core.OutcomeDelta{Hour: core.HourOf(hour), Route: route}, nil
	}
	stored := *row
	stored.Buckets, stored.Reasons = maps.Clone(row.Buckets), maps.Clone(row.Reasons)
	return stored, nil
}
