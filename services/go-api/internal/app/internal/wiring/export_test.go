package wiring

import (
	"altune/go-api/internal/platform/monitoring"
	"altune/go-api/internal/platform/requestmetrics"
	"altune/go-api/internal/shared/telemetry"
)

type (
	Handles  = handles
	Assembly = composed
)

var (
	Assemble        = assemble
	ClientEventSink = clientEventSink
	NewAlertMonitor = newAlertMonitor
	NewEvalMeter    = newEvalMeter
	SearchBaseDeps  = searchBaseDeps
)

func LiveSourcesOf(metrics *telemetry.Registry, latency *requestmetrics.Registry) monitoring.LiveSources {
	a := &Module{metrics: metrics, latency: latency}
	return a.liveSources()
}
