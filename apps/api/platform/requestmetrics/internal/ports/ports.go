package ports

import (
	"altune/api/platform/requestmetrics/internal/domain"
	"context"
	"time"
)

type OutcomeStore interface {
	Add(ctx context.Context, hour time.Time, deltas []domain.OutcomeDelta) error
	Counts(ctx context.Context, q domain.OutcomeQuery) (domain.OutcomeCounts, error)
}

type OutcomeSource interface {
	Drain() []domain.OutcomeDelta
	Restore(deltas []domain.OutcomeDelta)
}
