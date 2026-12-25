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
	routes := make(map[string]monitoring.RouteRequests, len(snap.Routes))
	for route, rr := range snap.Routes {
		routes[routeName(route)] = routeRequests(rr)
	}
	return monitoring.RequestLatency{Routes: routes}
}

func routeName(route requestmetrics.Route) string {
	return string(route)
}

func routeRequests(rr requestmetrics.RouteRequests) monitoring.RouteRequests {
	buckets := make([]monitoring.BucketCount, len(rr.Buckets))
	for i, b := range rr.Buckets {
		buckets[i] = bucketCount(b)
	}
	return monitoring.RouteRequests{Count: rr.Count, SumMs: rr.SumMs, Buckets: buckets, Status: statusClasses(rr.Status)}
}

func bucketCount(b requestmetrics.BucketCount) monitoring.BucketCount {
	return monitoring.BucketCount{LeMs: b.LeMs, Count: b.Count}
}

func statusClasses(s requestmetrics.StatusClasses) monitoring.StatusClasses {
	return monitoring.StatusClasses{Count2xx: s.Count2xx, Count4xx: s.Count4xx, Count5xx: s.Count5xx}
}
