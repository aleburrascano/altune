package monitoringfromrequestmetrics

import (
	"altune/api/platform/monitoring"
	"altune/api/platform/requestmetrics"
)

type SnapshotSource interface {
	Snapshot() requestmetrics.Snapshot
}

type requestLatency struct {
	source SnapshotSource
}

func NewRequestLatency(source SnapshotSource) monitoring.RequestLatencyReader {
	return requestLatency{source: source}
}

func (r requestLatency) RequestLatency() monitoring.RequestLatency {
	snap := r.source.Snapshot()
	routes := make(map[string]monitoring.RouteLatency, len(snap.Routes))
	for route, rl := range snap.Routes {
		routes[route] = routeLatency(rl)
	}
	return monitoring.RequestLatency{Routes: routes}
}

func routeLatency(rl requestmetrics.RouteRequests) monitoring.RouteLatency {
	buckets := make([]monitoring.LatencyBucket, len(rl.Buckets))
	for i, b := range rl.Buckets {
		buckets[i] = latencyBucket(b)
	}
	return monitoring.RouteLatency{Count: rl.Count, SumMs: rl.SumMs, Buckets: buckets, Status: statusClasses(rl.Status)}
}

func latencyBucket(b requestmetrics.BucketCount) monitoring.LatencyBucket {
	return monitoring.LatencyBucket{LeMs: b.LeMs, Count: b.Count}
}

func statusClasses(s requestmetrics.StatusClasses) monitoring.StatusClasses {
	return monitoring.StatusClasses{Count2xx: s.Count2xx, Count4xx: s.Count4xx, Count5xx: s.Count5xx}
}
