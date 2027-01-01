package goapi

import "time"

type AcquisitionJobDTO struct {
	Album       string    `json:"album,omitempty"`
	Artist      string    `json:"artist,omitempty"`
	ElapsedMs   int64     `json:"elapsed_ms"`
	Provenance  string    `json:"provenance,omitempty"`
	Reason      string    `json:"reason,omitempty"`
	ScheduledAt time.Time `json:"scheduled_at"`
	Source      string    `json:"source,omitempty"`
	SourceURL   string    `json:"source_url,omitempty"`
	Stage       string    `json:"stage,omitempty"`
	State       string    `json:"state"`
	Title       string    `json:"title,omitempty"`
	TrackID     string    `json:"track_id"`
}

type AcquisitionStatusDTO struct {
	Failed             uint64              `json:"failed"`
	InFlight           int64               `json:"in_flight"`
	Jobs               []AcquisitionJobDTO `json:"jobs"`
	OldestPendingAgeMs int64               `json:"oldest_pending_age_ms"`
	Paused             bool                `json:"paused"`
	QueueCapacity      int64               `json:"queue_capacity"`
	QueueDepth         int64               `json:"queue_depth"`
	QueueDepthKnown    bool                `json:"queue_depth_known"`
	Recent             []AcquisitionJobDTO `json:"recent"`
	Rejected           uint64              `json:"rejected"`
	Succeeded          uint64              `json:"succeeded"`
	Verification       AcquisitionToolsDTO `json:"verification"`
}

type AcquisitionToolsDTO struct {
	Ffmpeg  bool `json:"ffmpeg"`
	Ffprobe bool `json:"ffprobe"`
	Fpcalc  bool `json:"fpcalc"`
	YtDlp   bool `json:"yt_dlp"`
}

type BucketCountStats struct {
	Count uint64 `json:"count"`
	LeMs  string `json:"le_ms"`
}

type CapturedRecord struct {
	Attrs map[string]string `json:"attrs,omitempty"`
	Level string            `json:"level"`
	Msg   string            `json:"msg"`
	Time  time.Time         `json:"time"`
}

type CoverageChannelDTO struct {
	Channel    string `json:"channel"`
	EventTypes int64  `json:"event_types"`
	Events     int64  `json:"events"`
}

type CoveragePlatformDTO struct {
	Channels      []CoverageChannelDTO `json:"channels"`
	EventsTotal   int64                `json:"events_total"`
	Platform      string               `json:"platform"`
	Refusals      CoverageRefusalsDTO  `json:"refusals"`
	RefusalsTotal int64                `json:"refusals_total"`
}

type CoverageRefusalsDTO struct {
	Invalid      int64 `json:"invalid"`
	RateLimited  int64 `json:"rate_limited"`
	Rejected     int64 `json:"rejected"`
	TooLarge     int64 `json:"too_large"`
	Unauthorized int64 `json:"unauthorized"`
	Unavailable  int64 `json:"unavailable"`
}

type CoverageResponse struct {
	Platforms   []CoveragePlatformDTO `json:"platforms"`
	QueryMs     int64                 `json:"query_ms"`
	Since       time.Time             `json:"since"`
	Until       time.Time             `json:"until"`
	WindowHours int64                 `json:"window_hours"`
}

type DependencyDetailDTO struct {
	AuthError      string    `json:"auth_error,omitempty"`
	AuthLatencyMs  int64     `json:"auth_latency_ms"`
	CheckedAt      time.Time `json:"checked_at"`
	DBError        string    `json:"db_error,omitempty"`
	DBLatencyMs    int64     `json:"db_latency_ms"`
	RedisError     string    `json:"redis_error,omitempty"`
	RedisLatencyMs int64     `json:"redis_latency_ms"`
}

type DiscographyCaseDTO struct {
	Artist             string           `json:"artist"`
	ArtistRef          string           `json:"artist_ref"`
	LastSeen           time.Time        `json:"last_seen"`
	ProviderCounts     map[string]int64 `json:"provider_counts"`
	Releases           int64            `json:"releases"`
	SingleProvider     int64            `json:"single_provider"`
	SingleProviderNoID int64            `json:"single_provider_no_id"`
}

type DiscographyQualityResponse struct {
	Cases        []DiscographyCaseDTO `json:"cases"`
	GroupBy      string               `json:"group_by"`
	LastSampleAt time.Time            `json:"last_sample_at"`
	SuspectRate  float64              `json:"suspect_rate"`
	WindowDays   int64                `json:"window_days"`
}

type EvalQueryDTO struct {
	Expect   string `json:"expect"`
	Passed   bool   `json:"passed"`
	Position int64  `json:"position"`
	Query    string `json:"query"`
}

