package shell

import (
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/platform/requestmetrics/internal/ports"
	"context"
	"fmt"
	"time"
)

type Flusher struct {
	source ports.OutcomeSource
	store  ports.OutcomeStore
}

func NewFlusher(source ports.OutcomeSource, store ports.OutcomeStore) (*Flusher, error) {
	if source == nil {
		return nil, fmt.Errorf("%w: the outcome source is missing", core.ErrFlusherConfig)
	}
	if store == nil {
		return nil, fmt.Errorf("%w: the outcome store is missing", core.ErrFlusherConfig)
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
		first, last := hoursOf(deltas)
		return fmt.Errorf("flush %d route outcome rows of the hours %s to %s, kept for the next flush: %w",
			len(deltas), first.Format(time.RFC3339), last.Format(time.RFC3339), err)
	}
	return nil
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
