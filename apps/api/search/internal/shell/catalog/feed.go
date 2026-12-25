package catalog

import (
	"altune/api/search/internal/ports"
	"altune/api/shared/clock"
	"context"
	"log/slog"
)

type FeedDeps struct {
	Feed   ports.CatalogFeed
	Mirror ports.CatalogMirror
	Now    clock.Func
	Logger *slog.Logger
}

type Feed struct {
	d FeedDeps
}

func NewFeed(d FeedDeps) (*Feed, error) {
	return &Feed{d: d}, nil
}

func (f *Feed) Run(ctx context.Context) error {
	return nil
}
