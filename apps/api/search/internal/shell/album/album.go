package album

import (
	"altune/api/search/internal/ports"
	"altune/api/shared/pipeline"
	"context"
	"errors"
	"fmt"

	albumcore "altune/api/search/internal/core/album"
)

var (
	ErrCatalogRequired = errors.New("view an album: an album catalog is required")
	ErrMemoryRequired  = errors.New("view an album: a memory is required")
	ErrLibraryRequired = errors.New("view an album: a library is required")
)

type Memory interface {
	RecallAlbum(ctx context.Context, known albumcore.Known) (albumcore.Known, error)
	RememberAlbum(ctx context.Context, view albumcore.View) (albumcore.View, error)
}

type Shelf interface {
	OwnAlbum(ctx context.Context, known albumcore.Known) (albumcore.Known, error)
}

type Viewer struct {
	steps pipeline.Chain[albumcore.Request, albumcore.View]
}

func New(catalog ports.AlbumCatalog, memory Memory, shelf Shelf) (*Viewer, error) {
	ask := pipeline.Start("ask", func(context.Context, albumcore.Request) (albumcore.Known, error) { return albumcore.Known{}, nil })
	return &Viewer{steps: pipeline.ThenPure(ask, "view", albumcore.ViewOf)}, nil
}

func (v *Viewer) View(ctx context.Context, request albumcore.Request) (albumcore.View, error) {
	view, err := v.steps.Run(ctx, request)
	if err != nil {
		return albumcore.View{}, fmt.Errorf("view an album: %w", err)
	}
	return view, nil
}
