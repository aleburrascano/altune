package service

import (
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"altune/api/shared/logging"
	"altune/api/shared/parallel"
	"altune/api/shared/redact"
	"context"
	"log/slog"
	"sync"
)

const (
	catalogTitlesTrackLimit       = 50
	catalogTitlesAlbumLimit       = 200
	catalogAlbumTracksConcurrency = 8
)

func isPartial(resp *ContentFetchResponse) bool {
	return resp != nil && resp.Partial
}

func albumsOf(resp *ContentFetchResponse) []domain.SearchResult {
	if resp == nil {
		return nil
	}
	return resp.Items
}

type tracklistTitles struct {
	mu       sync.Mutex
	titles   []string
	complete bool
}

func (t *tracklistTitles) add(tracks []domain.SearchResult) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, track := range tracks {
		t.titles = append(t.titles, track.Title)
	}
}

func (t *tracklistTitles) markIncomplete() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.complete = false
}

type tracklistLister struct {
	providers map[domain.Provider]ports.AlbumContentProvider
}

func (s tracklistLister) albumTracklistTitles(ctx context.Context, albums []domain.SearchResult) (titles []string, complete bool) {
	collected := &tracklistTitles{complete: true}
	g := parallel.New("artist_content.tracklist_panic", catalogAlbumTracksConcurrency)
	for _, album := range albums {
		if source, lister, ok := s.tracklistSource(album); ok {
			g.Go(ctx, func() { fetchTracklist(ctx, source, lister, collected) })
		}
	}
	if g.Wait() != nil {
		collected.markIncomplete()
	}
	return collected.titles, collected.complete
}

func fetchTracklist(ctx context.Context, source domain.ProviderLink, lister ports.AlbumContentProvider, into *tracklistTitles) {
	tracks, err := lister.GetAlbumTracks(ctx, source.Provider, string(source.ExternalID))
	if err != nil {
		into.markIncomplete()
		slog.WarnContext(ctx, "catalog_titles.album_tracks_failed",
			"provider", source.Provider.String(), "album_id", source.ExternalID, logging.KeyError, redact.Secrets(err.Error()))
		return
	}
	into.add(tracks)
}

func (s tracklistLister) tracklistSource(album domain.SearchResult) (domain.ProviderLink, ports.AlbumContentProvider, bool) {
	for _, source := range album.Sources {
		if source.ExternalID == "" {
			continue
		}
		if lister, ok := s.providers[source.Provider]; ok {
			return source, lister, true
		}
	}
	return domain.ProviderLink{}, nil, false
}
