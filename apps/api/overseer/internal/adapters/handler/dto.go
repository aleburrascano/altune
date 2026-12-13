package handler

import (
	"altune/api/overseer/internal/domain"
	"altune/api/overseer/internal/service"
	"time"
)

type healthDTO struct {
	Status        string `json:"status"`
	LastCycle     string `json:"last_cycle,omitempty"`
	BucketsOK     int    `json:"buckets_ok"`
	BucketsFailed int    `json:"buckets_failed"`
}

func toHealthDTO(status domain.CollectStatus) healthDTO {
	return healthDTO{
		Status:        "ok",
		LastCycle:     rfc3339OrEmpty(status.LastCycle),
		BucketsOK:     status.OK,
		BucketsFailed: status.Failed,
	}
}

type clientConfigDTO struct {
	AuthURL string `json:"authUrl"`
}

func toClientConfigDTO(c ClientConfig) clientConfigDTO {
	return clientConfigDTO(c)
}

type ownerHealthDTO struct {
	LastCycle     string         `json:"lastCycle,omitempty"`
	BucketsOK     int            `json:"bucketsOk"`
	BucketsFailed int            `json:"bucketsFailed"`
	Credential    *credentialDTO `json:"credential,omitempty"`
}

type credentialDTO struct {
	OK                  bool   `json:"ok"`
	LastRefresh         string `json:"lastRefresh,omitempty"`
	ConsecutiveFailures int    `json:"consecutiveFailures"`
	PersistFailed       bool   `json:"persistFailed"`
	PasswordGrant       bool   `json:"passwordGrant"`
	LastError           string `json:"lastError,omitempty"`
}

func toOwnerHealthDTO(status domain.CollectStatus, credential func() (domain.CredentialHealth, bool)) ownerHealthDTO {
	return ownerHealthDTO{
		LastCycle:     rfc3339OrEmpty(status.LastCycle),
		BucketsOK:     status.OK,
		BucketsFailed: status.Failed,
		Credential:    toCredentialDTO(credential),
	}
}

func toCredentialDTO(credential func() (domain.CredentialHealth, bool)) *credentialDTO {
	health, ok := credential()
	if !ok {
		return nil
	}
	return &credentialDTO{
		OK:                  health.OK(),
		LastRefresh:         rfc3339OrEmpty(health.LastRefresh),
		ConsecutiveFailures: health.ConsecutiveFailures,
		PersistFailed:       health.PersistFailed,
		PasswordGrant:       health.PasswordGrant,
		LastError:           health.LastError,
	}
}

