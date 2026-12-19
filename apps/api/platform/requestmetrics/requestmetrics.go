package requestmetrics

import (
	"altune/api/platform/requestmetrics/internal/adapters/observer"
	"altune/api/platform/requestmetrics/internal/adapters/persistence"
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/platform/requestmetrics/internal/shell"
)

type (
	Registry      = shell.Registry
	Snapshot      = shell.Snapshot
	OutcomeQuery  = core.OutcomeQuery
	OutcomeCounts = core.OutcomeCounts
)

var (
	Observer                = observer.New
	NewFlusher              = shell.NewFlusher
	NewPostgresOutcomeStore = persistence.NewPostgresOutcomeStore
)

func New() *Registry {
	return shell.New()
}
