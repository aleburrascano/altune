package ytmusic

import (
	"altune/api/search/internal/core/artist"
	"context"
	"net/http"
)

type StoreAlbums struct {
	client *http.Client
}

func NewStoreAlbums(transport http.RoundTripper) *StoreAlbums {
	return &StoreAlbums{client: ytmHTTPClient(transport)}
}

func (a *StoreAlbums) FindAlbums(ctx context.Context, query string) ([]artist.AlbumHit, error) {
	return nil, nil
}