type EvalStatusDTO struct {
	Baseline *float64       `json:"baseline,omitempty"`
	Enabled  bool           `json:"enabled"`
	Error    string         `json:"error,omitempty"`
	Errored  int64          `json:"errored,omitempty"`
	LastRun  *time.Time     `json:"last_run,omitempty"`
	Paused   bool           `json:"paused"`
	Queries  []EvalQueryDTO `json:"queries,omitempty"`
	Score    *float64       `json:"score,omitempty"`
	State    string         `json:"state"`
}

type HealthResponse struct {
	Auth       string              `json:"auth"`
	DB         string              `json:"db"`
	Detail     DependencyDetailDTO `json:"detail"`
	Goroutines int64               `json:"goroutines"`
	HeapMb     uint64              `json:"heap_mb"`
	Redis      string              `json:"redis"`
}

type LatencyStats struct {
	Routes map[string]RouteLatencyStats `json:"routes"`
}

type LiveMetricsResponse struct {
	Latency        LatencyStats                   `json:"latency"`
	Providers      map[string]ProviderOutcomesDTO `json:"providers"`
	Requestmetrics RequestMetricsLiveDTO          `json:"requestmetrics,omitempty"`
}

type PostgresHealthResponse struct {
	ArchiveReady    int64             `json:"archive_ready"`
	ArchiverFailing bool              `json:"archiver_failing"`
	Breaches        []string          `json:"breaches"`
	CheckedAtMs     int64             `json:"checked_at_ms"`
	Enabled         bool              `json:"enabled"`
	Limits          PostgresLimitsDTO `json:"limits"`
	WalBytes        int64             `json:"wal_bytes"`
}

type PostgresLimitsDTO struct {
	ArchiveReady int64 `json:"archive_ready"`
	WalBytes     int64 `json:"wal_bytes"`
}

type ProviderOutcomesDTO struct {
	Error int64 `json:"error"`
	Ok    int64 `json:"ok"`
	Quota int64 `json:"quota"`
}

type RequestMetricsLiveDTO struct {
	FlushCarriedRows int64                           `json:"flush_carried_rows"`
	StoreAddMs       RequestMetricsStoreCallTimesDTO `json:"store_add_ms"`
	StoreCallsTotal  map[string]int64                `json:"store_calls_total"`
	StoreCountsMs    RequestMetricsStoreCallTimesDTO `json:"store_counts_ms"`
}

type RequestMetricsStoreBucketDTO struct {
	Count uint64 `json:"count"`
	LeMs  string `json:"le_ms"`
}

type RequestMetricsStoreCallTimesDTO struct {
	Buckets []RequestMetricsStoreBucketDTO `json:"buckets"`
	Count   uint64                         `json:"count"`
	SumMs   uint64                         `json:"sum_ms"`
}

type RouteLatencyStats struct {
	Buckets []BucketCountStats `json:"buckets"`
	Count   uint64             `json:"count"`
	Status  StatusClassStats   `json:"status"`
	SumMs   uint64             `json:"sum_ms"`
}

type SloStatusDTO struct {
	Attainment      *float64 `json:"attainment"`
	BudgetRemaining *float64 `json:"budget_remaining"`
	Burn1h          float64  `json:"burn_1h"`
	Burn24h         float64  `json:"burn_24h"`
	EvaluatedAtMs   int64    `json:"evaluated_at_ms"`
	Feature         string   `json:"feature"`
	Good            uint64   `json:"good"`
	Name            string   `json:"name"`
	Status          string   `json:"status"`
	Target          float64  `json:"target"`
	Tier            string   `json:"tier"`
	Total           uint64   `json:"total"`
	WindowDays      int64    `json:"window_days"`
}

type SlosResponse struct {
	Evaluating          bool           `json:"evaluating"`
	LastLiveMs          int64          `json:"last_live_ms"`
	LastRollupMs        int64          `json:"last_rollup_ms"`
	LiveCadenceLowered  bool           `json:"live_cadence_lowered"`
	LiveIntervalSeconds int64          `json:"live_interval_seconds"`
	Slos                []SloStatusDTO `json:"slos"`
	SlowestLiveQuery    string         `json:"slowest_live_query"`
	SlowestLiveQueryMs  int64          `json:"slowest_live_query_ms"`
}

type StatusClassStats struct {
	X2xx uint64 `json:"2xx"`
	X4xx uint64 `json:"4xx"`
	X5xx uint64 `json:"5xx"`
}

type TapEventDTO struct {
	CorrID    string    `json:"corr_id,omitempty"`
	Subject   string    `json:"subject,omitempty"`
	Timestamp time.Time `json:"timestamp"`
	Type      string    `json:"type"`
	User      string    `json:"user,omitempty"`
}
