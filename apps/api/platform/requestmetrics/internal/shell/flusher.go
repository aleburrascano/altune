package shell

import (
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/platform/requestmetrics/internal/ports"
	"altune/api/shared/clock"
	"context"
	"fmt"
)

type Flusher struct {
	source ports.OutcomeSource
	store  ports.OutcomeStore
	now    clock.Func
}

func NewFlusher(source ports.OutcomeSource, store ports.OutcomeStore, now clock.Func) (*Flusher, error) {
	if source == nil || store == nil || now == nil {
		return nil, fmt.Errorf("%w: a source, a store and a clock are required", core.ErrFlusherConfig)
	}
	return &Flusher{source: source, store: store, now: now}, nil
}

func (f *Flusher) Flush(ctx context.Context) error {
	hour := core.HourOf(f.now())
	deltas := f.source.Drain()
	if len(deltas) == 0 {
		return nil
	}
	for i := range deltas {
		deltas[i].Hour = hour
	}
	if err := f.store.Add(ctx, deltas); err != nil {
		f.source.Restore(deltas)
		return fmt.Errorf("flush route outcomes: %w", err)
	}
	return nil
}
