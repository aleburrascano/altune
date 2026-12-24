package requestmetricstest

import (
	"altune/api/platform/requestmetrics"
	"altune/api/platform/requestmetrics/internal/adapters/memory"
	"altune/api/platform/requestmetrics/internal/ports"
	"altune/api/platform/requestmetrics/internal/wiring"
	"altune/api/shared/clock"
)

type Deps struct {
	Now   clock.Func
	Store ports.OutcomeStore
}

func New(d Deps) *requestmetrics.Module {
	store := d.Store
	if store == nil {
		store = memory.NewOutcomeStore()
	}
	return wiring.Build(d.Now, store)
}
