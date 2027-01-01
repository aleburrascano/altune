package wiring

import (
	"altune/api/platform/outbound"
	"altune/api/search/internal/adapters/cache"
	"altune/api/search/internal/adapters/fansheets"
	"altune/api/search/internal/adapters/genius"
	"altune/api/search/internal/adapters/handler"
	"altune/api/search/internal/adapters/itunes"
	"altune/api/search/internal/adapters/persistence"
	"altune/api/search/internal/adapters/wikidata"
	"altune/api/search/internal/adapters/ytmusic"
	"altune/api/search/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/random"
	"context"
	"fmt"

	shellunreleased "altune/api/search/internal/shell/unreleased"
)

type unreleasedParts struct {
	handler *handler.UnreleasedHandler
	worker  *shellunreleased.Worker
}

func newUnreleasedParts(d Deps, owned ports.OwnedSongs) (unreleasedParts, error) {
	if d.Pool == nil || d.Replay {
		return unreleasedParts{}, nil
	}
	builds := persistence.NewPostgresUnreleasedBuilds(d.Pool)
	reader, err := shellunreleased.NewReader(shellunreleased.ReaderDeps{Builds: builds, Owned: owned, Now: clock.Now, Logger: d.Logger})
	if err != nil {
		return unreleasedParts{}, fmt.Errorf("build the unreleased reader: %w", err)
	}
	h, err := handler.NewUnreleasedHandler(reader, d.RateLimits.Content, clock.Now)
	if err != nil {
		return unreleasedParts{}, fmt.Errorf("build the unreleased handler: %w", err)
	}
	if d.Providers.GoogleSheetsAPIKey == "" || d.Providers.GeniusAccessToken == "" || d.Providers.MusicBrainzUserAgent == "" {
		return unreleasedParts{handler: h}, nil
	}
	sheets, err := newFanSheets(d)
	if err != nil {
		return unreleasedParts{}, err
	}
	worker, err := newUnreleasedWorker(d, builds, sheets)
	if err != nil {
		return unreleasedParts{}, err
	}
	return unreleasedParts{handler: h, worker: worker}, nil
}

func newFanSheets(d Deps) (*fansheets.Client, error) {
	index, err := cache.NewRedisTrackerIndexCache(d.Redis, cache.NewSignal(d.CacheOps, clock.Now))
	if err != nil {
		return nil, fmt.Errorf("build the tracker index cache: %w", err)
	}
	client := outbound.MustNewClient("search-providers", outbound.Policy{Timeout: d.ProviderTimeout, Retry: outbound.RetryByTransport, Breaker: outbound.BreakerNone}, d.Transport)
	sheets, err := fansheets.NewClient(client, d.Providers.GoogleSheetsAPIKey, d.Providers.TrackerHubSheetID, index)
	if err != nil {
		return nil, fmt.Errorf("build the tracker sheet client: %w", err)
	}
	return sheets, nil
}

func newUnreleasedWorker(d Deps, builds ports.UnreleasedBuilds, sheets ports.FanSheets) (*shellunreleased.Worker, error) {
	client := outbound.MustNewClient("search-unreleased-build", outbound.Policy{Timeout: storeFillCallTimeout, Retry: outbound.RetryByTransport, Breaker: outbound.BreakerNone}, d.Transport)
	credited, err := itunes.NewStoreCredits(client)
	if err != nil {
		return nil, fmt.Errorf("build the unreleased credited titles: %w", err)
	}
	pages, err := wikidata.NewPages(client, d.Providers.MusicBrainzUserAgent)
	if err != nil {
		return nil, fmt.Errorf("build the unreleased Genius pages: %w", err)
	}
	songs, err := genius.NewUnreleasedSongs(client, d.Providers.GeniusAccessToken, clock.Now)
	if err != nil {
		return nil, fmt.Errorf("build the unreleased Genius songs: %w", err)
	}
	builder, err := shellunreleased.NewBuilder(shellunreleased.BuilderDeps{
		Links: persistence.NewPostgresStoreFacts(d.Pool), Released: ytmusic.NewReleasedTitles(d.Transport), Credited: credited, Pages: pages,
		Genius: songs, Details: persistence.NewPostgresGeniusDetails(d.Pool), Sheets: sheets, Lane: BackgroundLane{}, Now: clock.Now, Logger: d.Logger,
	})
	if err != nil {
		return nil, fmt.Errorf("build the unreleased builder: %w", err)
	}
	worker, err := shellunreleased.NewWorker(shellunreleased.WorkerDeps{Builds: builds, Builder: builder, Now: clock.Now, Jitter: random.Real, Logger: d.Logger})
	if err != nil {
		return nil, fmt.Errorf("build the unreleased worker: %w", err)
	}
	return worker, nil
}

func (p unreleasedParts) build(ctx context.Context) error {
	if err := p.worker.Work(ctx); err != nil {
		return fmt.Errorf("build the unreleased songs of an artist: %w", err)
	}
	return nil
}
