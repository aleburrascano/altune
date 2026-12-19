package goapi

import (
	"altune/api/overseer/internal/core"
	"time"
)

func fromHealthResponse(d HealthResponse) core.OperatorHealth {
	return core.OperatorHealth{
		DB:         d.DB,
		Redis:      d.Redis,
		Auth:       d.Auth,
		Detail:     fromDependencyDetail(d.Detail),
		Goroutines: int(d.Goroutines),
		HeapMB:     d.HeapMb,
	}
}

func fromDependencyDetail(d DependencyDetailDTO) core.HealthDetail {
	return core.HealthDetail{
		DBLatencyMs:    d.DBLatencyMs,
		DBError:        d.DBError,
		RedisLatencyMs: d.RedisLatencyMs,
		RedisError:     d.RedisError,
		AuthLatencyMs:  d.AuthLatencyMs,
		AuthError:      d.AuthError,
		CheckedAt:      d.CheckedAt,
	}
}

func fromLiveMetrics(d LiveMetricsResponse) core.LiveMetrics {
	return core.LiveMetrics{
		Latency: core.LatencyMetrics{Routes: mapMap(d.Latency.Routes, fromRouteLatency)},
	}
}

func fromRouteLatency(d RouteLatencyStats) core.RouteLatency {
	return core.RouteLatency{
		Count:   d.Count,
		SumMs:   d.SumMs,
		Buckets: mapSlice(d.Buckets, fromBucket),
		Status:  core.StatusClasses{Count2xx: d.Status.X2xx, Count4xx: d.Status.X4xx, Count5xx: d.Status.X5xx},
	}
}

func fromBucket(d BucketCountStats) core.LatencyBucket {
	return core.LatencyBucket{LeMs: d.LeMs, Count: d.Count}
}

func fromProviderOutcomes(d ProviderOutcomesDTO) core.ProviderOutcomes {
	return core.ProviderOutcomes{OK: d.Ok, Quota: d.Quota, Error: d.Error}
}

func fromEvalStatus(d EvalStatusDTO) core.EvalStatus {
	return core.EvalStatus{
		Enabled:  d.Enabled,
		Paused:   d.Paused,
		State:    d.State,
		Score:    d.Score,
		Baseline: d.Baseline,
		LastRun:  d.LastRun,
		Error:    d.Error,
		Errored:  int(d.Errored),
		Queries:  mapSlice(d.Queries, fromEvalQuery),
	}
}

func fromEvalQuery(d EvalQueryDTO) core.EvalQuery {
	return core.EvalQuery{Query: d.Query, Expect: d.Expect, Passed: d.Passed, Position: int(d.Position)}
}

func fromAcquisitionStatus(d AcquisitionStatusDTO) core.AcquisitionStatus {
	return core.AcquisitionStatus{
		InFlight:      int(d.InFlight),
		Succeeded:     d.Succeeded,
		Failed:        d.Failed,
		Rejected:      d.Rejected,
		QueueDepth:    int(d.QueueDepth),
		QueueCapacity: int(d.QueueCapacity),

		QueueDepthKnown:  d.QueueDepthKnown,
		OldestPendingAge: time.Duration(d.OldestPendingAgeMs) * time.Millisecond,
		Jobs:             mapSlice(d.Jobs, fromAcquisitionJob),
		Recent:           mapSlice(d.Recent, fromAcquisitionJob),
		Tools: core.AcquisitionTools{
			YtDlp:   d.Verification.YtDlp,
			Ffmpeg:  d.Verification.Ffmpeg,
			Ffprobe: d.Verification.Ffprobe,
			Fpcalc:  d.Verification.Fpcalc,
		},
	}
}

