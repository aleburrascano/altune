package searchtest

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/adapters/telemetry"
	"altune/api/search/internal/core/event"
	"altune/api/search/internal/core/unreleased"
)

const UnreleasedBuildDeadline = unreleased.BuildDeadline

type (
	InteractionEvent        = event.InteractionEvent
	ProviderMetricsSnapshot = telemetry.Snapshot
)

var NewTracker = memory.NewTracker
