package wiring

import (
	"altune/api/platform/outbound"
	"altune/api/search/internal/adapters/coverartarchive"
	"altune/api/search/internal/adapters/itunes"
	"altune/api/search/internal/adapters/listenbrainz"
	"altune/api/search/internal/adapters/musicbrainz"
	"altune/api/search/internal/adapters/persistence"
	"altune/api/search/internal/adapters/ytmusic"
	"altune/api/search/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/random"
	"context"
	"fmt"
	"time"

	storecore "altune/api/search/internal/core/store"
	shellstore "altune/api/search/internal/shell/store"
)

const storeFillCallTimeout = 10 * time.Second

var _ ports.FillLane = BackgroundLane{}

type storeParts struct {
	memory storeMemory
	filler *shellstore.Filler
}

func newStoreParts(d Deps) (storeParts, error) {
	if d.Pool == nil || d.Replay || d.Search.StoreRead <= 0 || d.Search.StoreWrite <= 0 {
		return storeParts{memory: shellstore.NoMemory{}}, nil
	}
	facts := persistence.NewPostgresStoreFacts(d.Pool)
	queue := persistence.NewPostgresStoreQueue(d.Pool, storecore.QueueCap)
	memory, err := shellstore.NewMemory(shellstore.MemoryDeps{
		Facts: facts, Queue: queue, Launcher: d.Background, Now: clock.Now, Logger: d.Logger,
		ReadTimeout: d.Search.StoreRead, WriteTimeout: d.Search.StoreWrite,
	})
	if err != nil {
		return storeParts{}, fmt.Errorf("build the search store memory: %w", err)
	}
	if d.Providers.MusicBrainzUserAgent == "" {
		return storeParts{memory: memory}, nil
	}
	filler, err := newFiller(d, facts, queue)
	if err != nil {
		return storeParts{}, err
	}
	return storeParts{memory: memory, filler: filler}, nil
}

func newFiller(d Deps, facts ports.StoreFacts, queue ports.StoreQueue) (*shellstore.Filler, error) {
	client := outbound.MustNewClient("search-store-fill", outbound.Policy{Timeout: storeFillCallTimeout, Retry: outbound.RetryByTransport, Breaker: outbound.BreakerNone}, d.Transport)
	catalog, err := musicbrainz.NewStoreCatalog(client, d.Providers.MusicBrainzUserAgent)
	if err != nil {
		return nil, fmt.Errorf("build the search store catalog: %w", err)
	}
	listens, err := listenbrainz.NewListens(client)
	if err != nil {
		return nil, fmt.Errorf("build the search store listens: %w", err)
	}
	covers, err := coverartarchive.NewStoreCovers(client)
	if err != nil {
		return nil, fmt.Errorf("build the search store covers: %w", err)
	}
	credits, err := itunes.NewStoreCredits(client)
	if err != nil {
		return nil, fmt.Errorf("build the search store credits: %w", err)
	}
	albums, err := ytmusic.NewStoreAlbums(client)
	if err != nil {
		return nil, fmt.Errorf("build the search store albums: %w", err)
	}
	filler, err := shellstore.NewFiller(shellstore.FillerDeps{
		Catalog: catalog, Local: persistence.NewPostgresCatalogMirror(d.Pool), Remote: catalog, Listens: listens, Covers: covers, Credits: credits, Albums: albums, Facts: facts, Queue: queue,
		Lane: BackgroundLane{}, Now: clock.Now, Jitter: random.Real, Logger: d.Logger,
	})
	if err != nil {
		return nil, fmt.Errorf("build the search store filler: %w", err)
	}
	return filler, nil
}

func (p storeParts) fill(ctx context.Context) error {
	if err := p.filler.Fill(ctx); err != nil {
		return fmt.Errorf("fill the search store: %w", err)
	}
	return nil
}
