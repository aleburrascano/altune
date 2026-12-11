package requestmetrics

import (
	"altune/api/platform/requestmetrics/internal/adapters/observer"
	"altune/api/platform/requestmetrics/internal/adapters/persistence"
	"altune/api/platform/requestmetrics/internal/domain"
	"altune/api/platform/requestmetrics/internal/ports"
	"altune/api/platform/requestmetrics/internal/service"
)

type (
	Registry      = service.Registry
	Snapshot      = service.Snapshot
	Flusher       = service.Flusher
	OutcomeStore  = ports.OutcomeStore
	OutcomeQuery  = domain.OutcomeQuery
	OutcomeCounts = domain.OutcomeCounts
)

var (
	Observer                = observer.New
	NewFlusher              = service.NewFlusher
	NewPostgresOutcomeStore = persistence.NewPostgresOutcomeStore
)

func New() *Registry {
	return service.New()
}
