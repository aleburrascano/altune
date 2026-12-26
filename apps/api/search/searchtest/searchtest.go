package searchtest

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/adapters/telemetry"
	"altune/api/search/internal/core"
)

type (
	InteractionEvent        = core.InteractionEvent
	ProviderMetricsSnapshot = telemetry.Snapshot
)

var NewTracker = memory.NewTracker
