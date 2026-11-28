package service

import (
	"altune/go-api/internal/overseer/internal/domain"
	"time"
)

const (
	searchRoute          = "/v1/discovery/search"
	searchLatencyBoundMs = 1000.0
)

type searchSLOs struct {
	availability *domain.SLOWindow
	latency      *domain.SLOWindow
}

func newSearchSLOs() searchSLOs {
	return searchSLOs{
		availability: domain.NewSLOWindow(domain.SearchAvailabilitySLO),
		latency:      domain.NewSLOWindow(domain.SearchLatencySLO),
	}
}

func (s searchSLOs) record(at time.Time, rl domain.RouteLatency) {
	classified := classifiedResponses(rl.Status)
	s.availability.Record(at, classified-min(rl.Status.Count5xx, classified), classified)
	s.latency.Record(at, bucketsWithin(rl.Buckets, searchLatencyBoundMs), bucketTotal(rl.Buckets))
}

func (s searchSLOs) statuses(now time.Time) []domain.SLOStatus {
	return []domain.SLOStatus{s.availability.Status(now), s.latency.Status(now)}
}

func bucketsWithin(buckets []domain.LatencyBucket, boundMs float64) uint64 {
	var within uint64
	for _, b := range buckets {
		if bucketBound(b.LeMs) <= boundMs {
			within += b.Count
		}
	}
	return within
}
