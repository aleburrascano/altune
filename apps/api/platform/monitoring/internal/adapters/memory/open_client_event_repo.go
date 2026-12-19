package memory

import (
	"altune/api/platform/monitoring/internal/core"
	"altune/api/platform/monitoring/internal/ports"
	"context"
	"sync"
	"time"
)

var _ ports.OpenClientEventStore = (*OpenClientEventRepo)(nil)

type OpenClientEventRepo struct {
	mu   sync.Mutex
	rows []core.OpenClientEvent
	seen map[core.ClientEventID]struct{}
}

func NewOpenClientEventRepo() *OpenClientEventRepo {
	return &OpenClientEventRepo{seen: map[core.ClientEventID]struct{}{}}
}

func (r *OpenClientEventRepo) Append(_ context.Context, event core.OpenClientEvent) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, dup := r.seen[event.EventId]; dup {
		return nil
	}
	r.seen[event.EventId] = struct{}{}
	r.rows = append(r.rows, event)
	return nil
}

func (r *OpenClientEventRepo) Prune(_ context.Context, now time.Time) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	cutoff := now.UTC().Add(-core.OpenEventRetention)
	kept := r.rows[:0]
	var removed int64
	for _, e := range r.rows {
		if e.OccurredAt.UTC().Before(cutoff) {
			delete(r.seen, e.EventId)
			removed++
			continue
		}
		kept = append(kept, e)
	}
	r.rows = kept
	return removed, nil
}

func (r *OpenClientEventRepo) Count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.rows)
}

func (r *OpenClientEventRepo) Rows() []core.OpenClientEvent {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]core.OpenClientEvent(nil), r.rows...)
}
