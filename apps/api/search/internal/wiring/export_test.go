package wiring

import (
	"altune/api/search/internal/service"
	"altune/api/shared/background"
	"context"
	"time"
)

var (
	RequireVotesToServe = requireVotesToServe
	NewModelLoader      = newModelLoader
)

type ModelLoader = modelLoader

func ServedModels(m *Module) service.Models { return m.models.Current() }

func (l *modelLoader) Sync(ctx context.Context) { l.sync(ctx) }

func (l *modelLoader) Start(ctx context.Context, tracker *background.Tracker, shutdown <-chan struct{}, every time.Duration) {
	l.start(ctx, tracker, shutdown, every)
}
