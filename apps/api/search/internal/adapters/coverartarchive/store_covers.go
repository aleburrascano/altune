package coverartarchive

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/store"
	"context"
	"errors"
	"net/http"
)

var ErrStoreClientRequired = errors.New("coverartarchive store covers: an HTTP client is required")

type StoreCovers struct {
	client *http.Client
}

func NewStoreCovers(client *http.Client) (*StoreCovers, error) {
	return &StoreCovers{client: client}, nil
}

func (c *StoreCovers) Front(ctx context.Context, releaseGroup core.MusicBrainzID) (store.Cover, error) {
	return store.Cover{}, nil
}
