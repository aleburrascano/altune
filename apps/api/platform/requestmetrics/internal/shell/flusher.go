package shell

import (
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/platform/requestmetrics/internal/ports"
	"altune/api/shared/telemetry"
	"context"
	"errors"
	"fmt"
	"time"
)

type Flusher struct {
	source  ports.OutcomeSource
	store   ports.OutcomeStore
	carried *telemetry.Gauge
}

func NewFlusher(source ports.OutcomeSource, store ports.OutcomeStore, carried *telemetry.Gauge) (*Flusher, error) {
	if source == nil {
		return nil, fmt.Errorf("%w: the outcome source is missing", core.ErrFlusherConfig)
	}
	if store == nil {
		return nil, fmt.Errorf("%w: the outcome store is missing", core.ErrFlusherConfig)
	}
	if carried == nil {
		return nil, fmt.Errorf("%w: the carried rows gauge is missing", core.ErrFlusherConfig)
	}
	return &Flusher{source: source, store: store, carried: carried}, nil
}

func (f *Flusher) Flush(ctx context.Context) error {
	deltas := f.source.Drain()
	if len(deltas) == 0 {
		f.carried.Set(0)
		return nil
	}
	err := f.store.Add(ctx, deltas)
	if err == nil {
		f.carried.Set(0)
		return nil
	}
	first, last := hoursOf(deltas)
	if errors.Is(err, core.ErrOutcomeRefused) {
		f.carried.Set(0)
		return fmt.Errorf("flush %d route outcome rows of the hours %s to %s, dropped since the store refuses them: %w",
			len(deltas), first.Format(time.RFC3339), last.Format(time.RFC3339), err)
	}
	f.source.Restore(deltas)
	f.carried.Set(int64(len(deltas)))
	return fmt.Errorf("flush %d route outcome rows of the hours %s to %s, kept for the next flush: %w",
		len(deltas), first.Format(time.RFC3339), last.Format(time.RFC3339), err)
}

func hoursOf(deltas []core.OutcomeDelta) (first, last time.Time) {
	first, last = deltas[0].Hour, deltas[0].Hour
	for _, d := range deltas[1:] {
		if d.Hour.Before(first) {
			first = d.Hour
		}
		if d.Hour.After(last) {
			last = d.Hour
		}
	}
	return first, last
}
