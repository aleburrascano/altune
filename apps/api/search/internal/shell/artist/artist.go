package artist

import (
	"altune/api/search/internal/ports"
	"altune/api/shared/ids"
	"altune/api/shared/pipeline"
	"context"
	"errors"
	"fmt"

	artistcore "altune/api/search/internal/core/artist"
)

var (
	ErrCatalogRequired = errors.New("view an artist: an artist catalog is required")
	ErrMemoryRequired  = errors.New("view an artist: a memory is required")
	ErrOwnedRequired   = errors.New("view an artist: the owned songs are required")
)

type Memory interface {
	RecallArtist(ctx context.Context, page artistcore.Page) (artistcore.Known, error)
	RememberArtist(ctx context.Context, view artistcore.View) (artistcore.View, error)
}

type Viewer struct {
	steps pipeline.Chain[artistcore.Channel, artistcore.View]
	owned ports.OwnedSongs
}

func New(catalog ports.ArtistCatalog, memory Memory, owned ports.OwnedSongs) (*Viewer, error) {
	switch {
	case catalog == nil:
		return nil, ErrCatalogRequired
	case memory == nil:
		return nil, ErrMemoryRequired
	case owned == nil:
		return nil, ErrOwnedRequired
	}
	ask := pipeline.Start("ask", catalog.ArtistPage)
	recall := pipeline.Then(ask, "recall", memory.RecallArtist)
	sections := pipeline.ThenPure(recall, "sections", artistcore.ViewOf)
	remember := pipeline.Then(sections, "remember", memory.RememberArtist)
	return &Viewer{steps: remember, owned: owned}, nil
}

func (v *Viewer) View(ctx context.Context, req artistcore.Request) (artistcore.View, error) {
	view, err := v.steps.Run(ctx, req.Channel)
	if err != nil {
		return artistcore.View{}, fmt.Errorf("view an artist: %w", err)
	}
	if ids.GuardNotSystem(req.Listener) != nil {
		return view, nil
	}
	saved, ok := v.owned.Owned(ctx, req.Listener)
	if !ok {
		return view, nil
	}
	return artistcore.OwnView(view, saved), nil
}
