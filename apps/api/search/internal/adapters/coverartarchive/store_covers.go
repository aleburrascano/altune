package coverartarchive

import (
	"altune/api/search/internal/adapters/providers"
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/store"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
)

var ErrStoreClientRequired = errors.New("coverartarchive store covers: an HTTP client is required")

type StoreCovers struct {
	client *http.Client
}

func NewStoreCovers(client *http.Client) (*StoreCovers, error) {
	if client == nil {
		return nil, ErrStoreClientRequired
	}
	noRedirects := *client
	noRedirects.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &StoreCovers{client: &noRedirects}, nil
}

func (c *StoreCovers) Front(ctx context.Context, releaseGroup core.MusicBrainzID) (store.Cover, error) {
	front := "https://coverartarchive.org/release-group/" + url.PathEscape(string(releaseGroup)) + "/front-500"
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, front, http.NoBody)
	if err != nil {
		return store.Cover{}, fmt.Errorf("cover art archive front: %w", err)
	}
	answer, err := providers.FillCall(c.client, req)
	if err != nil {
		return store.Cover{}, fmt.Errorf("cover art archive front: %w", err)
	}
	switch answer.Status {
	case http.StatusOK, http.StatusFound, http.StatusSeeOther, http.StatusTemporaryRedirect, http.StatusMovedPermanently, http.StatusPermanentRedirect:
		return store.Cover{URL: front, Found: true}, nil
	default:
		return store.Cover{}, nil
	}
}
