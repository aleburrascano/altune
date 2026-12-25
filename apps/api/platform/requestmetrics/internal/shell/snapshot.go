package shell

import "altune/api/platform/requestmetrics/internal/core"

type BucketCount struct {
	LeMs  string
	Count uint64
}

func bucketCounts(counts []uint64) []BucketCount {
	buckets := make([]BucketCount, len(counts))
	for i, n := range counts {
		buckets[i] = BucketCount{LeMs: core.BucketLabel(i), Count: n}
	}
	return buckets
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
