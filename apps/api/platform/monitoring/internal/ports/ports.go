package ports

import (
	"altune/api/platform/monitoring/internal/core"
	"context"
	"errors"
	"fmt"
	"time"
)

type AcquisitionTools struct {
	Ffprobe bool
	Ffmpeg  bool
	Fpcalc  bool
	YtDlp   bool
}

type AcquisitionJob struct {
	TrackID        string
	Title          string
	Artist         string
	Album          string
	SourceURL      string
	ResolvedSource string
	State          string
	Stage          string
	ScheduledAt    time.Time
	ElapsedMs      int64
	Reason         string
	Provenance     string
}

type DownloadStatusReport struct {
	InFlight         int
	Succeeded        uint64
	Failed           uint64
	Rejected         uint64
	Paused           bool
	QueueDepth       int
	QueueCapacity    int
	OldestPendingAge time.Duration
	QueueDepthKnown  bool
	Tools            AcquisitionTools
	ActiveJobs       []AcquisitionJob
	Recent           []AcquisitionJob
}

type AcquisitionReader interface {
	Status(context.Context) DownloadStatusReport
}

type AlertNotifier interface {
	Notify(ctx context.Context, a core.Alert) error
	Silent() bool
}

type SLOStore interface {
	RunQuery(ctx context.Context, id core.SLOQueryID, since, until time.Time) ([]core.SLOQueryRow, error)
	UpsertDaily(ctx context.Context, day time.Time, rows []core.SLODailyRow) error
	DailyTotals(ctx context.Context, since, until time.Time) ([]core.SLODailyTotal, error)
}

type RouteOutcomeReader interface {
	RouteCounts(ctx context.Context, f core.RouteFilter, since, until time.Time) (core.WindowCounts, error)
}

type SLOReportReader interface {
	SLOReport() core.SLOReport
}

type ClientEventStore interface {
	Append(ctx context.Context, events ...core.ClientEvent) error
	EraseRowsOfDeletedIdentities(ctx context.Context) (int64, error)
	Prune(ctx context.Context, now time.Time) (int64, error)
}

type PostgresHealthReader interface {
	PostgresHealth(ctx context.Context) (core.PostgresHealth, error)
}

type OpenClientEventStore interface {
	Append(ctx context.Context, event core.OpenClientEvent) error
	Prune(ctx context.Context, now time.Time) (int64, error)
}

type RefusalStore interface {
	Add(ctx context.Context, deltas []core.RefusalDelta) error
	Prune(ctx context.Context, now time.Time) (int64, error)
}

type CoverageReader interface {
	Coverage(ctx context.Context, since, until time.Time) (core.CoverageReport, error)
}

type ClientEventPruner interface {
	Prune(ctx context.Context, now time.Time) (int64, error)
}

type ClientEventEraser interface {
	EraseRowsOfDeletedIdentities(ctx context.Context) (int64, error)
}

type CoverageEvents interface {
	ZeroResultTotal(ctx context.Context, since time.Time) (int, error)
	TopNoResultQueryHits(ctx context.Context, since time.Time) (hits int, found bool)
}

type SourceSessions interface {
	YouTubeSignedOutSince(ctx context.Context) (time.Time, bool)
}

type RequestLatencyReader interface {
	RequestLatency() core.RequestLatency
}

type LeaderReader interface {
	LeaderCounters() core.LeaderCounters
}

type JobHealthReader interface {
	Alertable() []string
	State(name string) core.JobState
}

type SnapshotReader interface {
	Snapshot() any
}

type DiscographyGroupBy string

const (
	GroupByArtist            DiscographyGroupBy = "artist"
	GroupByProvider          DiscographyGroupBy = "provider"
	GroupByContaminationBand DiscographyGroupBy = "contamination_band"
)

var ErrUnknownDiscographyGroupBy = errors.New("unknown discography grouping")

func ParseDiscographyGroupBy(raw string) (DiscographyGroupBy, error) {
	switch groupBy := DiscographyGroupBy(raw); groupBy {
	case GroupByArtist, GroupByProvider, GroupByContaminationBand:
		return groupBy, nil
	default:
		return "", fmt.Errorf("%w: %q", ErrUnknownDiscographyGroupBy, raw)
	}
}

type DiscographyCase struct {
	ArtistRef          string
	Releases           int
	SingleProvider     int
	SingleProviderNoID int
	ProviderCounts     map[string]int
	LastSeen           time.Time
}

type DiscographySuspectRate struct {
	Rate       float64
	LastSample time.Time
}

type DiscographyQualityReader interface {
	DiscographyQuality(ctx context.Context, since time.Time, groupBy DiscographyGroupBy, limit int) ([]DiscographyCase, error)
	SuspectRate(ctx context.Context, since time.Time) (DiscographySuspectRate, error)
}
