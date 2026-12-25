package handler

import (
	"altune/api/platform/monitoring/internal/core"
	"altune/api/platform/monitoring/internal/ports"
	"altune/api/platform/monitoring/internal/shell"
	"altune/api/shared/events"
	"time"
)

type AcquisitionJobState string

const (
	AcquisitionJobStateQueued    AcquisitionJobState = "queued"
	AcquisitionJobStateRunning   AcquisitionJobState = "running"
	AcquisitionJobStateSucceeded AcquisitionJobState = "succeeded"
	AcquisitionJobStateFailed    AcquisitionJobState = "failed"
	AcquisitionJobStateCancelled AcquisitionJobState = "cancelled"
	AcquisitionJobStateRetrying  AcquisitionJobState = "retrying"
	AcquisitionJobStateKept      AcquisitionJobState = "kept"
)

type discographyQualityResponse struct {
	WindowDays   int                  `json:"window_days"`
	GroupBy      string               `json:"group_by"`
	Cases        []discographyCaseDTO `json:"cases"`
	SuspectRate  float64              `json:"suspect_rate"`
	LastSampleAt time.Time            `json:"last_sample_at"`
}

type SLOTier string

const (
	SLOTierHeadline     SLOTier = "headline"
	SLOTierDiagnostic   SLOTier = "diagnostic"
	SLOTierAspirational SLOTier = "aspirational"
)

type SLOStatusText string

const (
	SLOStatusOK            SLOStatusText = "ok"
	SLOStatusBurning       SLOStatusText = "burning"
	SLOStatusPendingEvents SLOStatusText = "pending-events"
	SLOStatusNotEvaluating SLOStatusText = "not-evaluating"
	SLOStatusStale         SLOStatusText = "stale"
)

type sloStatusDTO struct {
	Name            string        `json:"name"`
	Feature         string        `json:"feature"`
	Tier            SLOTier       `json:"tier"`
	Target          float64       `json:"target"`
	WindowDays      int           `json:"window_days"`
	Good            uint64        `json:"good"`
	Total           uint64        `json:"total"`
	Attainment      *float64      `json:"attainment"`
	BudgetRemaining *float64      `json:"budget_remaining"`
	Burn1h          float64       `json:"burn_1h"`
	Burn24h         float64       `json:"burn_24h"`
	Status          SLOStatusText `json:"status"`
	EvaluatedAtMs   int64         `json:"evaluated_at_ms"`
}

type slosResponse struct {
	Evaluating         bool           `json:"evaluating"`
	LiveIntervalSecs   int64          `json:"live_interval_seconds"`
	LiveCadenceLowered bool           `json:"live_cadence_lowered"`
	SlowestQuery       string         `json:"slowest_live_query"`
	SlowestQueryMs     int64          `json:"slowest_live_query_ms"`
	LastLiveMs         int64          `json:"last_live_ms"`
	LastRollupMs       int64          `json:"last_rollup_ms"`
	SLOs               []sloStatusDTO `json:"slos"`
}

type postgresLimitsDTO struct {
	WALBytes     int64 `json:"wal_bytes"`
	ArchiveReady int   `json:"archive_ready"`
}

type postgresHealthResponse struct {
	Enabled         bool              `json:"enabled"`
	CheckedAtMs     int64             `json:"checked_at_ms"`
	WALBytes        int64             `json:"wal_bytes"`
	ArchiveReady    int               `json:"archive_ready"`
	ArchiverFailing bool              `json:"archiver_failing"`
	Limits          postgresLimitsDTO `json:"limits"`
	Breaches        []string          `json:"breaches"`
}

type tapEventDTO struct {
	Type      string           `json:"type" format:"text"`
	Timestamp time.Time        `json:"timestamp"`
	User      string           `json:"user,omitempty"`
	Subject   string           `json:"subject,omitempty"`
	CorrID    tapCorrelationID `json:"corr_id,omitempty"`
}

type evalQueryDTO struct {
	Query    string `json:"query"`
	Expect   string `json:"expect"`
	Passed   bool   `json:"passed"`
	Position int    `json:"position"`
}

type evalStatusDTO struct {
	Enabled  bool           `json:"enabled"`
	Paused   bool           `json:"paused"`
	State    shell.State    `json:"state"`
	Score    *float64       `json:"score,omitempty"`
	Baseline *float64       `json:"baseline,omitempty"`
	Errored  int            `json:"errored,omitempty"`
	LastRun  *time.Time     `json:"last_run,omitempty"`
	Error    string         `json:"error,omitempty"`
	Queries  []evalQueryDTO `json:"queries,omitempty"`
}

type acquisitionToolsDTO struct {
	Ffprobe bool `json:"ffprobe"`
	Ffmpeg  bool `json:"ffmpeg"`
	Fpcalc  bool `json:"fpcalc"`
	YtDlp   bool `json:"yt_dlp"`
}

