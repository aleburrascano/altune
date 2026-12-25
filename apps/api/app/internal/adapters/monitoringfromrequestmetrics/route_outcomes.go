package monitoringfromrequestmetrics

import (
	"altune/api/platform/monitoring"
	"altune/api/platform/requestmetrics"
	"context"
	"fmt"
	"time"
)

type OutcomeSource interface {
	Counts(ctx context.Context, f requestmetrics.OutcomeFilter) (requestmetrics.OutcomeCounts, error)
}

type routeOutcomes struct {
	source OutcomeSource
}

func NewRouteOutcomes(source OutcomeSource) monitoring.RouteOutcomeReader {
	return routeOutcomes{source: source}
}

func (r routeOutcomes) RouteCounts(ctx context.Context, f monitoring.RouteFilter, since, until time.Time) (monitoring.WindowCounts, error) {
	counts, err := r.source.Counts(ctx, requestmetrics.OutcomeFilter{
		Row: requestmetrics.RowName(f.Route), NotStatus: f.NotStatus, NotReason: f.NotRejectReason, Since: since, Until: until,
	})
	if err != nil {
		return monitoring.WindowCounts{}, fmt.Errorf("route outcomes %q: %w", f.Route, err)
	}
	return monitoring.WindowCounts{Good: counts.Good(), Total: counts.Total()}, nil
}
