package requestmetricstest

import (
	"altune/api/platform/requestmetrics"
	"altune/api/platform/requestmetrics/internal/adapters/memory"
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/platform/requestmetrics/internal/wiring"
	"altune/api/shared/clock"
	"altune/api/shared/telemetry"
	"testing"
)

type Deps struct {
	Now          clock.Func
	Metrics      *telemetry.Registry
	CarriedToken func(rejectReason string) bool
}

func noRejectedRequestCarriedAToken(string) bool { return false }

func New(d Deps) *requestmetrics.Module {
	parts := wiring.Parts{Now: d.Now, Store: memory.NewOutcomeStore(), Metrics: d.Metrics, CarriedToken: d.CarriedToken}
	if parts.Metrics == nil {
		parts.Metrics = telemetry.NewRegistry()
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
