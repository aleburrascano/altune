package memory

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"context"
	"sync"
)

type FakeArtworkCache struct {
	Mu    sync.Mutex
	Store map[string]string
}

func (c *FakeArtworkCache) Get(_ context.Context, _ core.ResultKind, title, _, _ string) (string, core.Provider, bool, error) {
	c.Mu.Lock()
	defer c.Mu.Unlock()
	url, ok := c.Store[title]
	return url, "", ok, nil
}

func (c *FakeArtworkCache) Set(_ context.Context, _ core.ResultKind, title, _, _, url string, _ core.Provider, _ ports.ArtworkConfidence) error {
	c.Mu.Lock()
	defer c.Mu.Unlock()
	c.Store[title] = url
	return nil
}
