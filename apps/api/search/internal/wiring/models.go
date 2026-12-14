package wiring

import (
	"altune/api/search/internal/domain"
	"altune/api/search/internal/learning"
	"altune/api/search/internal/ports"
	"altune/api/search/internal/service"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"context"
	"fmt"
	"log/slog"
	"time"
)

const (
	modelRegistryTimeout = 5 * time.Second
	embeddedModel        = "embedded"
)

var modelKinds = []domain.ModelKind{domain.ModelKindSameItem, domain.ModelKindVotes}

type modelLoader struct {
	registry ports.ModelRegistry
	holder   *service.ModelHolder
	live     []domain.Provider
	logger   *slog.Logger
	serving  map[domain.ModelKind]domain.ModelID
	lastNote map[domain.ModelKind]string
}

func newModelLoader(registry ports.ModelRegistry, holder *service.ModelHolder, live []domain.Provider, logger *slog.Logger) *modelLoader {
	return &modelLoader{
		registry: registry,
		holder:   holder,
		live:     live,
		logger:   logger,
		serving:  make(map[domain.ModelKind]domain.ModelID),
		lastNote: make(map[domain.ModelKind]string),
	}
}

func (l *modelLoader) sync(ctx context.Context) {
	for _, kind := range modelKinds {
		l.syncKind(ctx, kind)
	}
}

func (l *modelLoader) syncKind(ctx context.Context, kind domain.ModelKind) {
	readCtx, cancel := context.WithTimeout(ctx, modelRegistryTimeout)
	defer cancel()
	served, err := learning.ServedModel(readCtx, l.registry, acceptance{live: l.live}, kind)
	switch {
	case err != nil:
		l.keep(ctx, kind, "the registry read failed", err)
	case served.Embedded():
		l.keep(ctx, kind, served.Note, nil)
	case l.serving[kind] == served.Version.ID && served.Note != "":
		l.keep(ctx, kind, served.Note, nil)
	case l.serving[kind] == served.Version.ID:
		delete(l.lastNote, kind)
	default:
		if err := l.install(kind, served.Version.Document); err != nil {
			l.keep(ctx, kind, "the registry model was refused, id "+served.Version.ID.String(), err)
			return
		}
		l.serving[kind] = served.Version.ID
		l.note(ctx, kind, "loaded:"+served.Version.ID.String()+served.Note, slog.LevelInfo, "serving the registry model", nil)
	}
}

func (l *modelLoader) install(kind domain.ModelKind, document []byte) error {
	accept := acceptance{live: l.live}
	switch kind {
	case domain.ModelKindSameItem:
		_, matcher, err := accept.Matcher(document)
		if err != nil {
			return fmt.Errorf("accept the registry same-item model: %w", err)
		}
		l.holder.SwapMatcher(matcher)
	case domain.ModelKindVotes:
		_, votes, err := accept.Votes(document)
		if err != nil {
			return fmt.Errorf("accept the registry ranking votes: %w", err)
		}
		l.holder.SwapVotes(votes)
	default:
		return fmt.Errorf("%w: %q", domain.ErrModelKindUnknown, string(kind))
	}
	return nil
}

func (l *modelLoader) keep(ctx context.Context, kind domain.ModelKind, reason string, err error) {
	l.note(ctx, kind, "kept:"+reason, slog.LevelWarn, "keeping the model in use", err)
}

func (l *modelLoader) note(ctx context.Context, kind domain.ModelKind, key string, level slog.Level, message string, err error) {
	if l.lastNote[kind] == key {
		return
	}
	l.lastNote[kind] = key
	serving := embeddedModel
	if id := l.serving[kind]; id != 0 {
		serving = "registry model " + id.String()
	}
	attrs := []any{"kind", string(kind), "serving", serving, "reason", key}
	if err != nil {
		attrs = append(attrs, "error", err.Error())
	}
	l.logger.Log(ctx, level, "search.model: "+message, attrs...)
}

func (l *modelLoader) run(ctx context.Context, shutdown <-chan struct{}, every time.Duration) {
	ticks, stop := clock.NewTicker(every)
	defer stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-shutdown:
			return
		case <-ticks:
			l.sync(ctx)
		}
	}
}

func (l *modelLoader) start(ctx context.Context, tracker *background.Tracker, shutdown <-chan struct{}, every time.Duration) {
	if every <= 0 {
		return
	}
	tracker.Track(func() {
		_ = background.SafeRun(ctx, "search.model_reload", func() { l.run(ctx, shutdown, every) })
	})
}
