package memory

import (
	"altune/api/search/internal/core/artist"
	"context"
)

type ArtistCatalog struct {
	Pages map[artist.Channel]artist.Page
	Err   error
}

func (c *ArtistCatalog) ArtistPage(ctx context.Context, channel artist.Channel) (artist.Page, error) {
	return artist.Page{}, nil
}
