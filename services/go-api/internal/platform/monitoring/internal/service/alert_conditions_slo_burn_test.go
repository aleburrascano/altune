package service_test

import (
	"altune/go-api/internal/platform/monitoring/internal/domain"
	"altune/go-api/internal/shared/clock/clocktest"
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

type windowedSLI struct {
	long  domain.ClientSLICounts
	short domain.ClientSLICounts
	err   error
}

func (w *windowedSLI) ClientSLI(_ context.Context, since, until time.Time) (domain.ClientSLICounts, error) {
	if w.err != nil {
		return domain.ClientSLICounts{}, w.err
	}
	if until.Sub(since) == domain.FastBurnLongWindow {
		return w.long, nil
	}
	return w.short, nil
}

func playCounts(total, bad uint64) domain.ClientSLICounts {
	return domain.ClientSLICounts{PlayAttempt: total, PlayOK: total - bad}
}

func playBurnCondition(t *testing.T, sli *windowedSLI) domain.Condition {
	t.Helper()
	s := sources()
	s.ClientSLI = sli
	return condition(t, s, domain.PlayAvailabilitySLO.AlertKey())
}

func TestFastBurn_ThresholdIsTwoPercentOfTheBudgetInAnHourAndNeverBeyondATotalOutage(t *testing.T) {
	cases := []struct {
		target float64
		want   float64
	}{
		{0.999, 13.44},
		{0.995, 13.44},
		{0.95, 13.44},
		{0.9, 10},
	}
	for _, tc := range cases {
		got := domain.FastBurnThreshold(tc.target)
		if got < tc.want-1e-6 || got > tc.want+1e-6 {
			t.Errorf("threshold at target %v = %v, want %v", tc.target, got, tc.want)
		}
	}
	if domain.FastBurnShortWindow != 5*time.Minute || domain.FastBurnLongWindow != time.Hour {
		t.Errorf("windows = %v and %v, want 1h and 5m", domain.FastBurnLongWindow, domain.FastBurnShortWindow)
	}
}

func TestFastBurn_FiresAtTheThresholdAndNotBelowIt(t *testing.T) {
	cases := []struct {
		name      string
		long      domain.ClientSLICounts
		short     domain.ClientSLICounts
		wantFires bool
	}{
		{"both windows exactly at 13.44x of a 95% target (67.2% bad)", playCounts(1000, 672), playCounts(1000, 672), true},
		{"both windows just below", playCounts(1000, 671), playCounts(1000, 671), false},
		{"long above, short recovered", playCounts(1000, 900), playCounts(100, 10), false},
		{"short above, long below", playCounts(1000, 300), playCounts(100, 100), false},
		{"total outage", playCounts(500, 500), playCounts(50, 50), true},
		{"healthy", playCounts(1000, 10), playCounts(100, 1), false},
		{"too few attempts in the long window", playCounts(19, 19), playCounts(19, 19), false},
		{"no attempts", domain.ClientSLICounts{}, domain.ClientSLICounts{}, false},
		{"no attempts in the short window", playCounts(1000, 1000), domain.ClientSLICounts{}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cond := playBurnCondition(t, &windowedSLI{long: tc.long, short: tc.short})

			alert := cond.Eval(context.Background())

			if (alert != nil) != tc.wantFires {
				t.Fatalf("alert = %+v, want fires=%v", alert, tc.wantFires)
			}
			if alert != nil && alert.Severity != domain.SeverityWatch {
				t.Errorf("severity = %v, want the signal severity the other paging conditions use", alert.Severity)
			}
		})
	}
}

func TestFastBurn_MessageSaysWhichJourneyBurnsHowFastAndAgainstWhichThreshold(t *testing.T) {
	cond := playBurnCondition(t, &windowedSLI{long: playCounts(1000, 800), short: playCounts(100, 90)})

	alert := cond.Eval(context.Background())

	if alert == nil {
		t.Fatal("did not fire")
	}
	for _, want := range []string{"play a song", "16.0x over 1h0m0s", "800 of 1000", "18.0x over 5m0s", "13.4x", "95.0%"} {
		if !strings.Contains(alert.Message, want) {
			t.Errorf("message = %q, want it to contain %q", alert.Message, want)
		}
	}
}

