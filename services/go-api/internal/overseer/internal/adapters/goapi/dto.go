package goapi

import (
	"altune/go-api/internal/overseer/internal/domain"
	"time"
)

type operatorHealthDTO struct {
	DB         string          `json:"db"`
	Redis      string          `json:"redis"`
	Auth       string          `json:"auth"`
	Detail     healthDetailDTO `json:"detail"`
	Goroutines int             `json:"goroutines"`
	HeapMB     uint64          `json:"heap_mb"`
}

func fromOperatorHealthDTO(d operatorHealthDTO) domain.OperatorHealth {
	return domain.OperatorHealth{
		DB:         d.DB,
		Redis:      d.Redis,
		Auth:       d.Auth,
		Detail:     fromHealthDetailDTO(d.Detail),
		Goroutines: d.Goroutines,
		HeapMB:     d.HeapMB,
	}
}

type healthDetailDTO struct {
	DBLatencyMs    int64     `json:"db_latency_ms"`
	DBError        string    `json:"db_error,omitempty"`
	RedisLatencyMs int64     `json:"redis_latency_ms"`
	RedisError     string    `json:"redis_error,omitempty"`
	AuthLatencyMs  int64     `json:"auth_latency_ms"`
	AuthError      string    `json:"auth_error,omitempty"`
	CheckedAt      time.Time `json:"checked_at"`
}

