package monitoringfromsearch

import (
	"altune/api/platform/monitoring"
	"altune/api/search"
	"altune/api/shared/telemetry"
)

type providerSnapshot struct {
	metrics *telemetry.Registry
}

func NewProviderSnapshot(metrics *telemetry.Registry) monitoring.SnapshotReader {
	return providerSnapshot{metrics: metrics}
}

func (p providerSnapshot) Snapshot() any {
	return search.ReadProviderMetricsSnapshot(p.metrics)
}
