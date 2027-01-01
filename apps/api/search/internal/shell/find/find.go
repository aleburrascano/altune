package find

import (
	"altune/api/search/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"altune/api/shared/music"
	"altune/api/shared/pipeline"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	eventcore "altune/api/search/internal/core/event"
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
	ErrOwnedRequired    = errors.New("find music: the owned songs are required")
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
	Owned    ports.OwnedSongs
	Launcher Launcher
	IDs      ids.Source
	Now      clock.Func
	Logger   *slog.Logger
}

type Finder struct {
	d     Deps
	steps pipeline.Chain[findcore.Query, findcore.Slate]
}

const recordBudget = 3 * time.Second

func (d Deps) missing() error {
	for _, c := range []struct {
		missing bool
		err     error
	}{
		{d.Catalog == nil, ErrCatalogRequired},
		{d.Memory == nil, ErrMemoryRequired},
		{d.Events == nil, ErrEventsRequired},
		{d.Owned == nil, ErrOwnedRequired},
		{d.Launcher == nil, ErrLauncherRequired},
		{d.IDs == nil, ErrIDsRequired},
		{d.Now == nil, ErrClockRequired},
		{d.Logger == nil, ErrLoggerRequired},
	} {
		if c.missing {
			return c.err
		}
	}
	return nil
}

func New(d Deps) (*Finder, error) {
	if err := d.missing(); err != nil {
		return nil, err
	}
	ask := pipeline.Start("ask", d.Catalog.Search)
	join := pipeline.ThenPure(ask, "join", findcore.Join)
	recall := pipeline.Then(join, "recall", d.Memory.Recall)
	rank := pipeline.ThenPure(recall, "rank", findcore.Rank)
	slate := pipeline.ThenPure(rank, "slate", findcore.NewSlate)
	remember := pipeline.Then(slate, "remember", d.Memory.Remember)
	return &Finder{d: d, steps: remember}, nil
}

func (f *Finder) Find(ctx context.Context, user ids.UserId, query findcore.Query) (findcore.Slate, error) {
	slate, err := f.steps.Run(ctx, query)
	if err != nil {
		return findcore.Slate{}, fmt.Errorf("find music: %w", err)
	}
	slate.ID = eventcore.SearchID(f.d.IDs().String())
	f.record(ctx, user, slate)
	return f.own(ctx, user, slate), nil
}

func (f *Finder) own(ctx context.Context, user ids.UserId, slate findcore.Slate) findcore.Slate {
	if ids.GuardNotSystem(user) != nil {
		return slate
	}
	saved, ok := f.d.Owned.Owned(ctx, user)
	if !ok {
		return slate
	}
	return findcore.Own(slate, saved)
}

func (f *Finder) record(ctx context.Context, user ids.UserId, slate findcore.Slate) {
	if ids.GuardNotSystem(user) != nil {
		return
	}
	shown := slate.Count()
	payload, err := eventcore.NewEventPayload(
		eventcore.Field("result_count", shown),
		eventcore.Field(eventcore.PayloadKeyZeroResult, shown == 0),
	)
	if err != nil {
		f.d.Logger.WarnContext(ctx, "search.find.record_payload_failed", slog.String(logging.KeyError, err.Error()))
		return
	}
	event := eventcore.InteractionEvent{
		OccurredAt: f.d.Now().UTC(),
		UserId:     user,
		Type:       eventcore.InteractionTypeSearchPerformed,
		QueryNorm:  music.NormalizeForMatch(slate.Query.Text()),
		SearchId:   slate.ID,
		Payload:    payload,
	}
	f.d.Launcher.LaunchWithin(ctx, "search.find.record", recordBudget, func(bgCtx context.Context) {
		if err := f.d.Events.Append(bgCtx, event); err != nil {
			f.d.Logger.WarnContext(bgCtx, "search.find.record_failed", slog.String("search_id", string(event.SearchId)), slog.String(logging.KeyError, err.Error()))
		}
	})
}
