package find

import (
	"altune/api/search/internal/ports"
	"altune/api/shared/pipeline"
	"context"
	"errors"
	"fmt"

	findcore "altune/api/search/internal/core/find"
)

var ErrCatalogRequired = errors.New("find music: a live catalog is required")

type Finder struct {
	steps pipeline.Chain[findcore.Query, findcore.Slate]
}

func New(catalog ports.LiveCatalog) (*Finder, error) {
	if catalog == nil {
		return nil, ErrCatalogRequired
	}
	ask := pipeline.Start("ask", catalog.Search)
	join := pipeline.ThenPure(ask, "join", findcore.Join)
	rank := pipeline.ThenPure(join, "rank", findcore.Rank)
	slate := pipeline.ThenPure(rank, "slate", findcore.NewSlate)
	return &Finder{steps: slate}, nil
}

func (f *Finder) Find(ctx context.Context, query findcore.Query) (findcore.Slate, error) {
	slate, err := f.steps.Run(ctx, query)
	if err != nil {
		return findcore.Slate{}, fmt.Errorf("find music: %w", err)
	}
	return slate, nil
}
