package unreleased

import (
	"altune/api/search/internal/core/artist"
	"altune/api/search/internal/core/store"
	"altune/api/search/internal/core/unreleased"
	"altune/api/search/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/logging"
	"altune/api/shared/random"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"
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
	d           WorkerDeps
	mu          sync.Mutex
	pausedUntil time.Time
	refusals    int
}

func NewWorker(d WorkerDeps) (*Worker, error) {
	switch {
	case d.Builds == nil:
		return nil, ErrBuildsRequired
	case d.Builder == nil:
		return nil, ErrBuilderRequired
	case d.Now == nil:
		return nil, ErrClockRequired
	case d.Jitter == nil:
		return nil, ErrJitterRequired
	case d.Logger == nil:
		return nil, ErrLoggerRequired
	}
	return &Worker{d: d}, nil
}

func (w *Worker) Work(ctx context.Context) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	now := w.d.Now()
	if now.Before(w.pausedUntil) {
		return nil
	}
	channel, build, due, err := w.d.Builds.Due(ctx, now)
	if err != nil {
		return fmt.Errorf("unreleased build: read the queue: %w", err)
	}
	if !due {
		return nil
	}
	built, err := w.d.Builder.Build(ctx, channel)
	return w.settle(ctx, channel, build, built, err)
}

func (w *Worker) settle(ctx context.Context, channel artist.Channel, build unreleased.Build, built Built, err error) error {
	now := w.d.Now()
	var refused *store.RefusedError
	switch {
	case err == nil:
		w.refusals = 0
		if err := w.d.Builds.SaveBuild(ctx, channel, build.Built(built.Name, built.Complete, now), built.Songs); err != nil {
			return fmt.Errorf("unreleased build: save: %w", err)
		}
		w.d.Logger.InfoContext(ctx, "search.unreleased.built", slog.Int("songs", len(built.Songs)), slog.Bool("complete", built.Complete))
		return nil
	case errors.Is(err, store.ErrBusy):
		return nil
	case errors.Is(err, context.Canceled) && errors.Is(context.Cause(ctx), context.Canceled):
		w.d.Logger.InfoContext(ctx, "search.unreleased.build_stopped", slog.String(logging.KeyError, err.Error()))
		return nil
	case errors.As(err, &refused):
		w.refusals++
		w.pausedUntil = store.RetryAt(now, refused.RetryAfter, w.refusals, w.d.Jitter())
		w.d.Logger.InfoContext(ctx, "search.unreleased.build_refused", slog.Time("until", w.pausedUntil), slog.String(logging.KeyError, err.Error()))
		return nil
	case errors.Is(err, unreleased.ErrNotDetailed):
		waited := build.Undetailed(now)
		w.d.Logger.WarnContext(ctx, "search.unreleased.not_detailed", slog.Int("tries", waited.Tries), slog.Bool("given_up", waited.State == unreleased.StateGivenUp))
		return w.saveTry(ctx, channel, waited)
	case errors.Is(err, unreleased.ErrNotReady):
		return w.saveTry(ctx, channel, build.Later(now.Add(unreleased.NotReadyWait)))
	}
	tried := build.Failed(now, w.d.Jitter())
	w.d.Logger.WarnContext(ctx, "search.unreleased.build_failed", slog.Int("tries", tried.Tries), slog.String(logging.KeyError, err.Error()))
	return w.saveTry(ctx, channel, tried)
}

func (w *Worker) saveTry(ctx context.Context, channel artist.Channel, build unreleased.Build) error {
	if err := w.d.Builds.SaveTry(ctx, channel, build); err != nil {
		return fmt.Errorf("unreleased build: save a try: %w", err)
	}
	return nil
}
