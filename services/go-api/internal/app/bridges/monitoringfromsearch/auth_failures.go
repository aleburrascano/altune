package monitoringfromsearch

import (
	"altune/go-api/internal/platform/monitoring"
	"context"
	"fmt"
	"time"
)

type AuthFailureStore interface {
	AuthFailureTotal(ctx context.Context, since, until time.Time) (uint64, error)
}

type authFailures struct {
	store AuthFailureStore
}

func NewAuthFailures(store AuthFailureStore) monitoring.AuthFailureCounter {
	return authFailures{store: store}
}

func (a authFailures) AuthFailureTotal(ctx context.Context, since, until time.Time) (uint64, error) {
	total, err := a.store.AuthFailureTotal(ctx, since, until)
	if err != nil {
		return 0, fmt.Errorf("auth failure total: %w", err)
	}
	return total, nil
}
