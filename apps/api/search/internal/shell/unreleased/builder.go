package unreleased

import (
	"altune/api/search/internal/core/artist"
	"altune/api/search/internal/core/unreleased"
	"altune/api/search/internal/ports"
	"altune/api/shared/clock"
	"context"
	"errors"
	"log/slog"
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
}

type Built struct {
	Name     string
	Songs    []unreleased.Song
	Complete bool
}

type Builder struct {
	d BuilderDeps
}

func NewBuilder(d BuilderDeps) (*Builder, error) { return &Builder{d: d}, nil }

func (b *Builder) Build(ctx context.Context, channel artist.Channel) (Built, error) {
	return Built{}, nil
}
