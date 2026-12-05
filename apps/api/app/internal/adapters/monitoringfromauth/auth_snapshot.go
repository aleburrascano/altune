package monitoringfromauth

import (
	"altune/api/platform/auth"
	"altune/api/platform/monitoring"
	"altune/api/shared/telemetry"
)

type authSnapshot struct {
	metrics *telemetry.Registry
}

func NewSnapshot(metrics *telemetry.Registry) monitoring.SnapshotReader {
	return authSnapshot{metrics: metrics}
}

func (a authSnapshot) Snapshot() any {
	return auth.ReadSnapshot(a.metrics)
}
