package monitoring

import (
	"altune/api/platform/monitoring/internal/adapters/handler"
	"altune/api/platform/monitoring/internal/adapters/notifier"
	"altune/api/platform/monitoring/internal/adapters/persistence"
	"altune/api/platform/monitoring/internal/domain"
	"altune/api/platform/monitoring/internal/ports"
	"altune/api/platform/monitoring/internal/service"
	"altune/api/shared/clock"
	"context"
	"fmt"
	"net/http"
)

type (
	Condition                = domain.Condition
	AlertSources             = service.AlertSources
	AcquisitionJob           = ports.AcquisitionJob
	AcquisitionReader        = ports.AcquisitionReader
	AcquisitionTools         = ports.AcquisitionTools
	AlertNotifier            = ports.AlertNotifier
	ClientEventStore         = ports.ClientEventStore
	ServerEvent              = domain.ServerEvent
	ServerEventRecorder      = service.ServerRecorder
	ClientEventID            = domain.ClientEventID
	EventPayload             = domain.Payload
	OpenClientEventStore     = ports.OpenClientEventStore
	CoverageEvents           = ports.CoverageEvents
	RefusalCounter           = service.RefusalCounter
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
	JobState                 = domain.JobState
	LatencyBucket            = domain.LatencyBucket
	LeaderCounters           = domain.LeaderCounters
	LeaderReader             = ports.LeaderReader
	LiveSources              = handler.LiveSources
	NotifierSettings         = notifier.Settings
	AlertMonitor             = service.AlertMonitor
	EvalMeter                = service.EvalMeter
	EvalMeterQueryResult     = service.EvalMeterQueryResult
	EvalMeterResult          = service.EvalMeterResult
	EvalMeterRunner          = service.EvalMeterRunner
	EventFeed                = service.EventFeed
	EventTap                 = service.EventTap
	PostgresHealthReader     = ports.PostgresHealthReader
	Probes                   = service.Probes
	RequestLatency           = domain.RequestLatency
	RequestLatencyReader     = ports.RequestLatencyReader
	RouteFilter              = domain.RouteFilter
	RouteLatency             = domain.RouteLatency
	RouteOutcomeReader       = ports.RouteOutcomeReader
	WindowCounts             = domain.WindowCounts
	SLOEvaluator             = service.SLOEvaluator
	SLOReportReader          = ports.SLOReportReader
	SnapshotReader           = ports.SnapshotReader
	SourceSessions           = ports.SourceSessions
	StatusClasses            = domain.StatusClasses
)

const (
	DefaultProbeTimeout = service.DefaultProbeTimeout
	EvalMeterInterval   = service.EvalMeterInterval
	SLOLiveInterval     = service.SLOLiveInterval
)

var (
	AlertConditions                      = service.AlertConditions
	CheckDependencies                    = service.CheckDependencies
	EraseClientEventsOfDeletedIdentities = service.EraseClientEventsOfDeletedIdentities
	OperatorGate                         = handler.OperatorGate
	NewAlertMonitor                      = service.NewAlertMonitor
	NewEvalMeter                         = service.NewEvalMeter
	NewEventFeed                         = service.NewEventFeed
	NewEventTap                          = service.NewEventTap
	NewHealthEndpoint                    = handler.NewEndpoint
	NewLiveMetrics                       = handler.NewLiveMetrics
	NewPostgresClientEventStore          = persistence.NewPostgresClientEventStore
	NewServerEventRecorder               = service.NewServerRecorder
	NewPostgresOpenClientEventStore      = persistence.NewPostgresOpenClientEventStore
	PruneOpenClientEvents                = service.PruneOpenClientEvents
	NewPostgresCoverageReader            = persistence.NewPostgresCoverageReader
	NewPostgresRefusalStore              = persistence.NewPostgresRefusalStore
	NewRefusalCounter                    = service.NewRefusalCounter
	NewRefusalFlusher                    = service.NewRefusalFlusher
	NewRefusalObserver                   = handler.NewRefusalObserver
	PruneTelemetryRefusals               = service.PruneTelemetryRefusals
	NewPostgresHealthStore               = persistence.NewPostgresHealthStore
	NewPostgresSLOStore                  = persistence.NewPostgresSLOStore
	PruneClientEvents                    = service.PruneClientEvents
)

func NewSLOEvaluator(store ports.SLOStore, routes ports.RouteOutcomeReader, now clock.Func) (*SLOEvaluator, error) {
	evaluator, err := service.NewSLOEvaluator(service.SLOEvalDeps{
		Store: store, Routes: routes, Clock: now, Specs: domain.SLOSpecs(), Queries: domain.SLOQueries(), Alerts: domain.SLOAlerts(),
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
	limits := domain.DefaultOpenEventLimits
	recorder, err := service.NewOpenRecorder(store, now, limits.DailyRows)
	if err != nil {
		return nil, fmt.Errorf("open client events: %w", err)
	}
	return handler.NewOpenEventHandler(recorder, limits, now).Routes(), nil
}

func NewClientEventRoutes(store ClientEventStore, sink handler.ClientEventSink, now clock.Func) (http.Handler, error) {
	recorder, err := service.NewRecorder(store, now)
	if err != nil {
		return nil, fmt.Errorf("client events: %w", err)
	}
	return handler.NewClientEventHandler(recorder, sink, handler.DefaultClientEventLimit, now).Routes(), nil
}
