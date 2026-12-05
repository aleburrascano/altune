package domain_test

import (
	"altune/api/overseer/internal/domain"
	"altune/api/shared/clock"
	"testing"
	"time"
)

func TestDiscardSeriesKeepsNothingItIsGiven(t *testing.T) {
	var s domain.Series = domain.DiscardSeries{}
	now := clock.Now()
	s.Record(t.Context(), "cost", "spend", domain.Point{At: now, Value: 1})

	got, err := s.Query(t.Context(), "cost", "spend", now.Add(-time.Hour), now.Add(time.Hour))
	if err != nil {
		t.Fatalf("query a discarding series: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("a discarding series returned %d points, want none", len(got))
	}
}
