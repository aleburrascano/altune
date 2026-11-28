package service

import (
	"altune/go-api/internal/overseer/internal/domain"
	"fmt"
	"math"
	"sort"
	"strconv"
)

type RouteStat struct {
	Route        string
	Count        uint64
	ErrorRate    float64
	ErrorSamples uint64
	P50          Percentile
	P95          Percentile
	P99          Percentile
}

type Percentile struct {
	Ms       float64
	Overflow bool
}

func formatMs(p Percentile) string {
	if p.Overflow {
		return fmt.Sprintf("≥%.0f ms", p.Ms)
	}
	return fmt.Sprintf("%.0f ms", p.Ms)
}

func formatRate(r float64) string {
	return fmt.Sprintf("%.1f%%", r*100)
}

func routeStats(m domain.LatencyMetrics) []RouteStat {
	stats := make([]RouteStat, 0, len(m.Routes))
	for route, rl := range m.Routes {
		if bucketTotal(rl.Buckets) == 0 {
			continue
		}
		stats = append(stats, statFor(route, rl))
	}
	sortSlowestFirst(stats)
	return stats
}

func statFor(route string, rl domain.RouteLatency) RouteStat {
	return RouteStat{
		Route:        route,
		Count:        rl.Count,
		ErrorRate:    errorRate(rl.Status),
		ErrorSamples: classifiedResponses(rl.Status),
		P50:          estimatePercentile(rl.Buckets, quantileP50),
		P95:          estimatePercentile(rl.Buckets, quantileP95),
		P99:          estimatePercentile(rl.Buckets, quantileP99),
	}
}

func errorRate(s domain.StatusClasses) float64 {
	classified := classifiedResponses(s)
	if classified == 0 {
		return 0
	}
	return float64(s.Count5xx) / float64(classified)
}

func classifiedResponses(s domain.StatusClasses) uint64 {
	return s.Count2xx + s.Count4xx + s.Count5xx
}

func sortSlowestFirst(stats []RouteStat) {
	sort.SliceStable(stats, func(i, j int) bool {
		a, b := stats[i], stats[j]
		if a.P99.Ms != b.P99.Ms {
			return a.P99.Ms > b.P99.Ms
		}
		if a.Count != b.Count {
			return a.Count > b.Count
		}
		return a.Route < b.Route
	})
}

func estimatePercentile(buckets []domain.LatencyBucket, p float64) Percentile {
	total := bucketTotal(buckets)
	if total == 0 {
		return Percentile{}
	}
	rank := p * float64(total)
	var cum float64
	lower := 0.0
	for _, b := range buckets {
		upper := bucketBound(b.LeMs)
		if b.Count > 0 && cum+float64(b.Count) >= rank {
			return interpolate(lower, upper, cum, float64(b.Count), rank)
		}
		cum += float64(b.Count)
		if !math.IsInf(upper, 1) {
			lower = upper
		}
	}
	return Percentile{Ms: lower, Overflow: true}
}

func interpolate(lower, upper, cum, count, rank float64) Percentile {
	if math.IsInf(upper, 1) {
		return Percentile{Ms: lower, Overflow: true}
	}
	frac := (rank - cum) / count
	return Percentile{Ms: lower + frac*(upper-lower)}
}

func bucketTotal(buckets []domain.LatencyBucket) uint64 {
	var total uint64
	for _, b := range buckets {
		total += b.Count
	}
	return total
}

func bucketBound(label string) float64 {
	v, err := strconv.ParseFloat(label, 64)
	if err != nil || math.IsNaN(v) {
		return math.Inf(1)
	}
	return v
}

const (
	quantileP50 = 0.50
	quantileP95 = 0.95
	quantileP99 = 0.99
)
