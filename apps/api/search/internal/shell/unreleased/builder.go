package unreleased

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/artist"
	"altune/api/search/internal/core/store"
	"altune/api/search/internal/core/unreleased"
	"altune/api/search/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/logging"
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"
)

var (
	ErrLinksRequired    = errors.New("unreleased builder: the artist links are required")
	ErrReleasedRequired = errors.New("unreleased builder: the released titles are required")
	ErrCreditedRequired = errors.New("unreleased builder: the credited songs are required")
	ErrPagesRequired    = errors.New("unreleased builder: the Genius page lookup is required")
	ErrGeniusRequired   = errors.New("unreleased builder: the Genius songs are required")
	ErrDetailsRequired  = errors.New("unreleased builder: the Genius detail store is required")
	ErrSheetsRequired   = errors.New("unreleased builder: the fan sheets are required")
	ErrLaneRequired     = errors.New("unreleased builder: a lane is required")
	ErrClockRequired    = errors.New("unreleased: a clock is required")
	ErrLoggerRequired   = errors.New("unreleased: a logger is required")

	errBuildEnded = errors.New("unreleased builder: the build's deadline ended it")
)

type BuilderDeps struct {
	Links    ports.ArtistLinks
	Released ports.ReleasedTitles
	Credited ports.CreditedSongs
	Pages    ports.GeniusPages
	Genius   ports.GeniusSongs
	Details  ports.GeniusDetails
	Sheets   ports.FanSheets
	Lane     ports.FillLane
	Now      clock.Func
	Logger   *slog.Logger
	Deadline time.Duration
}

type Built struct {
	Name     string
	Songs    []unreleased.Song
	Complete bool
}

type Builder struct {
	d BuilderDeps
}

func NewBuilder(d BuilderDeps) (*Builder, error) {
	switch {
	case d.Links == nil:
		return nil, ErrLinksRequired
	case d.Released == nil:
		return nil, ErrReleasedRequired
	case d.Credited == nil:
		return nil, ErrCreditedRequired
	case d.Pages == nil:
		return nil, ErrPagesRequired
	case d.Genius == nil:
		return nil, ErrGeniusRequired
	case d.Details == nil:
		return nil, ErrDetailsRequired
	case d.Sheets == nil:
		return nil, ErrSheetsRequired
	case d.Lane == nil:
		return nil, ErrLaneRequired
	case d.Now == nil:
		return nil, ErrClockRequired
	case d.Logger == nil:
		return nil, ErrLoggerRequired
	}
	d.Deadline = cmp.Or(d.Deadline, unreleased.BuildDeadline)
	return &Builder{d: d}, nil
}

type buildRun struct {
	links    store.ArtistFacts
	name     string
	released unreleased.Released
	complete bool
}

func (b *Builder) Build(ctx context.Context, channel artist.Channel) (Built, error) {
	ctx, cancel := context.WithTimeoutCause(ctx, b.d.Deadline, errBuildEnded)
	defer cancel()
	links, err := b.d.Links.ArtistFacts(ctx, channel.ID())
	if err != nil {
		return Built{}, fmt.Errorf("read the links of the artist: %w", err)
	}
	linked := links.Link.Link.Outcome() == store.OutcomeLinked && links.MusicBrainz != ""
	if !links.Found {
		return Built{}, unreleased.ErrNotReady
	}
	if linked && !links.Detailed {
		return Built{}, unreleased.ErrNotDetailed
	}
	if linked && links.Genius.Valid() {
		if err := b.withinBudget(); err != nil {
			return Built{}, err
		}
	}
	outside := b.d.Lane.Enter(ctx)
	catalog, err := b.d.Released.Released(outside, channel)
	if err != nil {
		return Built{}, fmt.Errorf("read the released titles: %w", err)
	}
	run := &buildRun{links: links, name: catalog.Name, complete: true}
	titles := slices.Clone(catalog.Titles)
	if linked {
		credited, err := b.creditedTitles(outside, run)
		if err != nil {
			return Built{}, err
		}
		titles = append(titles, credited...)
	}
	run.released = unreleased.NewReleased(titles, catalog.Albums)
	var genius []unreleased.Song
	if linked {
		genius, err = b.geniusSongs(outside, run)
	}
	if err != nil {
		return Built{}, err
	}
	sheets, complete, err := b.d.Sheets.SheetSongs(outside, run.name)
	if err != nil {
		b.partial(outside, run, "sheet_songs", err)
	}
	if !complete {
		run.complete = false
	}
	return Built{Name: run.name, Songs: unreleased.Assemble(genius, sheets, run.released), Complete: run.complete}, nil
}

