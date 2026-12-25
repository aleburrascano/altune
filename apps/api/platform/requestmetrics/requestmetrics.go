package requestmetrics

import (
	"altune/api/platform/requestmetrics/internal/adapters/persistence"
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/platform/requestmetrics/internal/shell"
	"altune/api/platform/requestmetrics/internal/wiring"
)

type (
	Module          = wiring.Module
	Deps            = wiring.Deps
	Snapshot        = shell.Snapshot
	Route           = core.Route
	RouteRequests   = shell.RouteRequests
	BucketCount     = shell.BucketCount
	StatusClasses   = shell.StatusClasses
	StoreHealth     = shell.StoreHealth
	StoreCallTimes  = shell.StoreCallTimes
	RowName         = core.RowName
	OutcomeFilter   = core.OutcomeFilter
	BadRequests     = core.BadRequests
	BadStatus       = core.BadStatus
	BadRejectReason = core.BadRejectReason
	OutcomeCounts   = core.OutcomeCounts
)

var NewDatabase = persistence.NewDatabase

var (
	ErrOutcomesNotWritten = core.ErrOutcomesNotWritten
	ErrOutcomesDropped    = core.ErrOutcomesDropped
)

func New(d Deps) *Module {
	return wiring.New(d)
}
