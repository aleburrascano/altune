package monitoringtest

import (
	"altune/api/platform/monitoring/internal/adapters/handler"
	"altune/api/platform/monitoring/internal/adapters/notifier"
	"altune/api/platform/monitoring/internal/domain"
	"altune/api/platform/monitoring/internal/ports"
	"altune/api/platform/monitoring/internal/service"
)

type (
	Alert            = domain.Alert
	AlertStatus      = service.AlertStatus
	DepStatus        = handler.DepStatus
	DependencyDetail = handler.DependencyDetail
	LiveMetrics      = handler.LiveMetrics
	SilentNotifier   = notifier.SilentNotifier
)

const (
	DepDown                  = handler.DepDown
	DepNotConfigured         = handler.DepNotConfigured
	DepUp                    = handler.DepUp
	GroupByArtist            = ports.GroupByArtist
	GroupByContaminationBand = ports.GroupByContaminationBand
	GroupByProvider          = ports.GroupByProvider
	SeverityWatch            = domain.SeverityWatch
)

var MustNewEventTap = service.MustNewEventTap