func (b *Builder) partial(ctx context.Context, run *buildRun, step string, err error) {
	run.complete = false
	b.d.Logger.WarnContext(ctx, "search.unreleased.source_failed", slog.String("step", step), slog.String(logging.KeyError, err.Error()))
}

func (b *Builder) creditedTitles(ctx context.Context, run *buildRun) ([]string, error) {
	if !run.links.Apple.Valid() {
		return nil, nil
	}
	credited, err := b.d.Credited.CreditedTitles(ctx, run.links.Apple)
	if errors.Is(err, store.ErrBusy) {
		return nil, fmt.Errorf("ask Apple: %w", err)
	}
	if err != nil {
		b.partial(ctx, run, "credited_titles", err)
	}
	return credited, nil
}

func (b *Builder) geniusPage(ctx context.Context, run *buildRun) store.GeniusPage {
	if run.links.Genius.Valid() {
		return run.links.Genius
	}
	if !run.links.Wikidata.Valid() {
		return ""
	}
	page, err := b.d.Pages.GeniusPageOf(ctx, run.links.Wikidata)
	if err != nil {
		b.partial(ctx, run, "wikidata_page", err)
		return ""
	}
	if !page.Valid() {
		return ""
	}
	return page
}

func (b *Builder) geniusSongs(ctx context.Context, run *buildRun) ([]unreleased.Song, error) {
	page := b.geniusPage(ctx, run)
	if page == "" {
		return nil, nil
	}
	if err := b.withinBudget(); err != nil {
		return nil, err
	}
	id, found, err := b.d.Genius.FindArtist(ctx, run.name, page)
	if err != nil {
		return nil, b.geniusFailed(ctx, run, "genius_artist", err)
	}
	if !found {
		return nil, nil
	}
	listed, err := b.d.Genius.ArtistSongs(ctx, id)
	if err != nil {
		return nil, b.geniusFailed(ctx, run, "genius_songs", err)
	}
	songs := unreleased.DropReleased(unreleased.CreditedSongs(listed, id), run.released)
	details, err := b.details(ctx, run, unreleased.DetailWanted(songs))
	if err != nil {
		return nil, err
	}
	return unreleased.WithDetails(songs, details, run.released), nil
}

func (b *Builder) details(ctx context.Context, run *buildRun, wanted []core.GeniusID) (map[core.GeniusID]unreleased.Detail, error) {
	details, err := b.d.Details.Details(ctx, wanted, b.d.Now())
	if err != nil {
		b.d.Logger.WarnContext(ctx, "search.unreleased.details_unread", slog.String(logging.KeyError, err.Error()))
		details = map[core.GeniusID]unreleased.Detail{}
	}
	for _, id := range wanted {
		if _, stored := details[id]; stored {
			continue
		}
		if err := b.askDetail(ctx, run, id, details); err != nil {
			return nil, err
		}
		if _, asked := details[id]; !asked && ctx.Err() != nil {
			return details, stopped(ctx)
		}
	}
	return details, nil
}

func stopped(ctx context.Context) error {
	cause := context.Cause(ctx)
	if errors.Is(cause, errBuildEnded) {
		return nil
	}
	return fmt.Errorf("ask Genius: the build was stopped: %w", cause)
}

func (b *Builder) askDetail(ctx context.Context, run *buildRun, id core.GeniusID, details map[core.GeniusID]unreleased.Detail) error {
	if err := b.withinBudget(); err != nil {
		return err
	}
	detail, err := b.d.Genius.SongDetail(ctx, id)
	if err != nil {
		return b.geniusFailed(ctx, run, "genius_detail", err)
	}
	details[id] = detail
	if err := b.d.Details.SaveDetail(ctx, id, detail, b.d.Now()); err != nil {
		b.d.Logger.WarnContext(ctx, "search.unreleased.detail_unsaved", slog.String(logging.KeyError, err.Error()))
	}
	return nil
}

func (b *Builder) geniusFailed(ctx context.Context, run *buildRun, step string, err error) error {
	var refused *store.RefusedError
	if errors.As(err, &refused) || errors.Is(err, store.ErrBusy) {
		return fmt.Errorf("ask Genius: %w", err)
	}
	b.partial(ctx, run, step, err)
	return nil
}

func (b *Builder) withinBudget() error {
	now := b.d.Now()
	until, paused := unreleased.PauseOf(b.d.Genius.Budget(), now)
	if !paused {
		return nil
	}
	return fmt.Errorf("ask Genius: %w", &store.RefusedError{RetryAfter: until.Sub(now), Err: unreleased.ErrBudgetSpent})
}
