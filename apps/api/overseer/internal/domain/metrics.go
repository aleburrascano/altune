package domain

type LiveMetrics struct {
	Latency LatencyMetrics
}

type LatencyMetrics struct {
	Routes map[string]RouteLatency
}

type RouteLatency struct {
	Count   uint64
	SumMs   uint64
	Buckets []LatencyBucket
	Status  StatusClasses
}

type StatusClasses struct {
	Count2xx uint64
	Count4xx uint64
	Count5xx uint64
}

type LatencyBucket struct {
	LeMs  string
	Count uint64
}
