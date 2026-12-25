package memory

import (
	"altune/api/platform/requestmetrics/internal/core"
	"context"
	"maps"
	"time"
)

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