func fromHealthDetailDTO(d healthDetailDTO) domain.HealthDetail {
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

type liveMetricsDTO struct {
	Latency latencyMetricsDTO `json:"latency"`
}

func fromLiveMetricsDTO(d liveMetricsDTO) domain.LiveMetrics {
	return domain.LiveMetrics{
		Latency: fromLatencyMetricsDTO(d.Latency),
	}
}

type latencyMetricsDTO struct {
	Routes map[string]routeLatencyDTO `json:"routes"`
}

func fromLatencyMetricsDTO(d latencyMetricsDTO) domain.LatencyMetrics {
	return domain.LatencyMetrics{
		Routes: mapMap(d.Routes, fromRouteLatencyDTO),
	}
}

type routeLatencyDTO struct {
	Count   uint64             `json:"count"`
	SumMs   uint64             `json:"sum_ms"`
	Buckets []latencyBucketDTO `json:"buckets"`
	Status  statusClassesDTO   `json:"status"`
}

func fromRouteLatencyDTO(d routeLatencyDTO) domain.RouteLatency {
	return domain.RouteLatency{
		Count:   d.Count,
		SumMs:   d.SumMs,
		Buckets: mapSlice(d.Buckets, fromLatencyBucketDTO),
		Status:  fromStatusClassesDTO(d.Status),
	}
}

type latencyBucketDTO struct {
	LeMs  string `json:"le_ms"`
	Count uint64 `json:"count"`
}

func fromLatencyBucketDTO(d latencyBucketDTO) domain.LatencyBucket {
	return domain.LatencyBucket{
		LeMs:  d.LeMs,
		Count: d.Count,
	}
}

type statusClassesDTO struct {
	Count2xx uint64 `json:"2xx"`
	Count4xx uint64 `json:"4xx"`
	Count5xx uint64 `json:"5xx"`
}

func fromStatusClassesDTO(d statusClassesDTO) domain.StatusClasses {
	return domain.StatusClasses{
		Count2xx: d.Count2xx,
		Count4xx: d.Count4xx,
		Count5xx: d.Count5xx,
	}
}

type providerOutcomesDTO struct {
	OK    int64 `json:"ok"`
	Quota int64 `json:"quota"`
	Error int64 `json:"error"`
}

func fromProviderOutcomesDTO(d providerOutcomesDTO) domain.ProviderOutcomes {
	return domain.ProviderOutcomes{
		OK:    d.OK,
		Quota: d.Quota,
		Error: d.Error,
	}
}

type evalStatusDTO struct {
	Enabled  bool           `json:"enabled"`
	Paused   bool           `json:"paused"`
	State    string         `json:"state"`
	Score    *float64       `json:"score,omitempty"`
	Baseline *float64       `json:"baseline,omitempty"`
	LastRun  *time.Time     `json:"last_run,omitempty"`
	Error    string         `json:"error,omitempty"`
	Queries  []evalQueryDTO `json:"queries,omitempty"`
}

func fromEvalStatusDTO(d evalStatusDTO) domain.EvalStatus {
	return domain.EvalStatus{
		Enabled:  d.Enabled,
		Paused:   d.Paused,
		State:    d.State,
		Score:    d.Score,
		Baseline: d.Baseline,
		LastRun:  d.LastRun,
		Error:    d.Error,
		Queries:  mapSlice(d.Queries, fromEvalQueryDTO),
	}
}

type evalQueryDTO struct {
	Query    string `json:"query"`
	Expect   string `json:"expect"`
	Passed   bool   `json:"passed"`
	Position int    `json:"position"`
}

func fromEvalQueryDTO(d evalQueryDTO) domain.EvalQuery {
	return domain.EvalQuery{
		Query:    d.Query,
		Expect:   d.Expect,
		Passed:   d.Passed,
		Position: d.Position,
	}
}

type acquisitionStatusDTO struct {
	InFlight      int    `json:"in_flight"`
	Succeeded     uint64 `json:"succeeded"`
	Failed        uint64 `json:"failed"`
	Rejected      uint64 `json:"rejected"`
	QueueDepth    int    `json:"queue_depth"`
	QueueCapacity int    `json:"queue_capacity"`
}

func fromAcquisitionStatusDTO(d acquisitionStatusDTO) domain.AcquisitionStatus {
	return domain.AcquisitionStatus{
		InFlight:      d.InFlight,
		Succeeded:     d.Succeeded,
		Failed:        d.Failed,
		Rejected:      d.Rejected,
		QueueDepth:    d.QueueDepth,
		QueueCapacity: d.QueueCapacity,
	}
}

type clientSLIDTO struct {
	SinceMs     int64  `json:"since_ms"`
	UntilMs     int64  `json:"until_ms"`
	PlayAttempt uint64 `json:"play_attempt"`
	PlayOK      uint64 `json:"play_ok"`
	SignInOK    uint64 `json:"signin_ok"`
	AuthFailed  uint64 `json:"auth_failed"`
}

func fromClientSLIDTO(d clientSLIDTO) domain.ClientSLICounts {
	return domain.ClientSLICounts{
		PlayAttempt: d.PlayAttempt,
		PlayOK:      d.PlayOK,
		SignInOK:    d.SignInOK,
		AuthFailed:  d.AuthFailed,
	}
}

type discographyQualityDTO struct {
	WindowDays   int                  `json:"window_days"`
	GroupBy      string               `json:"group_by"`
	Cases        []discographyCaseDTO `json:"cases"`
	SuspectRate  float64              `json:"suspect_rate"`
	LastSampleAt time.Time            `json:"last_sample_at"`
}

func fromDiscographyQualityDTO(d discographyQualityDTO) domain.DiscographyQuality {
	return domain.DiscographyQuality{
		WindowDays:   d.WindowDays,
		GroupBy:      d.GroupBy,
		Cases:        mapSlice(d.Cases, fromDiscographyCaseDTO),
		SuspectRate:  d.SuspectRate,
		LastSampleAt: d.LastSampleAt,
	}
}

type discographyCaseDTO struct {
	Artist             string         `json:"artist"`
	ArtistRef          string         `json:"artist_ref"`
	Releases           int            `json:"releases"`
	SingleProvider     int            `json:"single_provider"`
	SingleProviderNoID int            `json:"single_provider_no_id"`
	ProviderCounts     map[string]int `json:"provider_counts"`
	LastSeen           time.Time      `json:"last_seen"`
}

func fromDiscographyCaseDTO(d discographyCaseDTO) domain.DiscographyCase {
	return domain.DiscographyCase{
		Artist:             d.Artist,
		ArtistRef:          d.ArtistRef,
		Releases:           d.Releases,
		SingleProvider:     d.SingleProvider,
		SingleProviderNoID: d.SingleProviderNoID,
		ProviderCounts:     d.ProviderCounts,
		LastSeen:           d.LastSeen,
	}
}

type eventDTO struct {
	Type      string    `json:"type"`
	Timestamp time.Time `json:"timestamp"`
	User      string    `json:"user,omitempty"`
	Subject   string    `json:"subject,omitempty"`
	CorrID    string    `json:"corr_id,omitempty"`
}

func fromEventDTO(d eventDTO) domain.Event {
	return domain.Event{
		Type:      d.Type,
		Timestamp: d.Timestamp,
		User:      d.User,
		Subject:   d.Subject,
		CorrID:    d.CorrID,
	}
}

type logRecordDTO struct {
	Time    time.Time         `json:"time"`
	Level   string            `json:"level"`
	Message string            `json:"msg"`
	Fields  map[string]string `json:"attrs,omitempty"`
}

func fromLogRecordDTO(d logRecordDTO) domain.LogRecord {
	return domain.LogRecord{
		Time:    d.Time,
		Level:   d.Level,
		Message: d.Message,
		Fields:  d.Fields,
	}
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
