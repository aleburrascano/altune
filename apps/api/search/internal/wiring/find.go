package wiring

import (
	"altune/api/search/internal/adapters/handler"
	"altune/api/search/internal/adapters/ytmusic"
	"altune/api/search/internal/shell/artist"
	"altune/api/search/internal/shell/find"
	"altune/api/shared/clock"
	"altune/api/shared/random"
	"fmt"
)

type storeMemory interface {
	find.Memory
	artist.Memory
}

type liveHandlers struct {
	find   *handler.FindHandler
	artist *handler.ArtistHandler
}

func newLiveHandlers(d Deps, memory storeMemory) (liveHandlers, error) {
	catalog, err := ytmusic.NewLiveCatalog(d.Transport, clock.Sleep, random.Real, d.Logger)
	if err != nil {
		return liveHandlers{}, fmt.Errorf("build the live catalog: %w", err)
	}
	finder, err := find.New(catalog, memory)
	if err != nil {
		return liveHandlers{}, fmt.Errorf("build find music: %w", err)
	}
	findHandler, err := handler.NewFindHandler(finder, d.RateLimits.Search, clock.Now)
	if err != nil {
		return liveHandlers{}, fmt.Errorf("build the find music handler: %w", err)
	}
	viewer, err := artist.New(catalog, memory)
	if err != nil {
		return liveHandlers{}, fmt.Errorf("build view an artist: %w", err)
	}
	artistHandler, err := handler.NewArtistHandler(viewer, d.RateLimits.Content, clock.Now)
	if err != nil {
		return liveHandlers{}, fmt.Errorf("build the artist page handler: %w", err)
	}
	return liveHandlers{find: findHandler, artist: artistHandler}, nil
}
