package memory

import (
	"altune/api/search/internal/core/catalog"
	"context"
	"time"
)

type CatalogMirror struct {
	Err error
}

func NewCatalogMirror() *CatalogMirror {
	return &CatalogMirror{}
}

func (m *CatalogMirror) Load(ctx context.Context, fill func(put func(catalog.KeptRow) error) (catalog.Origin, error), now time.Time) error {
	return nil
}

func (m *CatalogMirror) Apply(ctx context.Context, applied catalog.Applied, now time.Time) error {
	return nil
}

func (m *CatalogMirror) State(ctx context.Context) (catalog.State, error) {
	return catalog.State{}, nil
}

func (m *CatalogMirror) Rows(table string) [][]catalog.Cell {
	return nil
}
