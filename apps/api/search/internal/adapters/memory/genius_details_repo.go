package memory

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/unreleased"
	"altune/api/search/internal/ports"
	"context"
	"sync"
	"time"
)

var _ ports.GeniusDetails = (*GeniusDetails)(nil)

type storedDetail struct {
	detail    unreleased.Detail
	fetchedAt time.Time
}

type GeniusDetails struct {
	Err     error
	mu      sync.Mutex
	details map[core.GeniusID]storedDetail
}

func NewGeniusDetails() *GeniusDetails {
	return &GeniusDetails{details: map[core.GeniusID]storedDetail{}}
}

func (g *GeniusDetails) Details(_ context.Context, songs []core.GeniusID, now time.Time) (map[core.GeniusID]unreleased.Detail, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.Err != nil {
		return nil, g.Err
	}
	out := map[core.GeniusID]unreleased.Detail{}
	for _, id := range songs {
		if stored, ok := g.details[id]; ok && now.Before(stored.fetchedAt.Add(unreleased.DetailsLast)) {
			out[id] = stored.detail
		}
	}
	return out, nil
}

func (g *GeniusDetails) SaveDetail(_ context.Context, song core.GeniusID, detail unreleased.Detail, now time.Time) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.Err != nil {
		return g.Err
	}
	g.details[song] = storedDetail{detail: detail, fetchedAt: now}
	return nil
}
