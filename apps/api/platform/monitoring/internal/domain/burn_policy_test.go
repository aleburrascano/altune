package domain_test

import (
	"altune/api/platform/monitoring/internal/domain"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"
	"time"
)

func specValue(t *testing.T, text, pattern string) string {
	t.Helper()
	match := regexp.MustCompile(pattern).FindStringSubmatch(text)
	if match == nil {
		t.Fatalf("spec/slo/_global.yaml has nothing matching %q", pattern)
	}
	return match[1]
}

func TestSpecBurnPolicy_EqualsTheAlertConditionInTheSLOSpec(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "..", "..", "spec", "slo", "_global.yaml"))
	if err != nil {
		t.Fatalf("read the SLO spec: %v", err)
	}
	text := string(raw)
	threshold, err := strconv.ParseFloat(specValue(t, text, `(?m)^\s+threshold:\s*([0-9.]+)\s*$`), 64)
	if err != nil {
		t.Fatalf("threshold: %v", err)
	}
	long, err := time.ParseDuration(specValue(t, text, `(?m)^\s+lookbackWindow:\s*(\S+)\s*$`))
	if err != nil {
		t.Fatalf("lookbackWindow: %v", err)
	}
	short, err := time.ParseDuration(specValue(t, text, `(?m)^\s+alertAfter:\s*(\S+)\s*$`))
	if err != nil {
		t.Fatalf("alertAfter: %v", err)
	}
	minTotal, err := strconv.ParseUint(specValue(t, text, `(?m)^\s+altune\.app/min-total:\s*"([0-9]+)"\s*$`), 10, 64)
	if err != nil {
		t.Fatalf("min-total: %v", err)
	}
	minBad, err := strconv.ParseUint(specValue(t, text, `(?m)^\s+altune\.app/min-bad:\s*"([0-9]+)"\s*$`), 10, 64)
	if err != nil {
		t.Fatalf("min-bad: %v", err)
	}

	want := domain.BurnPolicy{Threshold: threshold, Long: long, Short: short, MinTotal: minTotal, MinBad: minBad}

	if got := domain.SpecBurnPolicy(); got != want {
		t.Errorf("SpecBurnPolicy() = %+v, but spec/slo/_global.yaml says %+v", got, want)
	}
}
