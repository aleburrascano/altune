package find

import (
	"altune/api/search/internal/ports"
	"altune/api/shared/pipeline"
	"context"
	"errors"
	"fmt"

	findcore "altune/api/search/internal/core/find"
)

var (
	ErrCatalogRequired = errors.New("find music: a live catalog is required")
	ErrMemoryRequired  = errors.New("find music: a memory is required")
)

type Memory interface {
	Recall(ctx context.Context, copies findcore.Copies) (findcore.Copies, error)
	Remember(ctx context.Context, slate findcore.Slate) (findcore.Slate, error)
}

type Finder struct {
	steps pipeline.Chain[findcore.Query, findcore.Slate]
}

func New(catalog ports.LiveCatalog, memory Memory) (*Finder, error) {
	if catalog == nil {
		return nil, ErrCatalogRequired
	}
	if memory == nil {
		return nil, ErrMemoryRequired
	}
	ask := pipeline.Start("ask", catalog.Search)
	join := pipeline.ThenPure(ask, "join", findcore.Join)
	recall := pipeline.Then(join, "recall", memory.Recall)
	rank := pipeline.ThenPure(recall, "rank", findcore.Rank)
	slate := pipeline.ThenPure(rank, "slate", findcore.NewSlate)
	remember := pipeline.Then(slate, "remember", memory.Remember)
	return &Finder{steps: remember}, nil
}

func (f *Finder) Find(ctx context.Context, query findcore.Query) (findcore.Slate, error) {
	slate, err := f.steps.Run(ctx, query)
	if err != nil {
		return findcore.Slate{}, fmt.Errorf("find music: %w", err)
	}
	return slate, nil
}
