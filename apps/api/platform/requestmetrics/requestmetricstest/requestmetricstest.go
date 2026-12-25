package requestmetricstest

import (
	"altune/api/platform/requestmetrics"
	"altune/api/platform/requestmetrics/internal/adapters/memory"
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/platform/requestmetrics/internal/ports"
	"altune/api/platform/requestmetrics/internal/wiring"
	"altune/api/shared/clock"
	"testing"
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

func Counts(t testing.TB, total, bad uint64) requestmetrics.OutcomeCounts {
	t.Helper()
	counts, err := core.NewOutcomeCounts(total, bad)
	if err != nil {
		t.Fatalf("counts of %d with %d bad: %v", total, bad, err)
	}
	return counts
}