type acquisitionJobDTO struct {
	TrackID        acquisitionTrackID      `json:"track_id"`
	Title          string                  `json:"title,omitempty"`
	Artist         string                  `json:"artist,omitempty"`
	Album          string                  `json:"album,omitempty"`
	SourceURL      string                  `json:"source_url,omitempty"`
	ResolvedSource string                  `json:"source,omitempty" format:"text"`
	State          AcquisitionJobState     `json:"state"`
	Stage          events.AcquisitionStage `json:"stage,omitempty"`
	ScheduledAt    time.Time               `json:"scheduled_at"`
	ElapsedMs      int64                   `json:"elapsed_ms"`
	Reason         string                  `json:"reason,omitempty" format:"text"`
	Provenance     string                  `json:"provenance,omitempty"`
}

type acquisitionStatusDTO struct {
	InFlight           int                 `json:"in_flight"`
	Succeeded          uint64              `json:"succeeded"`
	Failed             uint64              `json:"failed"`
	Rejected           uint64              `json:"rejected"`
	Paused             bool                `json:"paused"`
	QueueDepth         int                 `json:"queue_depth"`
	QueueCapacity      int                 `json:"queue_capacity"`
	OldestPendingAgeMs int64               `json:"oldest_pending_age_ms"`
	QueueDepthKnown    bool                `json:"queue_depth_known"`
	Verification       acquisitionToolsDTO `json:"verification"`
	ActiveJobs         []acquisitionJobDTO `json:"jobs"`
	Recent             []acquisitionJobDTO `json:"recent"`
}

type dependencyHealthDTO struct {
	DB     DepStatus           `json:"db"`
	Redis  DepStatus           `json:"redis"`
	Auth   DepStatus           `json:"auth"`
	Detail dependencyDetailDTO `json:"detail"`
}

type dependencyDetailDTO struct {
	DBLatencyMs    int64     `json:"db_latency_ms"`
	DBError        string    `json:"db_error,omitempty"`
	RedisLatencyMs int64     `json:"redis_latency_ms"`
	RedisError     string    `json:"redis_error,omitempty"`
	AuthLatencyMs  int64     `json:"auth_latency_ms"`
	AuthError      string    `json:"auth_error,omitempty"`
	CheckedAt      time.Time `json:"checked_at"`
}

func dependencyHealthWire(d DependencyHealth) dependencyHealthDTO {
	return dependencyHealthDTO{
		DB: d.DB, Redis: d.Redis, Auth: d.Auth,
		Detail: dependencyDetailDTO{
			DBLatencyMs: d.Detail.DBLatencyMs, DBError: d.Detail.DBError,
			RedisLatencyMs: d.Detail.RedisLatencyMs, RedisError: d.Detail.RedisError,
			AuthLatencyMs: d.Detail.AuthLatencyMs, AuthError: d.Detail.AuthError,
			CheckedAt: d.Detail.CheckedAt,
		},
	}
}

type eventBusStats struct {
	Dropped uint64 `json:"dropped_total"`
}

type eventTapStats struct {
	TapDropped  uint64 `json:"tap_dropped_total"`
	FeedDropped uint64 `json:"feed_dropped_total"`
}

type leaderStats struct {
	Attempts  int64 `json:"acquire_attempts_total"`
	Wins      int64 `json:"acquire_wins_total"`
	Contended int64 `json:"acquire_contended_total"`
	Failures  int64 `json:"acquire_failures_total"`
	TermEnds  int64 `json:"term_ends_total"`
	HoldsLost int64 `json:"holds_lost_total"`
}

type alertMonitorStats struct {
	LastPass            time.Time `json:"last_pass"`
	LastNotifyOK        bool      `json:"last_notify_ok"`
	ConsecutiveFailures int64     `json:"consecutive_failures"`
	ContainedPanics     uint64    `json:"contained_panics"`
	SilentNotifier      bool      `json:"nop_notifier"`
	LastNotifyOKAt      time.Time `json:"last_notify_ok_at"`
	LastNotifyErrorAt   time.Time `json:"last_notify_error_at"`
}

type bucketCountStats struct {
	LeMs  string `json:"le_ms"`
	Count uint64 `json:"count"`
}

type statusClassStats struct {
	Count2xx uint64 `json:"2xx"`
	Count4xx uint64 `json:"4xx"`
	Count5xx uint64 `json:"5xx"`
}

type routeLatencyStats struct {
	Count   uint64             `json:"count"`
	SumMs   uint64             `json:"sum_ms"`
	Buckets []bucketCountStats `json:"buckets"`
	Status  statusClassStats   `json:"status"`
}

type latencyStats struct {
	Routes map[string]routeLatencyStats `json:"routes"`
}

type healthResponse struct {
	dependencyHealthDTO
	Goroutines int    `json:"goroutines"`
	HeapMB     uint64 `json:"heap_mb"`
}

type discographyCaseDTO struct {
	Artist                     string         `json:"artist"`
	ArtistRef                  string         `json:"artist_ref"`
	Releases                   int            `json:"releases"`
	SingleProvider             int            `json:"single_provider"`
	SingleProviderUnidentified int            `json:"single_provider_no_id"`
	ProviderCounts             map[string]int `json:"provider_counts"`
	LastSeen                   time.Time      `json:"last_seen"`
}