func TestFastBurn_SignInUsesSuccessesOverSuccessesPlusFailures(t *testing.T) {
	s := sources()
	s.ClientSLI = &windowedSLI{
		long:  domain.ClientSLICounts{SignInOK: 10, AuthFailed: 90},
		short: domain.ClientSLICounts{SignInOK: 1, AuthFailed: 9},
	}

	alert := condition(t, s, domain.SignInAvailabilitySLO.AlertKey()).Eval(context.Background())

	if alert == nil || !strings.Contains(alert.Message, "90 of 100") {
		t.Fatalf("alert = %+v, want a sign-in burn over 90 of 100", alert)
	}
}

func TestFastBurn_AReadFailureKeepsTheAlertThatWasFiringAndStaysQuietOtherwise(t *testing.T) {
	sli := &windowedSLI{long: playCounts(1000, 1000), short: playCounts(100, 100)}
	cond := playBurnCondition(t, sli)
	sli.err = errors.New("db down")
	if cond.Eval(context.Background()) != nil {
		t.Fatal("fired on a failed read with nothing firing before")
	}

	sli.err = nil
	if cond.Eval(context.Background()) == nil {
		t.Fatal("did not fire on a total outage")
	}
	sli.err = errors.New("db down")
	if cond.Eval(context.Background()) == nil {
		t.Error("a failed read cleared a firing alert, so the recovery would page again")
	}

	sli.err = nil
	sli.long, sli.short = playCounts(1000, 0), playCounts(100, 0)
	if cond.Eval(context.Background()) != nil {
		t.Error("still firing after the burn stopped")
	}
}

func TestFastBurn_ClientConditionsAreAbsentWithoutAClientSLIReader(t *testing.T) {
	byKey := conditionsByKey(sources())

	if _, ok := byKey[domain.PlayAvailabilitySLO.AlertKey()]; ok {
		t.Error("a play burn condition exists with no client SLI reader")
	}
	if _, ok := byKey[domain.SearchAvailabilitySLO.AlertKey()]; !ok {
		t.Error("the search burn condition is missing")
	}
}

func searchBurnCondition(t *testing.T, tr *traffic, clk *clocktest.Manual) domain.Condition {
	t.Helper()
	s := sources()
	s.Clock = clk.Func()
	s.Requests = fakeRequests{latency: tr.snapshot}
	return condition(t, s, domain.SearchAvailabilitySLO.AlertKey())
}

func TestFastBurn_SearchBurnsFromTheRequestCountersOverBothWindows(t *testing.T) {
	const searchRoute = "/v1/discovery/search"
	tr := &traffic{}
	clk := clocktest.NewManual(testNow)
	cond := searchBurnCondition(t, tr, clk)
	cond.Eval(context.Background())

	for range 11 {
		clk.Advance(5 * time.Minute)
		tr.serve(searchRoute, 100, 0)
		if a := cond.Eval(context.Background()); a != nil {
			t.Fatalf("fired during healthy traffic: %+v", a)
		}
	}

	clk.Advance(5 * time.Minute)
	tr.serve(searchRoute, 50, 50)
	if a := cond.Eval(context.Background()); a != nil {
		t.Fatalf("fired when only the short window was burning (50 of 1200 bad in the hour): %+v", a)
	}

	for range 6 {
		clk.Advance(5 * time.Minute)
		tr.serve(searchRoute, 0, 100)
	}
	alert := cond.Eval(context.Background())

	if alert == nil || !strings.Contains(alert.Message, "find music") {
		t.Fatalf("alert = %+v, want a find music burn once the outage fills the long window", alert)
	}
}

func TestFastBurn_SearchIgnoresOtherRoutesAndClientErrors(t *testing.T) {
	tr := &traffic{}
	clk := clocktest.NewManual(testNow)
	cond := searchBurnCondition(t, tr, clk)
	cond.Eval(context.Background())

	clk.Advance(time.Minute)
	tr.serve("/v1/tracks/{id}", 0, 500)
	tr.routes["/v1/discovery/search"] = domain.RouteLatency{Count: 300, Status: domain.StatusClasses{Count2xx: 100, Count4xx: 200}}

	if a := cond.Eval(context.Background()); a != nil {
		t.Fatalf("fired for other routes' 5xx or for 4xx on search: %+v", a)
	}
}
