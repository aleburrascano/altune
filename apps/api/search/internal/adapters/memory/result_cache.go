package memory

import (
	"altune/api/search/internal/core"
	"context"
	"sync"
)

func NewFakeResultCache() *FakeResultCache {
	return &FakeResultCache{Store: map[string][]core.SearchResult{}}
}

type FakeResultCache struct {
	Mu         sync.Mutex
	Store      map[string][]core.SearchResult
	Gets, Sets int
}

func (c *FakeResultCache) Get(_ context.Context, key string) ([]core.SearchResult, bool) {
	c.Mu.Lock()
	defer c.Mu.Unlock()
	c.Gets++
	r, ok := c.Store[key]
	return r, ok
}

func (c *FakeResultCache) Set(_ context.Context, key string, results []core.SearchResult) {
	c.Mu.Lock()
	defer c.Mu.Unlock()
	c.Sets++
	c.Store[key] = results
}
