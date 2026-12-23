package wiring

import (
	"altune/api/search/internal/adapters/handler"
	"altune/api/search/internal/adapters/ytmusic"
	"altune/api/search/internal/shell/find"
	shellstore "altune/api/search/internal/shell/store"
	"altune/api/shared/clock"
	"altune/api/shared/random"
	"fmt"
)

func newFindHandler(d Deps) (*handler.FindHandler, error) {
	catalog, err := ytmusic.NewLiveCatalog(d.Transport, clock.Sleep, random.Real)
	if err != nil {
		return nil, fmt.Errorf("build the live catalog: %w", err)
	}
	finder, err := find.New(catalog, shellstore.NoMemory{})
	if err != nil {
		return nil, fmt.Errorf("build find music: %w", err)
	}
	h, err := handler.NewFindHandler(finder, d.RateLimits.Search, clock.Now)
	if err != nil {
		return nil, fmt.Errorf("build the find music handler: %w", err)
	}
	return h, nil
}
