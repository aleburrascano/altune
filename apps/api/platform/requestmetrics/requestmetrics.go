package requestmetrics

import (
	"altune/api/platform/requestmetrics/internal/adapters/observer"
	"altune/api/platform/requestmetrics/internal/adapters/persistence"
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/platform/requestmetrics/internal/shell"
	"altune/api/shared/clock"
)

type (
	Registry      = shell.Registry
	Flusher       = shell.Flusher
	Snapshot      = shell.Snapshot
	OutcomeQuery  = core.OutcomeQuery
	OutcomeCounts = core.OutcomeCounts
)

var (
	Observer                = observer.New
	NewFlusher              = shell.NewFlusher
	NewPostgresOutcomeStore = persistence.NewPostgresOutcomeStore
)

type Deps struct {
	Now clock.Func
}

func New(d Deps) *Registry {
	return shell.New(d.Now)
}
