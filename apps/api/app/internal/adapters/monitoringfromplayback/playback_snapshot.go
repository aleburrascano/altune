package monitoringfromplayback

import (
	"altune/api/platform/monitoring"
	"altune/api/playback"
	"altune/api/shared/telemetry"
)

type playbackSnapshot struct {
	metrics *telemetry.Registry
}

func NewSnapshot(metrics *telemetry.Registry) monitoring.SnapshotReader {
	return playbackSnapshot{metrics: metrics}
}

func (p playbackSnapshot) Snapshot() any {
	return playback.ReadSnapshot(p.metrics)
}
