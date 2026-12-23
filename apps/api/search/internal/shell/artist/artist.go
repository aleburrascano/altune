package artist

import (
	"altune/api/search/internal/ports"
	"context"
	"errors"

	artistcore "altune/api/search/internal/core/artist"
)

var (
	ErrCatalogRequired = errors.New("view an artist: an artist catalog is required")
	ErrMemoryRequired  = errors.New("view an artist: a memory is required")
)

type Memory interface {
	RecallArtist(ctx context.Context, page artistcore.Page) (artistcore.Known, error)
	RememberArtist(ctx context.Context, view artistcore.View) (artistcore.View, error)
}

type Viewer struct{}

func New(catalog ports.ArtistCatalog, memory Memory) (*Viewer, error) {
	return &Viewer{}, nil
}

func (v *Viewer) View(ctx context.Context, channel artistcore.Channel) (artistcore.View, error) {
	return artistcore.View{}, nil
}
