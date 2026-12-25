package catalog

import (
	"altune/api/search/internal/ports"
	"altune/api/shared/clock"
	"context"
	"errors"
	"log/slog"
)

var (
	ErrDumpRequired   = errors.New("search catalog: a dump is required")
	ErrMirrorRequired = errors.New("search catalog: a mirror is required")
	ErrFeedRequired   = errors.New("search catalog: a replication feed is required")
	ErrClockRequired  = errors.New("search catalog: a clock is required")
	ErrLoggerRequired = errors.New("search catalog: a logger is required")
)

type LoaderDeps struct {
	Dump   ports.CatalogDump
	Mirror ports.CatalogMirror
	Now    clock.Func
	Logger *slog.Logger
}

type Loader struct {
	d LoaderDeps
}

func NewLoader(d LoaderDeps) (*Loader, error) {
	return &Loader{d: d}, nil
}

func (l *Loader) Load(ctx context.Context) error {
	return nil
}
