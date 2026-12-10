package memory

import (
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"cmp"
	"context"
	"encoding/json"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var _ ports.EventStore = (*EventRepo)(nil)

type EventRepo struct {
	mu     sync.Mutex
	events []domain.InteractionEvent
}

func (r *EventRepo) Append(_ context.Context, event domain.InteractionEvent) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if event.EventId != "" && r.hasEventLocked(event.UserId, event.EventId) {
		return nil
	}
	if event.OccurredAt.IsZero() {
		event.OccurredAt = clock.Now()
	}
	if event.Type != domain.InteractionTypeSearchPerformed {
		event.QueryNorm = r.searchQueryLocked(event.UserId, event.SearchId)
	}
	r.events = append(r.events, event)
	return nil
}

func (r *EventRepo) NoResultSearches(_ context.Context, since time.Time, limit int) ([]ports.QueryCount, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	counts := map[string]int{}
	for _, e := range r.events {
		if r.isSearchSince(e, since) && zeroResult(e) == zeroTrue {
			counts[e.QueryNorm]++
		}
	}
	return rankedCounts(counts, limit), nil
}

func (r *EventRepo) NonZeroNoClickQueries(_ context.Context, since time.Time, limit int) ([]ports.QueryCount, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	counts := map[string]int{}
	for _, e := range r.events {
		if r.isSearchSince(e, since) && zeroResult(e) == zeroFalse && !r.clickedSince(e.QueryNorm, since) {
			counts[e.QueryNorm]++
		}
	}
	return rankedCounts(counts, limit), nil
}

const abandonedFollowUpWindow = 60 * time.Second

func (r *EventRepo) AbandonedSearches(_ context.Context, since time.Time, limit int) ([]ports.QueryCount, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	counts := map[string]int{}
	for _, e := range r.events {
		if r.isSearchSince(e, since) && !r.clicked(e.SearchId) && r.searchedAgainSoon(e) {
			counts[e.QueryNorm]++
		}
	}
	return rankedCounts(counts, limit), nil
}

func (r *EventRepo) clicked(searchId domain.SearchID) bool {
	return searchId != "" && slices.ContainsFunc(r.events, func(c domain.InteractionEvent) bool {
		return c.Type == domain.InteractionTypeResultClicked && c.SearchId == searchId
	})
}

func (r *EventRepo) searchedAgainSoon(first domain.InteractionEvent) bool {
	return slices.ContainsFunc(r.events, func(next domain.InteractionEvent) bool {
		return next.Type == domain.InteractionTypeSearchPerformed &&
			next.UserId == first.UserId &&
			next.QueryNorm != "" &&
			!strings.HasPrefix(next.QueryNorm, first.QueryNorm) &&
			!strings.HasPrefix(first.QueryNorm, next.QueryNorm) &&
			next.OccurredAt.After(first.OccurredAt) &&
			!next.OccurredAt.After(first.OccurredAt.Add(abandonedFollowUpWindow))
	})
}

type zeroResultState int

const (
	zeroAbsent zeroResultState = iota
	zeroTrue
	zeroFalse
)

func zeroResult(e domain.InteractionEvent) zeroResultState {
	var flag bool
	ok := json.Unmarshal(e.Payload[domain.PayloadKeyZeroResult], &flag) == nil
	switch {
	case !ok:
		return zeroAbsent
	case flag:
		return zeroTrue
	default:
		return zeroFalse
	}
}

func (r *EventRepo) isSearchSince(e domain.InteractionEvent, since time.Time) bool {
	return e.Type == domain.InteractionTypeSearchPerformed && e.QueryNorm != "" && !e.OccurredAt.Before(since)
}

func (r *EventRepo) clickedSince(queryNorm string, since time.Time) bool {
	for _, click := range r.events {
		if click.Type != domain.InteractionTypeResultClicked || click.OccurredAt.Before(since) || click.SearchId == "" {
			continue
		}
		if r.searchQueryLocked(click.UserId, click.SearchId) == queryNorm {
			return true
		}
	}
	return false
}

func (r *EventRepo) hasEventLocked(userId ids.UserId, eventId domain.EventID) bool {
	return slices.ContainsFunc(r.events, func(e domain.InteractionEvent) bool {
		return e.UserId == userId && e.EventId == eventId
	})
}

func (r *EventRepo) searchQueryLocked(userId ids.UserId, searchId domain.SearchID) string {
	if searchId == "" {
		return ""
	}
	for _, e := range r.events {
		if e.UserId == userId && e.SearchId == searchId && e.Type == domain.InteractionTypeSearchPerformed {
			return e.QueryNorm
		}
	}
	return ""
}

func rankedCounts(counts map[string]int, limit int) []ports.QueryCount {
	out := make([]ports.QueryCount, 0, len(counts))
	for norm, n := range counts {
		out = append(out, ports.QueryCount{QueryNorm: norm, Count: n})
	}
	slices.SortFunc(out, func(a, b ports.QueryCount) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), cmp.Compare(a.QueryNorm, b.QueryNorm))
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}

type PanickingEventStore struct{ Calls int32 }

func (p *PanickingEventStore) Append(context.Context, domain.InteractionEvent) error {
	atomic.AddInt32(&p.Calls, 1)
	panic("telemetry adapter bug")
}
