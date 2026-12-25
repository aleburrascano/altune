package monitoringfromrequestmetrics_test

import (
	"altune/api/app/internal/adapters/monitoringfromrequestmetrics"
	"altune/api/platform/monitoring"
	"altune/api/platform/requestmetrics"
	"altune/api/platform/requestmetrics/requestmetricstest"
	"context"
	"errors"
	"testing"
	"time"
)

type fakeOutcomes struct {
	counts requestmetrics.OutcomeCounts
	err    error
	asked  requestmetrics.OutcomeFilter
}

func (f *fakeOutcomes) Counts(_ context.Context, q requestmetrics.OutcomeFilter) (requestmetrics.OutcomeCounts, error) {
	f.asked = q
	return f.counts, f.err
}

func TestRouteOutcomes_GoodIsTheTotalLessTheRejectedAndTheFilterCrossesWhole(t *testing.T) {
	source := &fakeOutcomes{counts: requestmetricstest.Counts(t, 100, 4)}
	since := time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC)
	until := since.Add(time.Hour)

	got, err := monitoringfromrequestmetrics.NewRouteOutcomes(source).RouteCounts(t.Context(),
		monitoring.RouteFilter{Route: "any authenticated", NotRejectReason: "expired", NotStatus: 429}, since, until)

	if err != nil || got != (monitoring.WindowCounts{Good: 96, Total: 100}) {
		t.Fatalf("RouteCounts = %+v, %v, want 96 good of 100", got, err)
	}
	want := requestmetrics.OutcomeFilter{Row: "any authenticated", NotReason: "expired", NotStatus: 429, Since: since, Until: until}
	if source.asked != want {
		t.Errorf("asked = %+v, want %+v", source.asked, want)
	}
}

func TestRouteOutcomes_AFilterThatLeavesOutBothAStatusAndAReasonIsRefusedBeforeTheCount(t *testing.T) {
	source := &fakeOutcomes{counts: requestmetricstest.Counts(t, 100, 4)}
	since := time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC)

	_, err := monitoringfromrequestmetrics.NewRouteOutcomes(source).RouteCounts(t.Context(),
		monitoring.RouteFilter{Route: "any authenticated", NotRejectReason: "expired", NotStatus: 429}, since, since.Add(time.Hour))

	if err == nil || source.asked.Row != "" {
		t.Fatalf("RouteCounts leaving out status 429 and reason %q = %v, asked %+v; want an error and no count asked", "expired", err, source.asked)
	}
}

func TestRouteOutcomes_AFailedReadIsReturnedWrapped(t *testing.T) {
	boom := errors.New("database down")

	_, err := monitoringfromrequestmetrics.NewRouteOutcomes(&fakeOutcomes{err: boom}).RouteCounts(t.Context(), monitoring.RouteFilter{Route: "r"}, time.Time{}, time.Time{})

	if !errors.Is(err, boom) {
		t.Fatalf("error = %v, want the store's error", err)
	}
}