type discographyQualityResult struct {
	cases       []discographyCaseDTO
	suspectRate float64
	lastSample  time.Time
}

const eventStreamMedia = "text/event-stream"

type CoverageChannelName string

const (
	CoverageChannelClientEvents     CoverageChannelName = "client_events"
	CoverageChannelSearchEvents     CoverageChannelName = "search_events"
	CoverageChannelOpenClientEvents CoverageChannelName = "open_client_events"
)

type CoveragePlatformName string

const (
	CoveragePlatformWeb       CoveragePlatformName = "web"
	CoveragePlatformIOS       CoveragePlatformName = "ios"
	CoveragePlatformSynthetic CoveragePlatformName = "synthetic"
	CoveragePlatformServer    CoveragePlatformName = "server"
	CoveragePlatformOther     CoveragePlatformName = "other"
)

type coverageQuery struct {
	WindowHours int `query:"window_hours" default:"24" minimum:"1" maximum:"168"`
}

type coverageChannelDTO struct {
	Channel    CoverageChannelName `json:"channel"`
	Events     int64               `json:"events"`
	EventTypes int64               `json:"event_types"`
}

type coverageRefusalsDTO struct {
	Invalid      int64 `json:"invalid"`
	Unauthorized int64 `json:"unauthorized"`
	TooLarge     int64 `json:"too_large"`
	RateLimited  int64 `json:"rate_limited"`
	Unavailable  int64 `json:"unavailable"`
	Rejected     int64 `json:"rejected"`
}

type coveragePlatformDTO struct {
	Platform      CoveragePlatformName `json:"platform"`
	Channels      []coverageChannelDTO `json:"channels"`
	EventsTotal   int64                `json:"events_total"`
	RefusalsTotal int64                `json:"refusals_total"`
	Refusals      coverageRefusalsDTO  `json:"refusals"`
}

type coverageResponse struct {
	WindowHours int                   `json:"window_hours"`
	Since       time.Time             `json:"since"`
	Until       time.Time             `json:"until"`
	QueryMs     int64                 `json:"query_ms"`
	Platforms   []coveragePlatformDTO `json:"platforms"`
}

type discographyQualityQuery struct {
	WindowDays int                      `query:"window_days" default:"30" minimum:"1" maximum:"365"`
	By         ports.DiscographyGroupBy `query:"by"`
}

type providerOutcomesDTO struct {
	OK    int64 `json:"ok"`
	Quota int64 `json:"quota"`
	Error int64 `json:"error"`
}

type requestMetricsStoreBucketDTO struct {
	LeMs  string `json:"le_ms"`
	Count uint64 `json:"count"`
}

type requestMetricsStoreCallTimesDTO struct {
	Count   uint64                         `json:"count"`
	SumMs   uint64                         `json:"sum_ms"`
	Buckets []requestMetricsStoreBucketDTO `json:"buckets"`
}

type requestMetricsLiveDTO struct {
	StoreCalls  map[string]int64                `json:"store_calls_total"`
	StoreAdd    requestMetricsStoreCallTimesDTO `json:"store_add_ms"`
	StoreCounts requestMetricsStoreCallTimesDTO `json:"store_counts_ms"`
	CarriedRows int64                           `json:"flush_carried_rows"`
}

type liveMetricsResponse struct {
	Latency        latencyStats                   `json:"latency"`
	Providers      map[string]providerOutcomesDTO `json:"providers"`
	RequestMetrics *requestMetricsLiveDTO         `json:"requestmetrics,omitempty"`
}

type tapCorrelationID string

type clientEventCorrelationID string

type acquisitionTrackID string

type ignoredID string

type clientEventPayload core.Payload

func (clientEventPayload) JSONSchemaBytes() ([]byte, error) {
	return []byte(`{"type":["object","null"],"additionalProperties":true}`), nil
}

type publicEventPayload core.Payload

func (publicEventPayload) JSONSchemaBytes() ([]byte, error) {
	return []byte(`{"type":["object","null"],"maxProperties":12,"additionalProperties":{"type":["string","number","boolean","null"]}}`), nil
}

type publicClientEventRequest struct {
	Type             core.OpenEventType       `json:"type"`
	EventID          core.ClientEventID       `json:"event_id" format:"uuid"`
	CorrelationID    core.ClientCorrelationID `json:"correlation_id" format:"uuid"`
	ClientOccurredAt string                   `json:"client_occurred_at" format:"date-time"`
	Payload          publicEventPayload       `json:"payload"`
}

type clientEventRequest struct {
	Type             core.ClientEventType     `json:"type"`
	EventID          *core.ClientEventID      `json:"event_id" minLength:"1"`
	CorrelationID    clientEventCorrelationID `json:"correlation_id"`
	ClientOccurredAt string                   `json:"client_occurred_at"`
	Payload          clientEventPayload       `json:"payload"`
	IgnoredSearchID  ignoredID                `json:"search_id"`
	IgnoredQueryNorm string                   `json:"query_norm"`
}
