package requestmetricstest

import (
	"altune/api/platform/requestmetrics"
	"altune/api/platform/requestmetrics/internal/adapters/memory"
	"altune/api/platform/requestmetrics/internal/ports"
	"altune/api/platform/requestmetrics/internal/wiring"
	"altune/api/shared/clock"
)

type Deps struct {
	Now          clock.Func
	Store        ports.OutcomeStore
	CarriedToken func(rejectReason string) bool
}

func noRejectedRequestCarriedAToken(string) bool { return false }

func New(d Deps) *requestmetrics.Module {
	parts := wiring.Parts{Now: d.Now, Store: d.Store, CarriedToken: d.CarriedToken}
	if parts.Store == nil {
		parts.Store = memory.NewOutcomeStore()
	}
	if parts.CarriedToken == nil {
		parts.CarriedToken = noRejectedRequestCarriedAToken
	}
	return wiring.Build(parts)
}
