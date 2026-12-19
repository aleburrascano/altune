package ports

import (
	"altune/api/platform/requestmetrics/internal/core"
	"context"
	"time"
)

type OutcomeStore interface {
	Add(ctx context.Context, hour time.Time, deltas []core.OutcomeDelta) error
	Counts(ctx context.Context, q core.OutcomeQuery) (core.OutcomeCounts, error)
}

type OutcomeSource interface {
	Drain() []core.OutcomeDelta
	Restore(deltas []core.OutcomeDelta)
}
