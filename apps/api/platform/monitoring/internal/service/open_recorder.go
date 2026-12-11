package service

import (
	"altune/api/platform/monitoring/internal/domain"
	"altune/api/platform/monitoring/internal/ports"
	"altune/api/shared/clock"
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

const openEventDay = 24 * time.Hour

type OpenRecorder struct {
	store     ports.OpenClientEventStore
	now       clock.Func
	dailyRows int
	mu        sync.Mutex
	day       time.Time
	used      int
}

func NewOpenRecorder(store ports.OpenClientEventStore, now clock.Func, dailyRows int) (*OpenRecorder, error) {
	if store == nil || now == nil || dailyRows <= 0 {
		return nil, errors.New("the open event recorder needs its store, clock and a positive daily row ceiling")
	}
	return &OpenRecorder{store: store, now: now, dailyRows: dailyRows}, nil
}

func (r *OpenRecorder) Record(ctx context.Context, event domain.OpenClientEvent) error {
	if err := event.Validate(); err != nil {
		return fmt.Errorf("record open client event: %w", err)
	}
	now := r.now().UTC()
	if wait, ok := r.reserve(now); !ok {
		return &domain.OpenEventsFullError{RetryAfter: wait}
	}
	event.OccurredAt = now
	if err := r.store.Append(ctx, event); err != nil {
		r.release(now)
		return fmt.Errorf("record open client event: %w", err)
	}
	return nil
}

func (r *OpenRecorder) reserve(now time.Time) (time.Duration, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	today := now.Truncate(openEventDay)
	if !today.Equal(r.day) {
		r.day, r.used = today, 0
	}
	if r.used >= r.dailyRows {
		return today.Add(openEventDay).Sub(now), false
	}
	r.used++
	return 0, true
}

func (r *OpenRecorder) release(now time.Time) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.day.Equal(now.Truncate(openEventDay)) && r.used > 0 {
		r.used--
	}
}

func PruneOpenClientEvents(pruner ports.OpenClientEventStore, clk clock.Func) func(context.Context) error {
	return func(ctx context.Context) error {
		if _, err := pruner.Prune(ctx, clk.UTC()); err != nil {
			return fmt.Errorf("prune open client events: %w", err)
		}
		return nil
	}
}
