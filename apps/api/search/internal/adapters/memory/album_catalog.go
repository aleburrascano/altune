package memory

import (
	"altune/api/search/internal/core/album"
	"context"
)

type AlbumCatalog struct {
	Pages map[album.ID]album.Page
	Err   error
}

func (c *AlbumCatalog) AlbumPage(ctx context.Context, id album.ID) (album.Page, error) {
	return album.Page{}, nil
}
