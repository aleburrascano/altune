package shell

import (
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/platform/requestmetrics/internal/ports"
	"altune/api/shared/telemetry"
	"context"
	"errors"
	"fmt"
)

type Flusher struct {
	source  ports.OutcomeSource
	store   ports.OutcomeStore
	carried *telemetry.Gauge
}

func NewFlusher(source ports.OutcomeSource, store ports.OutcomeStore, metrics *StoreMetrics) (*Flusher, error) {
	if source == nil {
		return nil, fmt.Errorf("%w, a flusher: the outcome source is missing", core.ErrMisconfigured)
	}
	if store == nil {
		return nil, fmt.Errorf("%w, a flusher: the outcome store is missing", core.ErrMisconfigured)
	}
	if metrics == nil {
		return nil, fmt.Errorf("%w, a flusher: the store metrics, which hold the carried rows gauge, are missing", core.ErrMisconfigured)
	}
	return &Flusher{source: source, store: store, carried: metrics.carried}, nil
}

func (f *Flusher) Flush(ctx context.Context) error {
	batch := f.source.Drain()
	dropped := droppedError(batch.Dropped())
	deltas := batch.Deltas()
	if len(deltas) == 0 {
		f.carried.Set(0)
		return dropped
	}
	err := f.store.Add(ctx, deltas)
	if err == nil {
		f.carried.Set(0)
		return dropped
	}
	if errors.Is(err, core.ErrOutcomeRefused) {
		f.carried.Set(0)
		return errors.Join(unwritten(deltas, "dropped since the store refuses them", err), dropped)
	}
	f.source.Restore(batch)
	f.carried.Set(int64(len(deltas)))
	return errors.Join(unwritten(deltas, "kept for the next flush", err), dropped)
}

func unwritten(deltas []core.OutcomeDelta, fate string, err error) error {
	first, last := core.HoursOf(deltas)
	return unwrittenError{fmt.Errorf("flush %d route outcome rows of the hours %s to %s, %s: %w", len(deltas), first, last, fate, err)}
}

type unwrittenError struct{ error }

func (e unwrittenError) Unwrap() error { return e.error }

func (unwrittenError) Is(target error) bool { return target == core.ErrOutcomesNotWritten }

func droppedError(d core.Dropped) error {
	if d.Rows == 0 {
		return nil
	}
	return fmt.Errorf("dropped %d route outcome rows of the hours %s to %s, since the ledger keeps at most %d hours: %w",
		d.Rows, d.First, d.Last, core.MaxHours, core.ErrOutcomesDropped)
}
