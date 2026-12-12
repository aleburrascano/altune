package memory

import (
	"altune/api/platform/requestmetrics/internal/domain"
	"altune/api/platform/requestmetrics/internal/ports"
	"context"
	"sync"
	"time"
)

var _ ports.OutcomeStore = (*OutcomeStore)(nil)

type outcomeKey struct {
	route string
	hour  time.Time
}

type outcomeRow struct {
	total   uint64
	reasons map[string]uint64
}

type OutcomeStore struct {
	mu   sync.Mutex
	rows map[outcomeKey]*outcomeRow
	fail error
}

func NewOutcomeStore() *OutcomeStore {
	return &OutcomeStore{rows: map[outcomeKey]*outcomeRow{}}
}

func (s *OutcomeStore) FailWith(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.fail = err
}

func (s *OutcomeStore) Add(_ context.Context, hour time.Time, deltas []domain.OutcomeDelta) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.fail != nil {
		return s.fail
	}
	for _, d := range deltas {
		key := outcomeKey{route: d.Route, hour: domain.HourOf(hour)}
		row, ok := s.rows[key]
		if !ok {
			row = &outcomeRow{reasons: map[string]uint64{}}
			s.rows[key] = row
		}
		row.total += d.Count2xx + d.Count4xx + d.Count5xx
		for reason, n := range d.Reasons {
			row.reasons[reason] += n
		}
	}
	return nil
}

func (s *OutcomeStore) Counts(_ context.Context, q domain.OutcomeQuery) (domain.OutcomeCounts, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.fail != nil {
		return domain.OutcomeCounts{}, s.fail
	}
	var counts domain.OutcomeCounts
	from := domain.HourOf(q.Since)
	for key, row := range s.rows {
		if key.route != q.Route || key.hour.Before(from) || !key.hour.Before(q.Until) {
			continue
		}
		counts.Total += row.total
		counts.Bad += row.reasons[q.BadReason()]
	}
	return counts, nil
}
