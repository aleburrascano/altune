package domain_test

import (
	"altune/api/platform/monitoring/internal/domain"
	"testing"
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
