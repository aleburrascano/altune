package wiring

import (
	"altune/api/search/internal/adapters/handler"
	"altune/api/search/internal/adapters/ytmusic"
	"altune/api/search/internal/ports"
	"altune/api/search/internal/shell/album"
	"altune/api/search/internal/shell/artist"
	"altune/api/search/internal/shell/find"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"altune/api/shared/random"
	"fmt"
)

type storeMemory interface {
	find.Memory
	artist.Memory
	album.Memory
}

type liveHandlers struct {
	find    *handler.FindHandler
	artist  *handler.ArtistHandler
	album   *handler.AlbumHandler
	library *album.Library
	tracks  *find.Tracks
}

func newLiveHandlers(d Deps, memory storeMemory, events ports.EventStore) (liveHandlers, error) {
	catalog, err := ytmusic.NewLiveCatalog(d.Transport, clock.Sleep, random.Real, d.Logger)
	if err != nil {
		return liveHandlers{}, fmt.Errorf("build the live catalog: %w", err)
	}
	library, err := album.NewLibrary(d.Logger)
	if err != nil {
		return liveHandlers{}, fmt.Errorf("build the album library: %w", err)
	}
	finder, err := find.New(find.Deps{
		Catalog: catalog, Memory: memory, Events: events, Owned: library, Launcher: d.Background,
		IDs: ids.Real, Now: clock.Now, Logger: d.Logger,
	})
	if err != nil {
		return liveHandlers{}, fmt.Errorf("build find music: %w", err)
	}
	tracks, err := find.NewTracks(finder)
	if err != nil {
		return liveHandlers{}, fmt.Errorf("build find tracks: %w", err)
	}
	findHandler, err := handler.NewFindHandler(finder, d.RateLimits.Search, clock.Now)
	if err != nil {
		return liveHandlers{}, fmt.Errorf("build the find music handler: %w", err)
	}
	viewer, err := artist.New(catalog, memory, library)
	if err != nil {
		return liveHandlers{}, fmt.Errorf("build view an artist: %w", err)
	}
	artistHandler, err := handler.NewArtistHandler(viewer, d.RateLimits.Content, clock.Now)
	if err != nil {
		return liveHandlers{}, fmt.Errorf("build the artist page handler: %w", err)
	}
	albums, err := album.New(catalog, memory, library)
	if err != nil {
		return liveHandlers{}, fmt.Errorf("build view an album: %w", err)
	}
	albumHandler, err := handler.NewAlbumHandler(albums, d.RateLimits.Content, clock.Now)
	if err != nil {
		return liveHandlers{}, fmt.Errorf("build the album page handler: %w", err)
	}
	return liveHandlers{find: findHandler, artist: artistHandler, album: albumHandler, library: library, tracks: tracks}, nil
}
