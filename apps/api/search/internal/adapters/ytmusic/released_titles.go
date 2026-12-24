package ytmusic

import (
	"altune/api/search/internal/core/artist"
	"altune/api/search/internal/core/unreleased"
	"altune/api/search/internal/ports"
	"context"
	"net/http"
)

var _ ports.ReleasedTitles = (*ReleasedTitles)(nil)

type ReleasedTitles struct {
	client *http.Client
}

func NewReleasedTitles(transport http.RoundTripper) *ReleasedTitles {
	return &ReleasedTitles{client: ytmHTTPClient(transport)}
}

func (r *ReleasedTitles) Released(ctx context.Context, channel artist.Channel) (unreleased.Catalog, error) {
	return unreleased.Catalog{}, nil
}
