package service

import (
	"altune/api/platform/requestmetrics/internal/domain"
	"altune/api/platform/requestmetrics/internal/ports"
	"altune/api/shared/clock"
	"context"
	"errors"
	"fmt"
)

var ErrFlusherConfig = errors.New("requestmetrics: flusher misconfigured")

type Flusher struct {
	source ports.OutcomeSource
	store  ports.OutcomeStore
	now    clock.Func
}

func NewFlusher(source ports.OutcomeSource, store ports.OutcomeStore, now clock.Func) (*Flusher, error) {
	if source == nil || store == nil || now == nil {
		return nil, fmt.Errorf("%w: a source, a store and a clock are required", ErrFlusherConfig)
	}
	return &Flusher{source: source, store: store, now: now}, nil
}

func (f *Flusher) Flush(ctx context.Context) error {
	hour := domain.HourOf(f.now())
	deltas := f.source.Drain()
	if len(deltas) == 0 {
		return nil
	}
	if err := f.store.Add(ctx, hour, deltas); err != nil {
		f.source.Restore(deltas)
		return fmt.Errorf("flush route outcomes: %w", err)
	}
	return nil
}
