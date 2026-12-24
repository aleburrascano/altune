package shell

import (
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/platform/requestmetrics/internal/ports"
	"context"
	"fmt"
)

type Flusher struct {
	source ports.OutcomeSource
	store  ports.OutcomeStore
}

func NewFlusher(source ports.OutcomeSource, store ports.OutcomeStore) (*Flusher, error) {
	if source == nil || store == nil {
		return nil, fmt.Errorf("%w: a source and a store are required", core.ErrFlusherConfig)
	}
	return &Flusher{source: source, store: store}, nil
}

func (f *Flusher) Flush(ctx context.Context) error {
	deltas := f.source.Drain()
	if len(deltas) == 0 {
		return nil
	}
	if err := f.store.Add(ctx, deltas); err != nil {
		f.source.Restore(deltas)
		return fmt.Errorf("flush route outcomes: %w", err)
	}
	return nil
}
