package goapi

import (
	"altune/api/overseer/internal/domain"
	"time"
)

func fromHealthResponse(d HealthResponse) domain.OperatorHealth {
	return domain.OperatorHealth{
		DB:         d.DB,
		Redis:      d.Redis,
		Auth:       d.Auth,
		Detail:     fromDependencyDetail(d.Detail),
		Goroutines: int(d.Goroutines),
		HeapMB:     d.HeapMb,
	}
}

func fromDependencyDetail(d DependencyDetailDTO) domain.HealthDetail {
	return domain.HealthDetail{
		DBLatencyMs:    d.DBLatencyMs,
		DBError:        d.DBError,
		RedisLatencyMs: d.RedisLatencyMs,
		RedisError:     d.RedisError,
		AuthLatencyMs:  d.AuthLatencyMs,
		AuthError:      d.AuthError,
		CheckedAt:      d.CheckedAt,
	}
}

func fromLiveMetrics(d LiveMetricsResponse) domain.LiveMetrics {
	return domain.LiveMetrics{
		Latency: domain.LatencyMetrics{Routes: mapMap(d.Latency.Routes, fromRouteLatency)},
	}
}

func fromRouteLatency(d RouteLatencyStats) domain.RouteLatency {
	return domain.RouteLatency{
		Count:   d.Count,
		SumMs:   d.SumMs,
		Buckets: mapSlice(d.Buckets, fromBucket),
		Status:  domain.StatusClasses{Count2xx: d.Status.X2xx, Count4xx: d.Status.X4xx, Count5xx: d.Status.X5xx},
	}
}

func fromBucket(d BucketCountStats) domain.LatencyBucket {
	return domain.LatencyBucket{LeMs: d.LeMs, Count: d.Count}
}

func fromProviderOutcomes(d ProviderOutcomesDTO) domain.ProviderOutcomes {
	return domain.ProviderOutcomes{OK: d.Ok, Quota: d.Quota, Error: d.Error}
}

func fromEvalStatus(d EvalStatusDTO) domain.EvalStatus {
	return domain.EvalStatus{
		Enabled:  d.Enabled,
		Paused:   d.Paused,
		State:    d.State,
		Score:    d.Score,
		Baseline: d.Baseline,
		LastRun:  d.LastRun,
		Error:    d.Error,
		Queries:  mapSlice(d.Queries, fromEvalQuery),
	}
}

func fromEvalQuery(d EvalQueryDTO) domain.EvalQuery {
	return domain.EvalQuery{Query: d.Query, Expect: d.Expect, Passed: d.Passed, Position: int(d.Position)}
}

func fromAcquisitionStatus(d AcquisitionStatusDTO) domain.AcquisitionStatus {
	return domain.AcquisitionStatus{
		InFlight:      int(d.InFlight),
		Succeeded:     d.Succeeded,
		Failed:        d.Failed,
		Rejected:      d.Rejected,
		QueueDepth:    int(d.QueueDepth),
		QueueCapacity: int(d.QueueCapacity),
	}
}

func fromSLOs(d SlosResponse) domain.SLOReport {
	report := domain.SLOReport{
		Evaluating: d.Evaluating,
		Statuses:   mapSlice(d.Slos, fromSLOStatus),
	}
	if d.LastLiveMs > 0 {
		report.LastLiveAt = time.UnixMilli(d.LastLiveMs).UTC()
	}
	return report
}

func fromSLOStatus(d SloStatusDTO) domain.SLOStatus {
	status := domain.SLOStatus{
		Name:            domain.SLOName(d.Name),
		Feature:         domain.SLOFeature(d.Feature),
		Tier:            domain.SLOTier(d.Tier),
		Target:          d.Target,
		WindowDays:      int(d.WindowDays),
		Good:            d.Good,
		Total:           d.Total,
		Attainment:      d.Attainment,
		BudgetRemaining: d.BudgetRemaining,
		Burn1h:          d.Burn1h,
		Burn24h:         d.Burn24h,
		State:           domain.SLOState(d.Status),
	}
	if d.EvaluatedAtMs > 0 {
		status.EvaluatedAt = time.UnixMilli(d.EvaluatedAtMs).UTC()
	}
	return status
}

func fromPostgresHealth(d PostgresHealthResponse) domain.PostgresHealth {
	return domain.PostgresHealth{
		Enabled:         d.Enabled,
		CheckedAt:       time.UnixMilli(d.CheckedAtMs).UTC(),
		WALBytes:        d.WalBytes,
		ArchiveReady:    int(d.ArchiveReady),
		ArchiverFailing: d.ArchiverFailing,
		Limits:          domain.PostgresLimits{WALBytes: d.Limits.WalBytes, ArchiveReady: int(d.Limits.ArchiveReady)},
		Breaches:        d.Breaches,
	}
}

func fromDiscographyQuality(d DiscographyQualityResponse) domain.DiscographyQuality {
	return domain.DiscographyQuality{
		WindowDays:   int(d.WindowDays),
		GroupBy:      d.GroupBy,
		Cases:        mapSlice(d.Cases, fromDiscographyCase),
		SuspectRate:  d.SuspectRate,
		LastSampleAt: d.LastSampleAt,
	}
}

func fromDiscographyCase(d DiscographyCaseDTO) domain.DiscographyCase {
	return domain.DiscographyCase{
		Artist:                     d.Artist,
		ArtistRef:                  d.ArtistRef,
		Releases:                   int(d.Releases),
		SingleProvider:             int(d.SingleProvider),
		SingleProviderUnidentified: int(d.SingleProviderNoID),
		ProviderCounts:             mapMap(d.ProviderCounts, func(n int64) int { return int(n) }),
		LastSeen:                   d.LastSeen,
	}
}

func fromTapEvent(d TapEventDTO) domain.Event {
	return domain.Event{Type: d.Type, Timestamp: d.Timestamp, User: d.User, Subject: d.Subject, CorrID: domain.CorrelationID(d.CorrID)}
}

func fromCapturedRecord(d CapturedRecord) domain.LogRecord {
	return domain.LogRecord{Time: d.Time, Level: d.Level, Message: d.Msg, Fields: d.Attrs}
}

func mapSlice[T, U any](in []T, f func(T) U) []U {
	if in == nil {
		return nil
	}
	out := make([]U, len(in))
	for i, v := range in {
		out[i] = f(v)
	}
	return out
}

func mapMap[K comparable, T, U any](in map[K]T, f func(T) U) map[K]U {
	if in == nil {
		return nil
	}
	out := make(map[K]U, len(in))
	for k, v := range in {
		out[k] = f(v)
	}
	return out
}
