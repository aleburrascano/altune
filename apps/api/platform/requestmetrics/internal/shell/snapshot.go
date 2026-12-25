package shell

import "altune/api/platform/requestmetrics/internal/core"

type BucketCount struct {
	LeMs  string
	Count uint64
}

type StatusClasses struct {
	Count2xx uint64
	Count4xx uint64
	Count5xx uint64
}

type RouteRequests struct {
	Count   uint64
	SumMs   uint64
	Buckets []BucketCount
	Status  StatusClasses
}

type Snapshot struct {
	Routes map[core.Route]RouteRequests
}
