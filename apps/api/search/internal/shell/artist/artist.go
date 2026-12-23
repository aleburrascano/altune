package artist

import (
	"altune/api/search/internal/ports"
	"altune/api/shared/pipeline"
	"context"
	"errors"
	"fmt"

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

type Viewer struct {
	steps pipeline.Chain[artistcore.Channel, artistcore.View]
}

func New(catalog ports.ArtistCatalog, memory Memory) (*Viewer, error) {
	if catalog == nil {
		return nil, ErrCatalogRequired
	}
	if memory == nil {
		return nil, ErrMemoryRequired
	}
	ask := pipeline.Start("ask", catalog.ArtistPage)
	recall := pipeline.Then(ask, "recall", memory.RecallArtist)
	sections := pipeline.ThenPure(recall, "sections", artistcore.ViewOf)
	remember := pipeline.Then(sections, "remember", memory.RememberArtist)
	return &Viewer{steps: remember}, nil
}

func (v *Viewer) View(ctx context.Context, channel artistcore.Channel) (artistcore.View, error) {
	view, err := v.steps.Run(ctx, channel)
	if err != nil {
		return artistcore.View{}, fmt.Errorf("view an artist: %w", err)
	}
	return view, nil
}
