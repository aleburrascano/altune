package wiring

import (
	"altune/api/platform/outbound"
	"altune/api/search/internal/adapters/musicbrainz"
	"altune/api/search/internal/adapters/persistence"
	"altune/api/shared/clock"
	"context"
	"fmt"
	"time"

	shellcatalog "altune/api/search/internal/shell/catalog"
)

const (
	catalogDumpTimeout   = 6 * time.Hour
	catalogPacketTimeout = 10 * time.Minute
)

type catalogParts struct {
	loader *shellcatalog.Loader
	feed   *shellcatalog.Feed
}

func newCatalogParts(d Deps) (catalogParts, error) {
	if d.Pool == nil {
		return catalogParts{}, nil
	}
	if d.CatalogTransport == nil {
		return catalogParts{}, fmt.Errorf("%w CatalogTransport, the no-retry transport of the catalog dump and feed", errDepsMissing)
	}
	mirror := persistence.NewPostgresCatalogMirror(d.Pool)
	dumpClient, err := outbound.NewClient("search-catalog-dump", outbound.Policy{Timeout: catalogDumpTimeout, Retry: outbound.RetryNone, Breaker: outbound.BreakerNone}, d.CatalogTransport)
	if err != nil {
		return catalogParts{}, fmt.Errorf("build the catalog dump client: %w", err)
	}
	dump, err := musicbrainz.NewDump(dumpClient, musicbrainz.DumpBase)
	if err != nil {
		return catalogParts{}, fmt.Errorf("build the catalog dump: %w", err)
	}
	loader, err := shellcatalog.NewLoader(shellcatalog.LoaderDeps{Dump: dump, Mirror: mirror, Now: clock.Now, Logger: d.Logger})
	if err != nil {
		return catalogParts{}, fmt.Errorf("build the catalog loader: %w", err)
	}
	if d.Providers.MusicBrainzToken == "" {
		return catalogParts{loader: loader}, nil
	}
	packetClient, err := outbound.NewClient("search-catalog-feed", outbound.Policy{Timeout: catalogPacketTimeout, Retry: outbound.RetryNone, Breaker: outbound.BreakerNone}, d.CatalogTransport)
	if err != nil {
		return catalogParts{}, fmt.Errorf("build the catalog feed client: %w", err)
	}
	packets, err := musicbrainz.NewReplication(packetClient, musicbrainz.ReplicationBase, d.Providers.MusicBrainzToken)
	if err != nil {
		return catalogParts{}, fmt.Errorf("build the catalog feed source: %w", err)
	}
	feed, err := shellcatalog.NewFeed(shellcatalog.FeedDeps{Feed: packets, Mirror: mirror, Now: clock.Now, Logger: d.Logger})
	if err != nil {
		return catalogParts{}, fmt.Errorf("build the catalog feed: %w", err)
	}
	return catalogParts{loader: loader, feed: feed}, nil
}

func (p catalogParts) load(ctx context.Context) error {
	if err := p.loader.Load(ctx); err != nil {
		return fmt.Errorf("load the catalog mirror: %w", err)
	}
	return nil
}

func (p catalogParts) run(ctx context.Context) error {
	if err := p.feed.Run(ctx); err != nil {
		return fmt.Errorf("feed the catalog mirror: %w", err)
	}
	return nil
}
