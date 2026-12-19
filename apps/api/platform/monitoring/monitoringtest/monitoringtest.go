package monitoringtest

import (
	"altune/api/platform/monitoring/internal/adapters/handler"
	"altune/api/platform/monitoring/internal/adapters/notifier"
	"altune/api/platform/monitoring/internal/core"
	"altune/api/platform/monitoring/internal/ports"
	"altune/api/platform/monitoring/internal/shell"
)

type (
	Alert            = core.Alert
	AlertStatus      = shell.AlertStatus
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
	SeverityWatch            = core.SeverityWatch
)

var MustNewEventTap = shell.MustNewEventTap
