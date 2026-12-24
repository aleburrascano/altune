package memory

import (
	"altune/api/search/internal/core/album"
	"context"
	"fmt"
)

type AlbumCatalog struct {
	Pages map[album.ID]album.Page
	Err   error
}

func (c *AlbumCatalog) AlbumPage(ctx context.Context, id album.ID) (album.Page, error) {
	if err := ctx.Err(); err != nil {
		return album.Page{}, fmt.Errorf("memory album catalog: %w", err)
	}
	if c.Err != nil {
		return album.Page{}, c.Err
	}
	page, ok := c.Pages[id]
	if !ok {
		return album.Page{}, album.ErrUnknownAlbum
	}
	return page, nil
}
