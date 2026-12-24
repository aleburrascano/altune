package unreleased

import (
	"altune/api/search/internal/core/artist"
	"altune/api/search/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/random"
	"context"
	"errors"
	"log/slog"
)

var (
	ErrBuildsRequired  = errors.New("unreleased: the build store is required")
	ErrBuilderRequired = errors.New("unreleased worker: a builder is required")
	ErrJitterRequired  = errors.New("unreleased worker: a jitter source is required")
)

type ArtistBuilder interface {
	Build(ctx context.Context, channel artist.Channel) (Built, error)
}

type WorkerDeps struct {
	Builds  ports.UnreleasedBuilds
	Builder ArtistBuilder
	Now     clock.Func
	Jitter  random.Unit
	Logger  *slog.Logger
}

type Worker struct {
	d WorkerDeps
}

func NewWorker(d WorkerDeps) (*Worker, error) { return &Worker{d: d}, nil }

func (w *Worker) Work(ctx context.Context) error { return nil }
