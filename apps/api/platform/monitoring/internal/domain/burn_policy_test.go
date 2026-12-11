package domain_test

import (
	"altune/api/platform/monitoring/internal/domain"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

const burnConditionName = "budget-burning-fast"

func burnConditionDocument(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "..", "..", "spec", "slo", "_global.yaml"))
	if err != nil {
		t.Fatalf("read the SLO spec: %v", err)
	}
	var found []string
	for _, doc := range strings.Split(string(raw), "\n---\n") {
		if strings.Contains(doc, "kind: AlertCondition") {
			found = append(found, doc)
		}
	}
	if len(found) != 1 || !strings.Contains(found[0], "name: "+burnConditionName+"\n") {
		t.Fatalf("spec/slo/_global.yaml must hold exactly one AlertCondition, named %s, found %d; a second one needs its own policy in the evaluator", burnConditionName, len(found))
	}
	return found[0]
}

func specValue(t *testing.T, doc, pattern string) string {
	t.Helper()
	matches := regexp.MustCompile(pattern).FindAllStringSubmatch(doc, -1)
	if len(matches) != 1 {
		t.Fatalf("the %s condition has %d matches for %q, want exactly 1", burnConditionName, len(matches), pattern)
	}
	return matches[0][1]
}

func TestSpecBurnPolicy_EqualsTheAlertConditionInTheSLOSpec(t *testing.T) {
	doc := burnConditionDocument(t)
	if specValue(t, doc, `(?m)^\s+kind:\s*(burnrate)\s*$`) != "burnrate" || specValue(t, doc, `(?m)^\s+op:\s*(gte)\s*$`) != "gte" {
		t.Fatal("Burning compares with >= against a burn rate, so the spec's condition must say kind burnrate and op gte")
	}
	threshold, err := strconv.ParseFloat(specValue(t, doc, `(?m)^\s+threshold:\s*([0-9.]+)\s*$`), 64)
	if err != nil {
		t.Fatalf("threshold: %v", err)
	}
	long, err := time.ParseDuration(specValue(t, doc, `(?m)^\s+lookbackWindow:\s*(\S+)\s*$`))
	if err != nil {
		t.Fatalf("lookbackWindow: %v", err)
	}
	short, err := time.ParseDuration(specValue(t, doc, `(?m)^\s+alertAfter:\s*(\S+)\s*$`))
	if err != nil {
		t.Fatalf("alertAfter: %v", err)
	}
	minTotal, err := strconv.ParseUint(specValue(t, doc, `(?m)^\s+altune\.app/min-total:\s*"([0-9]+)"\s*$`), 10, 64)
	if err != nil {
		t.Fatalf("min-total: %v", err)
	}
	minBad, err := strconv.ParseUint(specValue(t, doc, `(?m)^\s+altune\.app/min-bad:\s*"([0-9]+)"\s*$`), 10, 64)
	if err != nil {
		t.Fatalf("min-bad: %v", err)
	}

	want := domain.BurnPolicy{Threshold: threshold, Long: long, Short: short, MinTotal: minTotal, MinBad: minBad}

	if got := domain.SpecBurnPolicy(); got != want {
		t.Errorf("SpecBurnPolicy() = %+v, but spec/slo/_global.yaml says %+v", got, want)
	}
}
