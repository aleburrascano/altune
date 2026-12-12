package service

import (
	"altune/api/platform/monitoring/internal/domain"
	"altune/api/platform/monitoring/internal/ports"
	"altune/api/shared/clock"
	"context"
	"errors"
	"fmt"
	"log/slog"
)

type RefusalFlusher struct {
	counter *RefusalCounter
	store   ports.RefusalStore
}

func NewRefusalFlusher(counter *RefusalCounter, store ports.RefusalStore) (*RefusalFlusher, error) {
	if counter == nil || store == nil {
		return nil, errors.New("the refusal flusher needs its counter and its store")
	}
	return &RefusalFlusher{counter: counter, store: store}, nil
}

func (f *RefusalFlusher) Flush(ctx context.Context) error {
	deltas := f.counter.Drain()
	if len(deltas) == 0 {
		return nil
	}
	if err := f.store.Add(ctx, deltas); err != nil {
		f.counter.Restore(deltas)
		return fmt.Errorf("flush telemetry refusals: %w", err)
	}
	return nil
}

func PruneTelemetryRefusals(store ports.RefusalStore, clk clock.Func) func(context.Context) error {
	return func(ctx context.Context) error {
		pruned, err := store.Prune(ctx, domain.RefusalHourOf(clk.UTC()))
		if err != nil {
			return fmt.Errorf("prune telemetry refusals: %w", err)
		}
		if pruned > 0 {
			slog.InfoContext(ctx, "telemetry refusals pruned", "rows", pruned)
		}
		return nil
	}
}
