package domain_test

import (
	"altune/api/platform/monitoring/internal/domain"
	"errors"
	"testing"
	"time"
)

func TestGeneratedSLOsEachNameAKnownQueryAndAlertPolicy(t *testing.T) {
	queries := make(map[domain.SLOQueryID]bool)
	for _, q := range domain.SLOQueries() {
		if queries[q.ID] {
			t.Errorf("query %s is generated twice", q.ID)
		}
		queries[q.ID] = true
	}
	policies := make(map[string]bool)
	for _, alert := range domain.SLOAlerts() {
		policies[alert.Name] = true
		if alert.Threshold <= 0 || alert.LongSeconds <= alert.ShortSeconds || alert.MinTotal <= 0 || alert.MinBad <= 0 {
			t.Errorf("alert policy %s has an unusable window or floor: %+v", alert.Name, alert)
		}
	}
	specs := domain.SLOSpecs()
	if len(specs) == 0 {
		t.Fatal("no SLO is generated")
	}
	for _, spec := range specs {
		if spec.Query != "" && !queries[spec.Query] {
			t.Errorf("%s reads query %s, which is not generated", spec.Name, spec.Query)
		}
		if spec.Policy != "" && !policies[spec.Policy] {
			t.Errorf("%s names alert policy %s, which is not generated", spec.Name, spec.Policy)
		}
	}
}

func TestGeneratedHeadlineSLOsEachHaveAnAlertPolicy(t *testing.T) {
	for _, spec := range domain.SLOSpecs() {
		if domain.IsHeadline(spec) && spec.Policy == "" {
			t.Errorf("headline SLO %s has no alert policy", spec.Name)
		}
	}
}

func TestPolicyOf_ReadsThresholdWindowsAndFloorsFromTheGeneratedAlert(t *testing.T) {
	got := domain.PolicyOf(domain.SLOAlertSpec{Name: "x", Threshold: 14.4, LongSeconds: 3600, ShortSeconds: 300, MinTotal: 20, MinBad: 3})
	want := domain.BurnPolicy{Threshold: 14.4, Long: time.Hour, Short: 5 * time.Minute, MinTotal: 20, MinBad: 3}
	if got != want {
		t.Errorf("PolicyOf = %+v, want %+v", got, want)
	}
	if policy := domain.BurnPolicies(domain.SLOAlerts())["default"]; policy.Threshold != 14.4 {
		t.Errorf("the default generated policy threshold = %v, want 14.4 from spec/slo/_global.yaml", policy.Threshold)
	}
}

func TestPolicyFor_RefusesAnUnknownPolicy(t *testing.T) {
	_, err := domain.PolicyFor(domain.BurnPolicies(nil), domain.SLOSpec{Name: "a", Policy: "nope"})
	if !errors.Is(err, domain.ErrUnknownBurnPolicy) {
		t.Fatalf("error = %v, want ErrUnknownBurnPolicy", err)
	}
}

func TestSLOSpec_OnlyAMeasurableSLOWithLiveEventsIsEvaluable(t *testing.T) {
	ok := domain.SLOSpec{Shape: "timed", Query: "q1", Column: "good_0"}
	cases := map[string]domain.SLOSpec{
		"route":   {Shape: domain.SLOShapeRoute, Query: "q1", Column: "good_0"},
		"no sql":  {Shape: "timed"},
		"pending": {Shape: "timed", Query: "q1", Column: "good_0", Pending: []string{"e"}},
	}
	if !domain.IsEvaluable(ok) {
		t.Error("a timed SLO with a query and live events is not evaluable")
	}
	for name, spec := range cases {
		if domain.IsEvaluable(spec) {
			t.Errorf("%s SLO is evaluable", name)
		}
	}
}

func TestJudgeLag_IsTheQueryGraceInMilliseconds(t *testing.T) {
	if got := domain.JudgeLag(domain.SLOQuery{GraceMillis: 35000}); got != 35*time.Second {
		t.Errorf("JudgeLag = %v, want 35s", got)
	}
}

func TestAttainmentAndBudget_AreAbsentWithoutEventsAndNegativeWhenOverspent(t *testing.T) {
	if _, ok := domain.Attainment(domain.WindowCounts{}); ok {
		t.Error("attainment reported for no events")
	}
	if _, ok := domain.BudgetRemaining(domain.WindowCounts{}, 0.99); ok {
		t.Error("budget reported for no events")
	}
	if got, _ := domain.Attainment(domain.WindowCounts{Good: 98, Total: 100}); got != 0.98 {
		t.Errorf("attainment = %v, want 0.98", got)
	}
	if got, _ := domain.BudgetRemaining(domain.WindowCounts{Good: 98, Total: 100}, 0.99); got > -0.99 || got < -1.01 {
		t.Errorf("budget remaining = %v, want -1 (twice the allowed bad events)", got)
	}
}

func TestNotEvaluatingReport_ListsEverySLOAndKeepsPendingEventsVisible(t *testing.T) {
	report := domain.NotEvaluatingReport([]domain.SLOSpec{{Name: "a"}, {Name: "b", Pending: []string{"e"}}})
	if report.Evaluating || len(report.Statuses) != 2 {
		t.Fatalf("report = %+v", report)
	}
	if report.Statuses[0].State != domain.SLOStateNotEvaluating || report.Statuses[1].State != domain.SLOStatePendingEvents {
		t.Errorf("states = %v, %v", report.Statuses[0].State, report.Statuses[1].State)
	}
}

func TestAnSLOHeldByItsSpecReportsPendingEventsEvenWhenItsEventsAreLive(t *testing.T) {
	held := map[string]bool{
		"offline-open-1s":                  true,
		"offline-durable-ready-is-real":    true,
		"offline-durable-survives-updates": true,
		"offline-storage-shown-true":       true,
	}
	for _, spec := range domain.SLOSpecs() {
		if held[spec.Name] && !domain.HasPendingEvents(spec) {
			t.Errorf("%s is held in spec/slo but reports no pending events", spec.Name)
		}
		delete(held, spec.Name)
	}
	for name := range held {
		t.Errorf("%s is not a generated SLO", name)
	}
}