func rfc3339OrEmpty(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

type bucketsDTO struct {
	Buckets []snapshotDTO `json:"buckets"`
}

type snapshotDTO struct {
	ID        domain.BucketID `json:"id"`
	Title     string          `json:"title"`
	State     domain.State    `json:"state"`
	Severity  domain.Severity `json:"severity"`
	Headline  string          `json:"headline"`
	Reason    string          `json:"reason,omitempty"`
	UpdatedAt time.Time       `json:"updatedAt"`
	Data      bucketDataDTO   `json:"data"`
	Spark     []sparkPointDTO `json:"spark,omitempty"`
}

type sparkPointDTO struct {
	At time.Time `json:"at"`
	V  float64   `json:"v"`
}

func toSnapshotDTOs(snaps []domain.Snapshot) []snapshotDTO {
	out := make([]snapshotDTO, 0, len(snaps))
	for _, s := range snaps {
		out = append(out, snapshotDTO{
			ID:        s.ID,
			Title:     s.Title,
			State:     s.State,
			Severity:  s.Severity,
			Headline:  s.Headline,
			Reason:    s.Reason,
			UpdatedAt: s.UpdatedAt,
			Data:      dataDTO(s.Data),
			Spark:     toSparkDTOs(s.Spark),
		})
	}
	return out
}

func toSparkDTOs(points []domain.SparkPoint) []sparkPointDTO {
	if points == nil {
		return nil
	}
	out := make([]sparkPointDTO, len(points))
	for i, p := range points {
		out[i] = sparkPointDTO{At: p.At, V: p.V}
	}
	return out
}

type seriesPointDTO struct {
	At  time.Time `json:"at"`
	V   float64   `json:"v"`
	Min *float64  `json:"min,omitempty"`
	Max *float64  `json:"max,omitempty"`
}

type seriesDTO struct {
	Bucket string                      `json:"bucket"`
	Range  string                      `json:"range"`
	Series map[string][]seriesPointDTO `json:"series"`
}

type bucketDataDTO interface{ isBucketDataDTO() }

type unavailableDataDTO struct {
	Error string `json:"error"`
}

func (unavailableDataDTO) isBucketDataDTO() {}

func dataDTO(payload domain.BucketData) bucketDataDTO {
	switch v := payload.(type) {
	case service.BackendPerfData:
		return toBackendPerfDataDTO(v)
	case service.CostData:
		return toCostDataDTO(v)
	case service.DomainQualityData:
		return toDomainQualityDataDTO(v)
	case service.HeartbeatData:
		return toHeartbeatDataDTO(v)
	case service.LiveActivityData:
		return toLiveActivityDataDTO(v)
	case service.LogsData:
		return toLogsDataDTO(v)
	case service.PostgresData:
		return toPostgresDataDTO(v)
	case service.ReliabilityData:
		return toReliabilityDataDTO(v)
	case service.SecurityData:
		return toSecurityDataDTO(v)
	case service.UsageData:
		return toUsageDataDTO(v)
	case service.VMStorageData:
		return toVMStorageDataDTO(v)
	case service.UnavailableData:
		return unavailableDataDTO{Error: service.PanelUnavailable}
	}
	return unavailableDataDTO{Error: service.PanelUnavailable}
}

type backendPerfDataDTO struct {
	Routes     []routeStatDTO `json:"routes"`
	Throughput []signalDTO    `json:"throughput"`
}

func (backendPerfDataDTO) isBucketDataDTO() {}

func toBackendPerfDataDTO(v service.BackendPerfData) backendPerfDataDTO {
	return backendPerfDataDTO{
		Routes:     mapSlice(v.Routes, toRouteStatDTO),
		Throughput: mapSlice(v.Throughput, toSignalDTO),
	}
}

type routeStatDTO struct {
	Route        string        `json:"route"`
	Count        uint64        `json:"count"`
	ErrorRate    float64       `json:"error_rate"`
	ErrorSamples uint64        `json:"error_samples"`
	P50          percentileDTO `json:"p50"`
	P95          percentileDTO `json:"p95"`
	P99          percentileDTO `json:"p99"`
}

func toRouteStatDTO(v service.RouteStat) routeStatDTO {
	return routeStatDTO{
		Route:        v.Route,
		Count:        v.Count,
		ErrorRate:    v.ErrorRate,
		ErrorSamples: v.ErrorSamples,
		P50:          toPercentileDTO(v.P50),
		P95:          toPercentileDTO(v.P95),
		P99:          toPercentileDTO(v.P99),
	}
}

type percentileDTO struct {
	Ms       float64 `json:"ms"`
	Overflow bool    `json:"overflow"`
}

func toPercentileDTO(v service.Percentile) percentileDTO {
	return percentileDTO{
		Ms:       v.Ms,
		Overflow: v.Overflow,
	}
}

type signalDTO struct {
	At     time.Time            `json:"at"`
	Kind   string               `json:"kind"`
	Text   string               `json:"text"`
	CorrID domain.CorrelationID `json:"corrId,omitempty"`
}

func toSignalDTO(v domain.Signal) signalDTO {
	return signalDTO{
		At:     v.At,
		Kind:   v.Kind,
		Text:   v.Text,
		CorrID: v.CorrID,
	}
}

type sloStatusDTO struct {
	Name            domain.SLOName    `json:"name"`
	Feature         domain.SLOFeature `json:"feature"`
	Tier            domain.SLOTier    `json:"tier"`
	Target          float64           `json:"target"`
	WindowDays      int               `json:"windowDays"`
	Good            uint64            `json:"good"`
	Total           uint64            `json:"total"`
	Attainment      *float64          `json:"attainment"`
	BudgetRemaining *float64          `json:"budgetRemaining"`
	Burn1h          float64           `json:"burn1h"`
	Burn24h         float64           `json:"burn24h"`
	Status          domain.SLOState   `json:"status"`
	EvaluatedAt     *time.Time        `json:"evaluatedAt"`
}

type sloCadenceDTO struct {
	LastLive        *time.Time `json:"lastLive"`
	LastRollup      *time.Time `json:"lastRollup"`
	Lowered         bool       `json:"lowered"`
	IntervalSeconds int64      `json:"intervalSeconds"`
	SlowestQuery    string     `json:"slowestQuery"`
	SlowestQueryMs  int64      `json:"slowestQueryMs"`
}

func toSloCadenceDTO(v domain.SLOCadence) sloCadenceDTO {
	return sloCadenceDTO{
		LastLive:        instantOrNil(v.LastLive),
		LastRollup:      instantOrNil(v.LastRollup),
		Lowered:         v.Lowered,
		IntervalSeconds: int64(v.LiveInterval / time.Second),
		SlowestQuery:    v.SlowestQuery,
		SlowestQueryMs:  v.SlowestQueryTook.Milliseconds(),
	}
}

func instantOrNil(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

func toSloStatusDTO(v domain.SLOStatus) sloStatusDTO {
	return sloStatusDTO{
		Name:            v.Name,
		Feature:         v.Feature,
		Tier:            v.Tier,
		Target:          v.Target,
		WindowDays:      v.WindowDays,
		Good:            v.Good,
		Total:           v.Total,
		Attainment:      v.Attainment,
		BudgetRemaining: v.BudgetRemaining,
		Burn1h:          v.Burn1h,
		Burn24h:         v.Burn24h,
		Status:          v.State,
		EvaluatedAt:     instantOrNil(v.EvaluatedAt),
	}
}

type costDataDTO struct {
	Spend          *spendDTO         `json:"spend"`
	SpendStale     bool              `json:"spendStale"`
	SpendUpdatedAt time.Time         `json:"spendUpdatedAt"`
	Usage          *providerUsageDTO `json:"usage"`
	UsageStale     bool              `json:"usageStale"`
}

func (costDataDTO) isBucketDataDTO() {}

func toCostDataDTO(v service.CostData) costDataDTO {
	return costDataDTO{
		Spend:          mapPtr(v.Spend, toSpendDTO),
		SpendStale:     v.SpendStale,
		SpendUpdatedAt: v.SpendUpdatedAt,
		Usage: mapPtr(v.Usage, func(e domain.ProviderUsage) providerUsageDTO {
			return mapMap(e, toProviderOutcomesDTO)
		}),
		UsageStale: v.UsageStale,
	}
}

type spendDTO struct {
	Amount      float64        `json:"amount"`
	Currency    string         `json:"currency"`
	PeriodStart time.Time      `json:"periodStart"`
	PeriodEnd   time.Time      `json:"periodEnd"`
	Lines       []spendLineDTO `json:"lines"`
}

func toSpendDTO(v domain.Spend) spendDTO {
	return spendDTO{
		Amount:      v.Amount,
		Currency:    v.Currency,
		PeriodStart: v.PeriodStart,
		PeriodEnd:   v.PeriodEnd,
		Lines:       mapSlice(v.Lines, toSpendLineDTO),
	}
}

type spendLineDTO struct {
	Service string  `json:"service"`
	Amount  float64 `json:"amount"`
}

func toSpendLineDTO(v domain.SpendLine) spendLineDTO {
	return spendLineDTO{
		Service: v.Service,
		Amount:  v.Amount,
	}
}

type providerOutcomesDTO struct {
	OK    int64 `json:"ok"`
	Quota int64 `json:"quota"`
	Error int64 `json:"error"`
}

func toProviderOutcomesDTO(v domain.ProviderOutcomes) providerOutcomesDTO {
	return providerOutcomesDTO{
		OK:    v.OK,
		Quota: v.Quota,
		Error: v.Error,
	}
}

type domainQualityDataDTO struct {
	Eval         *evalStatusDTO         `json:"eval"`
	EvalStale    bool                   `json:"evalStale"`
	EvalAgeStale bool                   `json:"evalAgeStale"`
	Acquisition  *acquisitionStatusDTO  `json:"acquisition"`
	AcqStale     bool                   `json:"acqStale"`
	AcqWindow    *acqWindowDTO          `json:"acqWindow"`
	Discography  *discographyQualityDTO `json:"discography"`
	DiscoStale   bool                   `json:"discoStale"`
	DiscoTrend   []signalDTO            `json:"discoTrend"`
	SLOs         []sloStatusDTO         `json:"slos"`
	SLOStale     bool                   `json:"sloStale"`
	SLOEvaluated bool                   `json:"sloEvaluated"`
	SLOCadence   *sloCadenceDTO         `json:"sloCadence"`
	SLOLiveStale bool                   `json:"sloLiveStale"`
}

func (domainQualityDataDTO) isBucketDataDTO() {}

func toDomainQualityDataDTO(v service.DomainQualityData) domainQualityDataDTO {
	return domainQualityDataDTO{
		Eval:         mapPtr(v.Eval, toEvalStatusDTO),
		EvalStale:    v.EvalStale,
		EvalAgeStale: v.EvalAgeStale,
		Acquisition:  mapPtr(v.Acquisition, toAcquisitionStatusDTO),
		AcqStale:     v.AcqStale,
		AcqWindow:    mapPtr(v.AcqWindow, toAcqWindowDTO),
		Discography:  mapPtr(v.Discography, toDiscographyQualityDTO),
		DiscoStale:   v.DiscoStale,
		DiscoTrend:   mapSlice(v.DiscoTrend, toSignalDTO),
		SLOs:         mapSlice(v.SLOs, toSloStatusDTO),
		SLOStale:     v.SLOStale,
		SLOEvaluated: v.SLOEvaluated,
		SLOCadence:   mapPtr(v.SLOCadence, toSloCadenceDTO),
		SLOLiveStale: v.SLOLiveStale,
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
	Errored  int            `json:"errored,omitempty"`
	Queries  []evalQueryDTO `json:"queries,omitempty"`
}

func toEvalStatusDTO(v domain.EvalStatus) evalStatusDTO {
	return evalStatusDTO{
		Enabled:  v.Enabled,
		Paused:   v.Paused,
		State:    v.State,
		Score:    v.Score,
		Baseline: v.Baseline,
		LastRun:  v.LastRun,
		Error:    v.Error,
		Errored:  v.Errored,
		Queries:  mapSlice(v.Queries, toEvalQueryDTO),
	}
}

type evalQueryDTO struct {
	Query    string `json:"query"`
	Expect   string `json:"expect"`
	Passed   bool   `json:"passed"`
	Position int    `json:"position"`
}

func toEvalQueryDTO(v domain.EvalQuery) evalQueryDTO {
	return evalQueryDTO{
		Query:    v.Query,
		Expect:   v.Expect,
		Passed:   v.Passed,
		Position: v.Position,
	}
}

type acquisitionStatusDTO struct {
	InFlight      int    `json:"in_flight"`
	Succeeded     uint64 `json:"succeeded"`
	Failed        uint64 `json:"failed"`
	Rejected      uint64 `json:"rejected"`
	QueueDepth    int    `json:"queue_depth"`
	QueueCapacity int    `json:"queue_capacity"`

	QueueDepthKnown    bool                `json:"queue_depth_known"`
	OldestPendingAgeMs int64               `json:"oldest_pending_age_ms"`
	Jobs               []acquisitionJobDTO `json:"jobs"`
	Recent             []acquisitionJobDTO `json:"recent"`
	Verification       acquisitionToolsDTO `json:"verification"`
}

type acquisitionToolsDTO struct {
	YtDlp   bool `json:"yt_dlp"`
	Ffmpeg  bool `json:"ffmpeg"`
	Ffprobe bool `json:"ffprobe"`
	Fpcalc  bool `json:"fpcalc"`
}

type acquisitionJobDTO struct {
	TrackID     domain.TrackID `json:"track_id"`
	Title       string         `json:"title,omitempty"`
	Artist      string         `json:"artist,omitempty"`
	Album       string         `json:"album,omitempty"`
	Source      string         `json:"source,omitempty"`
	SourceURL   string         `json:"source_url,omitempty"`
	Provenance  string         `json:"provenance,omitempty"`
	Reason      string         `json:"reason,omitempty"`
	Stage       string         `json:"stage,omitempty"`
	State       string         `json:"state"`
	ScheduledAt time.Time      `json:"scheduled_at"`
	ElapsedMs   int64          `json:"elapsed_ms"`
}

func toAcquisitionJobDTO(v domain.AcquisitionJob) acquisitionJobDTO {
	return acquisitionJobDTO{
		TrackID:     v.Track,
		Title:       v.Title,
		Artist:      v.Artist,
		Album:       v.Album,
		Source:      v.Source,
		SourceURL:   v.SourceURL,
		Provenance:  v.Provenance,
		Reason:      v.Reason,
		Stage:       v.Stage,
		State:       v.State,
		ScheduledAt: v.ScheduledAt,
		ElapsedMs:   v.Elapsed.Milliseconds(),
	}
}

func toAcquisitionStatusDTO(v domain.AcquisitionStatus) acquisitionStatusDTO {
	return acquisitionStatusDTO{
		InFlight:      v.InFlight,
		Succeeded:     v.Succeeded,
		Failed:        v.Failed,
		Rejected:      v.Rejected,
		QueueDepth:    v.QueueDepth,
		QueueCapacity: v.QueueCapacity,

		QueueDepthKnown:    v.QueueDepthKnown,
		OldestPendingAgeMs: v.OldestPendingAge.Milliseconds(),
		Jobs:               mapSlice(v.Jobs, toAcquisitionJobDTO),
		Recent:             mapSlice(v.Recent, toAcquisitionJobDTO),
		Verification: acquisitionToolsDTO{
			YtDlp:   v.Tools.YtDlp,
			Ffmpeg:  v.Tools.Ffmpeg,
			Ffprobe: v.Tools.Ffprobe,
			Fpcalc:  v.Tools.Fpcalc,
		},
	}
}

type acqWindowDTO struct {
	Rate      float64 `json:"rate"`
	Completed uint64  `json:"completed"`
}

func toAcqWindowDTO(v service.AcqWindow) acqWindowDTO {
	return acqWindowDTO{
		Rate:      v.Rate,
		Completed: v.Completed,
	}
}

type discographyQualityDTO struct {
	WindowDays   int                  `json:"window_days"`
	GroupBy      string               `json:"group_by"`
	Cases        []discographyCaseDTO `json:"cases"`
	SuspectRate  float64              `json:"suspect_rate"`
	LastSampleAt time.Time            `json:"last_sample_at"`
}

func toDiscographyQualityDTO(v domain.DiscographyQuality) discographyQualityDTO {
	return discographyQualityDTO{
		WindowDays:   v.WindowDays,
		GroupBy:      v.GroupBy,
		Cases:        mapSlice(v.Cases, toDiscographyCaseDTO),
		SuspectRate:  v.SuspectRate,
		LastSampleAt: v.LastSampleAt,
	}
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

func toDiscographyCaseDTO(v domain.DiscographyCase) discographyCaseDTO {
	return discographyCaseDTO{
		Artist:                     v.Artist,
		ArtistRef:                  v.ArtistRef,
		Releases:                   v.Releases,
		SingleProvider:             v.SingleProvider,
		SingleProviderUnidentified: v.SingleProviderUnidentified,
		ProviderCounts:             v.ProviderCounts,
		LastSeen:                   v.LastSeen,
	}
}

type heartbeatDataDTO struct {
	Ticks []signalDTO `json:"ticks"`
}

func (heartbeatDataDTO) isBucketDataDTO() {}

func toHeartbeatDataDTO(v service.HeartbeatData) heartbeatDataDTO {
	return heartbeatDataDTO{
		Ticks: mapSlice(v.Ticks, toSignalDTO),
	}
}

type liveActivityDataDTO struct {
	Events            []signalDTO `json:"events"`
	InFlight          int         `json:"inFlight"`
	InFlightAvailable bool        `json:"inFlightAvailable"`
	Dropped           int         `json:"dropped"`
}

func (liveActivityDataDTO) isBucketDataDTO() {}

func toLiveActivityDataDTO(v service.LiveActivityData) liveActivityDataDTO {
	return liveActivityDataDTO{
		Events:            mapSlice(v.Events, toSignalDTO),
		InFlight:          v.InFlight,
		InFlightAvailable: v.InFlightAvailable,
		Dropped:           v.Dropped,
	}
}

type logsDataDTO struct {
	Records  []logRecordDTO `json:"records"`
	MinLevel string         `json:"minLevel"`
	Dropped  int            `json:"dropped"`
}

func (logsDataDTO) isBucketDataDTO() {}

func toLogsDataDTO(v service.LogsData) logsDataDTO {
	return logsDataDTO{
		Records:  mapSlice(v.Records, toLogRecordDTO),
		MinLevel: v.MinLevel,
		Dropped:  v.Dropped,
	}
}

type logRecordDTO struct {
	Time    time.Time         `json:"time"`
	Level   string            `json:"level"`
	Message string            `json:"msg"`
	Fields  map[string]string `json:"attrs,omitempty"`
}

func toLogRecordDTO(v domain.LogRecord) logRecordDTO {
	return logRecordDTO{
		Time:    v.Time,
		Level:   v.Level,
		Message: v.Message,
		Fields:  v.Fields,
	}
}

type postgresLimitsDTO struct {
	WALBytes     int64 `json:"walBytes"`
	ArchiveReady int   `json:"archiveReady"`
}

type postgresHealthDTO struct {
	Enabled         bool              `json:"enabled"`
	CheckedAt       time.Time         `json:"checkedAt"`
	WALBytes        int64             `json:"walBytes"`
	ArchiveReady    int               `json:"archiveReady"`
	ArchiverFailing bool              `json:"archiverFailing"`
	Limits          postgresLimitsDTO `json:"limits"`
	Breaches        []string          `json:"breaches"`
}

type postgresDataDTO struct {
	Health *postgresHealthDTO `json:"health"`
	Stale  bool               `json:"stale"`
}

func (postgresDataDTO) isBucketDataDTO() {}

func toPostgresDataDTO(v service.PostgresData) postgresDataDTO {
	return postgresDataDTO{Health: mapPtr(v.Health, toPostgresHealthDTO), Stale: v.Stale}
}

func toPostgresHealthDTO(v domain.PostgresHealth) postgresHealthDTO {
	return postgresHealthDTO{
		Enabled:         v.Enabled,
		CheckedAt:       v.CheckedAt,
		WALBytes:        v.WALBytes,
		ArchiveReady:    v.ArchiveReady,
		ArchiverFailing: v.ArchiverFailing,
		Limits:          postgresLimitsDTO{WALBytes: v.Limits.WALBytes, ArchiveReady: v.Limits.ArchiveReady},
		Breaches:        append([]string{}, v.Breaches...),
	}
}

type vmStorageLimitsDTO struct {
	DiskMinFreeBytes int64 `json:"diskMinFreeBytes"`
	BaseBackupHours  int64 `json:"baseBackupMaxAgeHours"`
	DumpHours        int64 `json:"dumpMaxAgeHours"`
}

type vmStorageReadingDTO struct {
	CheckedAt       time.Time          `json:"checkedAt"`
	DiskFreeBytes   int64              `json:"diskFreeBytes"`
	DiskKnown       bool               `json:"diskKnown"`
	BaseBackupHours int64              `json:"baseBackupAgeHours"`
	BaseBackupKnown bool               `json:"baseBackupKnown"`
	DumpHours       int64              `json:"dumpAgeHours"`
	DumpKnown       bool               `json:"dumpKnown"`
	Limits          vmStorageLimitsDTO `json:"limits"`
	Breaches        []string           `json:"breaches"`
}

type vmStorageDataDTO struct {
	Reading *vmStorageReadingDTO `json:"reading"`
	Stale   bool                 `json:"stale"`
	Off     bool                 `json:"off"`
}

func (vmStorageDataDTO) isBucketDataDTO() {}

func toVMStorageDataDTO(v service.VMStorageData) vmStorageDataDTO {
	return vmStorageDataDTO{Reading: mapPtr(v.Reading, toVMStorageReadingDTO), Stale: v.Stale, Off: v.Off}
}

func toVMStorageReadingDTO(v domain.VMStorageReading) vmStorageReadingDTO {
	return vmStorageReadingDTO{
		CheckedAt:       v.CheckedAt,
		DiskFreeBytes:   v.DiskFreeBytes,
		DiskKnown:       v.DiskKnown,
		BaseBackupHours: int64(v.BaseBackupAge / time.Hour),
		BaseBackupKnown: v.BaseBackupKnown,
		DumpHours:       int64(v.DumpAge / time.Hour),
		DumpKnown:       v.DumpKnown,
		Limits: vmStorageLimitsDTO{
			DiskMinFreeBytes: v.Limits.DiskMinFreeBytes,
			BaseBackupHours:  int64(v.Limits.BaseBackupMaxAge / time.Hour),
			DumpHours:        int64(v.Limits.DumpMaxAge / time.Hour),
		},
		Breaches: append([]string{}, v.Breaches...),
	}
}

type reliabilityDataDTO struct {
	Reachability string             `json:"reachability"`
	Health       *operatorHealthDTO `json:"health"`
	AdminStale   bool               `json:"adminStale"`
	History      []signalDTO        `json:"history"`
	Poll         []signalDTO        `json:"poll"`
}

func (reliabilityDataDTO) isBucketDataDTO() {}

func toReliabilityDataDTO(v service.ReliabilityData) reliabilityDataDTO {
	return reliabilityDataDTO{
		Reachability: v.Reachability,
		Health:       mapPtr(v.Health, toOperatorHealthDTO),
		AdminStale:   v.AdminStale,
		History:      mapSlice(v.History, toSignalDTO),
		Poll:         mapSlice(v.Poll, toSignalDTO),
	}
}

type operatorHealthDTO struct {
	DB         string          `json:"db"`
	Redis      string          `json:"redis"`
	Auth       string          `json:"auth"`
	Detail     healthDetailDTO `json:"detail"`
	Goroutines int             `json:"goroutines"`
	HeapMB     uint64          `json:"heap_mb"`
}

func toOperatorHealthDTO(v domain.OperatorHealth) operatorHealthDTO {
	return operatorHealthDTO{
		DB:         v.DB,
		Redis:      v.Redis,
		Auth:       v.Auth,
		Detail:     toHealthDetailDTO(v.Detail),
		Goroutines: v.Goroutines,
		HeapMB:     v.HeapMB,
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

func toHealthDetailDTO(v domain.HealthDetail) healthDetailDTO {
	return healthDetailDTO{
		DBLatencyMs:    v.DBLatencyMs,
		DBError:        v.DBError,
		RedisLatencyMs: v.RedisLatencyMs,
		RedisError:     v.RedisError,
		AuthLatencyMs:  v.AuthLatencyMs,
		AuthError:      v.AuthError,
		CheckedAt:      v.CheckedAt,
	}
}

type securityDataDTO struct {
	HasRun  bool           `json:"hasRun"`
	Passed  int            `json:"passed"`
	Total   int            `json:"total"`
	LastRun time.Time      `json:"lastRun"`
	Checks  []checkViewDTO `json:"checks"`
	History []signalDTO    `json:"history"`
}

func (securityDataDTO) isBucketDataDTO() {}

func toSecurityDataDTO(v service.SecurityData) securityDataDTO {
	return securityDataDTO{
		HasRun:  v.HasRun,
		Passed:  v.Passed,
		Total:   v.Total,
		LastRun: v.LastRun,
		Checks:  mapSlice(v.Checks, toCheckViewDTO),
		History: mapSlice(v.History, toSignalDTO),
	}
}

type checkViewDTO struct {
	Name    string `json:"name"`
	Desc    string `json:"desc"`
	Reached bool   `json:"reached"`
	Passed  bool   `json:"passed"`
	Status  int    `json:"status"`
	Error   string `json:"error,omitempty"`
}

func toCheckViewDTO(v service.CheckView) checkViewDTO {
	return checkViewDTO{
		Name:    v.Name,
		Desc:    v.Desc,
		Reached: v.Reached,
		Passed:  v.Passed,
		Status:  v.Status,
		Error:   v.Error,
	}
}

type usageDataDTO struct {
	Searches    []countDTO `json:"searches"`
	Plays       []countDTO `json:"plays"`
	Timeline    []countDTO `json:"timeline"`
	DroppedKeys int        `json:"droppedKeys"`
	Dropped     int        `json:"dropped"`
}

func (usageDataDTO) isBucketDataDTO() {}

func toUsageDataDTO(v service.UsageData) usageDataDTO {
	return usageDataDTO{
		Searches:    mapSlice(v.Searches, toCountDTO),
		Plays:       mapSlice(v.Plays, toCountDTO),
		Timeline:    mapSlice(v.Timeline, toCountDTO),
		DroppedKeys: v.DroppedKeys,
		Dropped:     v.Dropped,
	}
}

type countDTO struct {
	Label string `json:"label"`
	Count int    `json:"count"`
}

func toCountDTO(v service.Count) countDTO {
	return countDTO{
		Label: v.Label,
		Count: v.Count,
	}
}

type providerUsageDTO map[string]providerOutcomesDTO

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

func mapPtr[T, U any](in *T, f func(T) U) *U {
	if in == nil {
		return nil
	}
	out := f(*in)
	return &out
}
