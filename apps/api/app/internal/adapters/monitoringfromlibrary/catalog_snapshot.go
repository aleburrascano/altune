package monitoringfromlibrary

import (
	"altune/api/library"
	"altune/api/platform/monitoring"
	"altune/api/shared/telemetry"
)

type catalogSnapshot struct {
	metrics *telemetry.Registry
}

func NewSnapshot(metrics *telemetry.Registry) monitoring.SnapshotReader {
	return catalogSnapshot{metrics: metrics}
}

func (c catalogSnapshot) Snapshot() any {
	return library.ReadSnapshot(c.metrics)
}
