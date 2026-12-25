package shell

import (
	"altune/api/platform/requestmetrics/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/telemetry"
)

const (
	StoreCallsVar    = "requestmetrics_store_calls_total"
	StoreAddMsVar    = "requestmetrics_store_add_ms"
	StoreCountsMsVar = "requestmetrics_store_counts_ms"
	CarriedRowsVar   = "requestmetrics_flush_carried_rows"
)

func ObserveStore(store ports.OutcomeStore, _ clock.Func, _ *telemetry.Registry) ports.OutcomeStore {
	return store
}
