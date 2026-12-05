package requestmetrics

import (
	"altune/api/platform/requestmetrics/internal/adapters/observer"
	"altune/api/platform/requestmetrics/internal/service"
)

type (
	Registry = service.Registry
	Snapshot = service.Snapshot
)

var Observer = observer.New

func New() *Registry {
	return service.New()
}
