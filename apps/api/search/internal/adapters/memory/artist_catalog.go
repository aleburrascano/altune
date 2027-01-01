package memory

import (
	"altune/api/search/internal/core/artist"
	"context"
	"fmt"
)

type ArtistCatalog struct {
	Pages map[artist.Channel]artist.Page
	Err   error
}

func (c *ArtistCatalog) ArtistPage(ctx context.Context, channel artist.Channel) (artist.Page, error) {
	if err := ctx.Err(); err != nil {
		return artist.Page{}, fmt.Errorf("memory artist catalog: %w", err)
	}
	if c.Err != nil {
		return artist.Page{}, c.Err
	}
	page, ok := c.Pages[channel]
	if !ok {
		return artist.Page{}, artist.ErrUnknownArtist
	}
	return page, nil
}
