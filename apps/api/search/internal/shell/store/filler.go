package store

import (
	"altune/api/search/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/random"
	"context"
	"errors"
	"log/slog"
)

var (
	ErrCatalogRequired = errors.New("search store fill: a catalog is required")
	ErrListensRequired = errors.New("search store fill: a listen count source is required")
	ErrCoversRequired  = errors.New("search store fill: a cover source is required")
	ErrCreditsRequired = errors.New("search store fill: a copyright source is required")
	ErrLaneRequired    = errors.New("search store fill: a lane is required")
)

type FillerDeps struct {
	Catalog ports.Catalog
	Listens ports.Listens
	Covers  ports.Covers
	Credits ports.Credits
	Facts   ports.StoreFacts
	Queue   ports.StoreQueue
	Lane    ports.FillLane
	Now     clock.Func
	Jitter  random.Unit
	Logger  *slog.Logger
}

type Filler struct {
	d FillerDeps
}

func NewFiller(d FillerDeps) (*Filler, error) {
	return &Filler{d: d}, nil
}

func (f *Filler) Fill(ctx context.Context) error {
	return nil
}
