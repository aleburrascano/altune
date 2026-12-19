package monitoring

import (
	"altune/api/platform/monitoring/internal/adapters/handler"
	"altune/api/platform/monitoring/internal/adapters/notifier"
	"altune/api/platform/monitoring/internal/adapters/persistence"
	"altune/api/platform/monitoring/internal/core"
	"altune/api/platform/monitoring/internal/ports"
	"altune/api/platform/monitoring/internal/shell"
	"altune/api/shared/clock"
	"context"
	"fmt"
	"net/http"
)

type (
	Condition                = core.Condition
	AlertSources             = shell.AlertSources
	AcquisitionJob           = ports.AcquisitionJob
	AcquisitionReader        = ports.AcquisitionReader
	AcquisitionTools         = ports.AcquisitionTools
	AlertNotifier            = ports.AlertNotifier
	ClientEventStore         = ports.ClientEventStore
	ServerEvent              = core.ServerEvent
	ServerEventRecorder      = shell.ServerRecorder
	ClientEventID            = core.ClientEventID
	EventPayload             = core.Payload
	OpenClientEventStore     = ports.OpenClientEventStore
	CoverageEvents           = ports.CoverageEvents
	RefusalCounter           = shell.RefusalCounter
	RefusalStore             = ports.RefusalStore
	DiscographyCase          = ports.DiscographyCase
	DiscographyGroupBy       = ports.DiscographyGroupBy
	DiscographyQualityReader = ports.DiscographyQualityReader
	DiscographySuspectRate   = ports.DiscographySuspectRate
	DownloadStatusReport     = ports.DownloadStatusReport
	DependencyHealth         = handler.DependencyHealth
	Deps                     = handler.Deps
	Handler                  = handler.Handler
	JobHealthReader          = ports.JobHealthReader
	JobState                 = core.JobState
	LatencyBucket            = core.LatencyBucket
	LeaderCounters           = core.LeaderCounters
	LeaderReader             = ports.LeaderReader
	LiveSources              = handler.LiveSources
	NotifierSettings         = notifier.Settings
	AlertMonitor             = shell.AlertMonitor
	EventFeed                = shell.EventFeed
	EventTap                 = shell.EventTap
	PostgresHealthReader     = ports.PostgresHealthReader
	Probes                   = shell.Probes
	RequestLatency           = core.RequestLatency
	RequestLatencyReader     = ports.RequestLatencyReader
	RouteFilter              = core.RouteFilter
	RouteLatency             = core.RouteLatency
	RouteOutcomeReader       = ports.RouteOutcomeReader
	WindowCounts             = core.WindowCounts
	SLOEvaluator             = shell.SLOEvaluator
	SnapshotReader           = ports.SnapshotReader
	SourceSessions           = ports.SourceSessions
	StatusClasses            = core.StatusClasses
)

const (
	DefaultProbeTimeout = shell.DefaultProbeTimeout
	SLOLiveInterval     = shell.SLOLiveInterval
)

var (
	AlertConditions                      = shell.AlertConditions
	CheckDependencies                    = shell.CheckDependencies
	EraseClientEventsOfDeletedIdentities = shell.EraseClientEventsOfDeletedIdentities
	OperatorGate                         = handler.OperatorGate
	NewAlertMonitor                      = shell.NewAlertMonitor
	NewEventFeed                         = shell.NewEventFeed
	NewEventTap                          = shell.NewEventTap
	NewHealthEndpoint                    = handler.NewEndpoint
	NewLiveMetrics                       = handler.NewLiveMetrics
	NewPostgresClientEventStore          = persistence.NewPostgresClientEventStore
	NewServerEventRecorder               = shell.NewServerRecorder
	NewPostgresOpenClientEventStore      = persistence.NewPostgresOpenClientEventStore
	PruneOpenClientEvents                = shell.PruneOpenClientEvents
	NewPostgresCoverageReader            = persistence.NewPostgresCoverageReader
	NewPostgresRefusalStore              = persistence.NewPostgresRefusalStore
	NewRefusalCounter                    = shell.NewRefusalCounter
	NewRefusalFlusher                    = shell.NewRefusalFlusher
	NewRefusalObserver                   = handler.NewRefusalObserver
	PruneTelemetryRefusals               = shell.PruneTelemetryRefusals
	NewPostgresHealthStore               = persistence.NewPostgresHealthStore
	NewPostgresSLOStore                  = persistence.NewPostgresSLOStore
	PruneClientEvents                    = shell.PruneClientEvents
)

func NewSLOEvaluator(store ports.SLOStore, routes ports.RouteOutcomeReader, now clock.Func) (*SLOEvaluator, error) {
	evaluator, err := shell.NewSLOEvaluator(shell.SLOEvalDeps{
		Store: store, Routes: routes, Clock: now, Specs: core.SLOSpecs(), Queries: core.SLOQueries(), Alerts: core.SLOAlerts(),
	})
	if err != nil {
		return nil, fmt.Errorf("slo evaluator: %w", err)
	}
	return evaluator, nil
}

func NewAlertNotifier(ctx context.Context, s NotifierSettings) AlertNotifier {
	return notifier.Select(ctx, s)
}

func New(d Deps) *Handler {
	return handler.NewObserveHandler(d)
}

func NewOpenEventRoutes(store OpenClientEventStore, now clock.Func) (http.Handler, error) {
	limits := core.DefaultOpenEventLimits
	recorder, err := shell.NewOpenRecorder(store, now, limits.DailyRows)
	if err != nil {
		return nil, fmt.Errorf("open client events: %w", err)
	}
	return handler.NewOpenEventHandler(recorder, limits, now).Routes(), nil
}

func NewClientEventRoutes(store ClientEventStore, sink handler.ClientEventSink, now clock.Func) (http.Handler, error) {
	recorder, err := shell.NewRecorder(store, now)
	if err != nil {
		return nil, fmt.Errorf("client events: %w", err)
	}
	return handler.NewClientEventHandler(recorder, sink, handler.DefaultClientEventLimit, now).Routes(), nil
}
