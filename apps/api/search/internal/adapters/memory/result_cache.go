package memory

import (
	"altune/api/search/internal/domain"
	"context"
	"sync"
)

func NewFakeResultCache() *FakeResultCache {
	return &FakeResultCache{Store: map[string][]domain.SearchResult{}}
}

type FakeResultCache struct {
	Mu         sync.Mutex
	Store      map[string][]domain.SearchResult
	Gets, Sets int
}

func (c *FakeResultCache) Get(_ context.Context, key string) ([]domain.SearchResult, bool) {
	c.Mu.Lock()
	defer c.Mu.Unlock()
	c.Gets++
	r, ok := c.Store[key]
	return r, ok
}

func (c *FakeResultCache) Set(_ context.Context, key string, results []domain.SearchResult) {
	c.Mu.Lock()
	defer c.Mu.Unlock()
	c.Sets++
	c.Store[key] = results
}
