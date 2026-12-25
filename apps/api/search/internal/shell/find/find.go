package find

import (
	"altune/api/search/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"altune/api/shared/pipeline"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	findcore "altune/api/search/internal/core/find"
)

var (
	ErrCatalogRequired  = errors.New("find music: a live catalog is required")
	ErrMemoryRequired   = errors.New("find music: a memory is required")
	ErrEventsRequired   = errors.New("find music: an event store is required")
	ErrLauncherRequired = errors.New("find music: a background launcher is required")
	ErrIDsRequired      = errors.New("find music: a search id source is required")
	ErrClockRequired    = errors.New("find music: a clock is required")
	ErrLoggerRequired   = errors.New("find music: a logger is required")
)

type Memory interface {
	Recall(ctx context.Context, copies findcore.Copies) (findcore.Copies, error)
	Remember(ctx context.Context, slate findcore.Slate) (findcore.Slate, error)
}

type Launcher interface {
	LaunchWithin(parent context.Context, label string, budget time.Duration, fn func(ctx context.Context)) bool
}

type Deps struct {
	Catalog  ports.LiveCatalog
	Memory   Memory
	Events   ports.EventStore
	Launcher Launcher
	IDs      ids.Source
	Now      clock.Func
	Logger   *slog.Logger
}

type Finder struct {
	d     Deps
	steps pipeline.Chain[findcore.Query, findcore.Slate]
}

func New(d Deps) (*Finder, error) {
	if d.Catalog == nil {
		return nil, ErrCatalogRequired
	}
	if d.Memory == nil {
		return nil, ErrMemoryRequired
	}
	ask := pipeline.Start("ask", d.Catalog.Search)
	join := pipeline.ThenPure(ask, "join", findcore.Join)
	recall := pipeline.Then(join, "recall", d.Memory.Recall)
	rank := pipeline.ThenPure(recall, "rank", findcore.Rank)
	slate := pipeline.ThenPure(rank, "slate", findcore.NewSlate)
	remember := pipeline.Then(slate, "remember", d.Memory.Remember)
	return &Finder{d: d, steps: remember}, nil
}

func (f *Finder) Find(ctx context.Context, _ ids.UserId, query findcore.Query) (findcore.Slate, error) {
	slate, err := f.steps.Run(ctx, query)
	if err != nil {
		return findcore.Slate{}, fmt.Errorf("find music: %w", err)
	}
	return slate, nil
}
