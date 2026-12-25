package memory

import (
	"altune/api/platform/requestmetrics/internal/core"
	"context"
	"maps"
)

func (s *OutcomeStore) Stored(_ context.Context, name core.RowName, hour core.Hour) (core.OutcomeDelta, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	row, ok := s.rows[outcomeKey{row: name, hour: hour}]
	if !ok {
		return core.OutcomeDelta{Hour: hour, Row: name}, nil
	}
	stored := *row
	stored.Buckets, stored.Reasons = maps.Clone(row.Buckets), maps.Clone(row.Reasons)
	return stored, nil
}
