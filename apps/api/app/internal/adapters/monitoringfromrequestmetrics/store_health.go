package monitoringfromrequestmetrics

import (
	"altune/api/platform/monitoring"
	"altune/api/platform/requestmetrics"
)

type StoreHealthSource interface {
	StoreHealth() requestmetrics.StoreHealth
}

type storeHealth struct {
	source StoreHealthSource
}

type storeCallBucketWire struct {
	LeMs  string `json:"le_ms"`
	Count uint64 `json:"count"`
}

type storeCallTimesWire struct {
	Count   uint64                `json:"count"`
	SumMs   uint64                `json:"sum_ms"`
	Buckets []storeCallBucketWire `json:"buckets"`
}

type storeHealthWire struct {
	StoreCalls  map[string]int64   `json:"store_calls_total"`
	StoreAdd    storeCallTimesWire `json:"store_add_ms"`
	StoreCounts storeCallTimesWire `json:"store_counts_ms"`
	CarriedRows int64              `json:"flush_carried_rows"`
}

func NewStoreHealth(source StoreHealthSource) monitoring.SnapshotReader {
	return storeHealth{source: source}
}

func (s storeHealth) Snapshot() any {
	h := s.source.StoreHealth()
	return storeHealthWire{StoreCalls: h.StoreCalls, StoreAdd: callTimes(h.StoreAdd), StoreCounts: callTimes(h.StoreCounts), CarriedRows: h.CarriedRows}
}

func callTimes(t requestmetrics.StoreCallTimes) storeCallTimesWire {
	buckets := make([]storeCallBucketWire, len(t.Buckets))
	for i, b := range t.Buckets {
		buckets[i] = storeCallBucketWire{LeMs: b.LeMs, Count: b.Count}
	}
	return storeCallTimesWire{Count: t.Count, SumMs: t.SumMs, Buckets: buckets}
}
