package shell

import (
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/shared/telemetry"
)

type StoreCallTimes struct {
	Count   uint64
	SumMs   uint64
	Buckets []BucketCount
}

type StoreHealth struct {
	StoreCalls  map[string]int64
	StoreAdd    StoreCallTimes
	StoreCounts StoreCallTimes
	CarriedRows int64
}

type StoreTelemetry struct {
	metrics *telemetry.Registry
}

func NewStoreTelemetry(metrics *telemetry.Registry) StoreTelemetry {
	return StoreTelemetry{metrics: metrics}
}

func (s StoreTelemetry) StoreHealth() StoreHealth {
	return StoreHealth{
		StoreCalls:  s.metrics.LabeledCounter(StoreCallsVar).Values(),
		StoreAdd:    callTimes(s.metrics, StoreAddMsVar),
		StoreCounts: callTimes(s.metrics, StoreCountsMsVar),
		CarriedRows: s.metrics.Gauge(CarriedRowsVar).Value(),
	}
}

func callTimes(metrics *telemetry.Registry, name string) StoreCallTimes {
	bounds := core.BucketBoundsMs()
	snap := metrics.Histogram(name, bounds[:]).Snapshot()
	buckets := make([]BucketCount, len(snap.Buckets))
	for i, n := range snap.Buckets {
		buckets[i] = BucketCount{LeMs: core.BucketLabel(i), Count: n}
	}
	return StoreCallTimes{Count: snap.Count, SumMs: snap.Sum, Buckets: buckets}
}
