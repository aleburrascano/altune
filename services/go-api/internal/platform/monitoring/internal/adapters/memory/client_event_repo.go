package memory

import (
	"altune/go-api/internal/platform/monitoring/internal/domain"
	"altune/go-api/internal/platform/monitoring/internal/ports"
	"altune/go-api/internal/shared/ids"
	"context"
	"encoding/json"
	"math"
	"sync"
	"time"
)

var (
	_ ports.ClientEventStore   = (*ClientEventRepo)(nil)
	_ ports.ClientHealthReader = (*ClientEventRepo)(nil)
)

type eventKey struct {
	user    ids.UserId
	eventID string
}

type ClientEventRepo struct {
	mu         sync.Mutex
	rows       []domain.ClientEvent
	seen       map[eventKey]struct{}
	identities map[ids.UserId]struct{}
}

func NewClientEventRepo() *ClientEventRepo {
	return &ClientEventRepo{seen: map[eventKey]struct{}{}, identities: map[ids.UserId]struct{}{}}
}

func (r *ClientEventRepo) Append(_ context.Context, event domain.ClientEvent) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if event.EventId != "" && !r.firstSighting(event) {
		return nil
	}
	r.rows = append(r.rows, event)
	return nil
}

func (r *ClientEventRepo) firstSighting(event domain.ClientEvent) bool {
	key := eventKey{user: event.UserId, eventID: string(event.EventId)}
	if _, dup := r.seen[key]; dup {
		return false
	}
	r.seen[key] = struct{}{}
	return true
}

func (r *ClientEventRepo) HealthTotals(_ context.Context, eventType domain.ClientEventType, keys []string, since, until time.Time) (map[string]uint64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	totals := make(map[string]uint64, len(keys))
	for _, e := range r.rows {
		if e.Type != eventType || e.OccurredAt.Before(since) || !e.OccurredAt.Before(until) {
			continue
		}
		for _, key := range keys {
			if n, ok := healthCount(e.Payload[key]); ok {
				totals[key] += n
			}
		}
	}
	return totals, nil
}

func healthCount(raw json.RawMessage) (uint64, bool) {
	var n float64
	if string(raw) == "null" {
		return 0, false
	}
	if err := json.Unmarshal(raw, &n); err != nil {
		return 0, false
	}
	n = math.Floor(max(n, 0))
	return uint64(min(n, domain.MaxHealthCountPerEvent)), true
}

func (r *ClientEventRepo) Prune(_ context.Context, now time.Time) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	cutoff := now.UTC().Add(-domain.ClientEventRetention)
	return r.deleteWhere(func(e domain.ClientEvent) bool { return e.OccurredAt.UTC().Before(cutoff) }), nil
}

func (r *ClientEventRepo) EraseRowsOfDeletedIdentities(context.Context) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.identities) == 0 {
		return 0, nil
	}
	system := ids.SystemUserId()
	return r.deleteWhere(func(e domain.ClientEvent) bool {
		_, alive := r.identities[e.UserId]
		return e.UserId != system && !alive
	}), nil
}

func (r *ClientEventRepo) RegisterIdentity(user ids.UserId) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.identities[user] = struct{}{}
}

func (r *ClientEventRepo) Count(user ids.UserId) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	n := 0
	for _, e := range r.rows {
		if e.UserId == user {
			n++
		}
	}
	return n
}

func (r *ClientEventRepo) deleteWhere(drop func(domain.ClientEvent) bool) int64 {
	kept := r.rows[:0]
	var removed int64
	for _, e := range r.rows {
		if !drop(e) {
			kept = append(kept, e)
			continue
		}
		removed++
		if e.EventId != "" {
			delete(r.seen, eventKey{user: e.UserId, eventID: string(e.EventId)})
		}
	}
	r.rows = kept
	return removed
}