func fromAcquisitionJob(d AcquisitionJobDTO) core.AcquisitionJob {
	return core.AcquisitionJob{
		Track:       core.TrackID(d.TrackID),
		Title:       d.Title,
		Artist:      d.Artist,
		Album:       d.Album,
		Source:      d.Source,
		SourceURL:   d.SourceURL,
		Provenance:  d.Provenance,
		Reason:      d.Reason,
		Stage:       d.Stage,
		State:       d.State,
		ScheduledAt: d.ScheduledAt,
		Elapsed:     time.Duration(d.ElapsedMs) * time.Millisecond,
	}
}

func fromSLOs(d SlosResponse) core.SLOReport {
	return core.SLOReport{
		Evaluating: d.Evaluating,
		Cadence: core.SLOCadence{
			LastLive:         instantFromMs(d.LastLiveMs),
			LastRollup:       instantFromMs(d.LastRollupMs),
			Lowered:          d.LiveCadenceLowered,
			LiveInterval:     time.Duration(d.LiveIntervalSeconds) * time.Second,
			SlowestQuery:     d.SlowestLiveQuery,
			SlowestQueryTook: time.Duration(d.SlowestLiveQueryMs) * time.Millisecond,
		},
		Statuses: mapSlice(d.Slos, fromSLOStatus),
	}
}

func instantFromMs(ms int64) time.Time {
	if ms <= 0 {
		return time.Time{}
	}
	return time.UnixMilli(ms).UTC()
}

func fromSLOStatus(d SloStatusDTO) core.SLOStatus {
	return core.SLOStatus{
		Name:            core.SLOName(d.Name),
		Feature:         core.SLOFeature(d.Feature),
		Tier:            core.SLOTier(d.Tier),
		Target:          d.Target,
		WindowDays:      int(d.WindowDays),
		Good:            d.Good,
		Total:           d.Total,
		Attainment:      d.Attainment,
		BudgetRemaining: d.BudgetRemaining,
		Burn1h:          d.Burn1h,
		Burn24h:         d.Burn24h,
		State:           core.SLOState(d.Status),
		EvaluatedAt:     instantFromMs(d.EvaluatedAtMs),
	}
}

func fromPostgresHealth(d PostgresHealthResponse) core.PostgresHealth {
	return core.PostgresHealth{
		Enabled:         d.Enabled,
		CheckedAt:       time.UnixMilli(d.CheckedAtMs).UTC(),
		WALBytes:        d.WalBytes,
		ArchiveReady:    int(d.ArchiveReady),
		ArchiverFailing: d.ArchiverFailing,
		Limits:          core.PostgresLimits{WALBytes: d.Limits.WalBytes, ArchiveReady: int(d.Limits.ArchiveReady)},
		Breaches:        d.Breaches,
	}
}

func fromDiscographyQuality(d DiscographyQualityResponse) core.DiscographyQuality {
	return core.DiscographyQuality{
		WindowDays:   int(d.WindowDays),
		GroupBy:      d.GroupBy,
		Cases:        mapSlice(d.Cases, fromDiscographyCase),
		SuspectRate:  d.SuspectRate,
		LastSampleAt: d.LastSampleAt,
	}
}

func fromDiscographyCase(d DiscographyCaseDTO) core.DiscographyCase {
	return core.DiscographyCase{
		Artist:                     d.Artist,
		ArtistRef:                  d.ArtistRef,
		Releases:                   int(d.Releases),
		SingleProvider:             int(d.SingleProvider),
		SingleProviderUnidentified: int(d.SingleProviderNoID),
		ProviderCounts:             mapMap(d.ProviderCounts, func(n int64) int { return int(n) }),
		LastSeen:                   d.LastSeen,
	}
}

func fromTapEvent(d TapEventDTO) core.Event {
	return core.Event{Type: d.Type, Timestamp: d.Timestamp, User: d.User, Subject: d.Subject, CorrID: core.CorrelationID(d.CorrID)}
}

func fromCapturedRecord(d CapturedRecord) core.LogRecord {
	return core.LogRecord{Time: d.Time, Level: d.Level, Message: d.Msg, Fields: d.Attrs}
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
