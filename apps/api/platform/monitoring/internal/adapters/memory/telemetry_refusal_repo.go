package memory

import (
	"altune/api/platform/monitoring/internal/core"
	"altune/api/platform/monitoring/internal/ports"
	"context"
	"sync"
	"time"
)

var _ ports.RefusalStore = (*RefusalRepo)(nil)

type RefusalRepo struct {
	mu    sync.Mutex
	cells map[core.RefusalKey]uint64
}

func NewRefusalRepo() *RefusalRepo {
	return &RefusalRepo{cells: map[core.RefusalKey]uint64{}}
}

func (r *RefusalRepo) Add(_ context.Context, deltas []core.RefusalDelta) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, d := range deltas {
		r.cells[d.Key] += d.Count
	}
	return nil
}

func (r *RefusalRepo) Prune(_ context.Context, now time.Time) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	cutoff := now.UTC().Add(-core.RefusalRetention)
	var removed int64
	for key := range r.cells {
		if key.Hour.Before(cutoff) {
			delete(r.cells, key)
			removed++
		}
	}
	return removed, nil
}

func (r *RefusalRepo) Cells() map[core.RefusalKey]uint64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make(map[core.RefusalKey]uint64, len(r.cells))
	for key, n := range r.cells {
		out[key] = n
	}
	return out
}
