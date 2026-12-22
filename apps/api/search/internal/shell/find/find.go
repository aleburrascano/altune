package find

import (
	findcore "altune/api/search/internal/core/find"
	"altune/api/search/internal/ports"
	"context"
	"errors"
)

var ErrCatalogRequired = errors.New("find music: a live catalog is required")

type Finder struct{}

func New(catalog ports.LiveCatalog) (*Finder, error) {
	return &Finder{}, nil
}

func (f *Finder) Find(ctx context.Context, query findcore.Query) (findcore.Slate, error) {
	return findcore.Slate{}, nil
}
