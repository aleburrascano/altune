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
	if catalog == nil {
		return nil, ErrCatalogRequired
	}
	if memory == nil {
		return nil, ErrMemoryRequired
	}
	if shelf == nil {
		return nil, ErrLibraryRequired
	}
	ask := pipeline.Start("ask", func(ctx context.Context, request albumcore.Request) (albumcore.Known, error) {
		page, err := catalog.AlbumPage(ctx, request.Album)
		if err != nil {
			return albumcore.Known{}, fmt.Errorf("ask youtube music: %w", err)
		}
		return albumcore.Known{Listener: request.Listener, Page: page}, nil
	})
	recall := pipeline.Then(ask, "recall", memory.RecallAlbum)
	own := pipeline.Then(recall, "own", shelf.OwnAlbum)
	view := pipeline.ThenPure(own, "view", albumcore.ViewOf)
	remember := pipeline.Then(view, "remember", memory.RememberAlbum)
	return &Viewer{steps: remember}, nil
}

func (v *Viewer) View(ctx context.Context, request albumcore.Request) (albumcore.View, error) {
	view, err := v.steps.Run(ctx, request)
	if err != nil {
		return albumcore.View{}, fmt.Errorf("view an album: %w", err)
	}
	return view, nil
}
