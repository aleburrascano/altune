package monitoringfromrequestmetrics

import (
	"altune/api/platform/monitoring"
	"altune/api/platform/requestmetrics"
	"context"
	"errors"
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

var errLeavesOutAStatusAndAReason = errors.New("a route filter leaves out a status and a reject reason, so which one judges a request bad cannot be told")

func badRequestsOf(f monitoring.RouteFilter) (requestmetrics.BadRequests, error) {
	switch {
	case f.NotStatus != 0 && f.NotRejectReason != "":
		return nil, fmt.Errorf("route outcomes %q leaving out status %d and reason %q: %w", f.Route, f.NotStatus, f.NotRejectReason, errLeavesOutAStatusAndAReason)
	case f.NotRejectReason != "":
		return requestmetrics.BadRejectReason(f.NotRejectReason), nil
	default:
		return requestmetrics.BadStatus(f.NotStatus), nil
	}
}

func (r routeOutcomes) RouteCounts(ctx context.Context, f monitoring.RouteFilter, since, until time.Time) (monitoring.WindowCounts, error) {
	bad, err := badRequestsOf(f)
	if err != nil {
		return monitoring.WindowCounts{}, err
	}
	counts, err := r.source.Counts(ctx, requestmetrics.OutcomeFilter{Row: requestmetrics.RowName(f.Route), Bad: bad, Since: since, Until: until})
	if err != nil {
		return monitoring.WindowCounts{}, fmt.Errorf("route outcomes %q: %w", f.Route, err)
	}
	return monitoring.WindowCounts{Good: counts.Good(), Total: counts.Total()}, nil
}
