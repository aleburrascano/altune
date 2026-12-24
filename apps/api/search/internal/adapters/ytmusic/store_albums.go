package ytmusic

import (
	"altune/api/platform/outbound"
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/album"
	"altune/api/search/internal/core/artist"
	"altune/api/search/internal/core/store"
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

var ErrStoreAlbumsClientRequired = errors.New("ytmusic store albums: an HTTP client is required")

type StoreAlbums struct {
	client *http.Client
}

func NewStoreAlbums(client *http.Client) (*StoreAlbums, error) {
	if client == nil {
		return nil, ErrStoreAlbumsClientRequired
	}
	return &StoreAlbums{client: ytmHTTPClient(client.Transport)}, nil
}

func (a *StoreAlbums) FindAlbums(ctx context.Context, query string) ([]artist.AlbumHit, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("ytmusic album search: %w", err)
	}
	result, err := ytmSearch(ctx, a.client, query, ytmAlbumFilter)
	if err != nil {
		return nil, fillError(err)
	}
	if !result.Searched {
		return nil, errYTMNoSearchResults
	}
	hits := make([]artist.AlbumHit, 0, len(result.Albums))
	for _, found := range result.Albums {
		id, err := album.NewID(found.BrowseID)
		if err != nil || found.Title == "" {
			continue
		}
		hits = append(hits, artist.AlbumHit{
			ID: id, URL: ytmBrowseURL + found.BrowseID, Title: found.Title, Artists: found.Names, Year: year(found.Year),
			Release:  core.ParseRecordType(strings.ToLower(strings.TrimSpace(found.Type))),
			Image:    largestYTThumbnail(found.Thumbnails),
			Explicit: found.IsExplicit,
		})
	}
	return hits, nil
}

func fillError(err error) error {
	var refused refusal
	switch {
	case errors.Is(err, outbound.ErrBackgroundHalted), errors.As(err, &refused) && refused.Refused():
		return &store.RefusedError{Err: err}
	case errors.Is(err, outbound.ErrNoSpareCapacity):
		return fmt.Errorf("ytmusic album search: %w: %w", store.ErrBusy, err)
	}
	return fmt.Errorf("ytmusic album search: %w", err)
}
