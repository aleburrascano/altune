package contracttest_test

import (
	"altune/go-api/internal/overseer/internal/adapters/env"
	"altune/go-api/internal/overseer/internal/adapters/goapi"
	"altune/go-api/internal/overseer/internal/domain"
	"altune/go-api/internal/shared/clock"
	"strings"
	"testing"
)

func noEnv(string) string { return "" }

func TestEveryBucketGradesItsOwnSnapshot(t *testing.T) {
	graded := map[domain.Severity]bool{
		domain.SeverityOK:       true,
		domain.SeverityWarn:     true,
		domain.SeverityCritical: true,
	}
	for _, b := range realBuckets(t) {
		id := b.Meta().ID
		snap := b.Snapshot()
		if !graded[snap.Severity] {
			t.Errorf("bucket %q severity = %q, want one of ok/warn/critical", id, snap.Severity)
		}
		if strings.TrimSpace(snap.Headline) == "" {
			t.Errorf("bucket %q headline is empty; every bucket must name the one figure that matters for it", id)
		}
	}
}

func realBuckets(t *testing.T) []domain.Bucket {
	t.Helper()
	tokens := goapi.SelectTokenSource(t.Context(), noEnv, goapi.Clock{Now: clock.Now, NewTimer: clock.NewTimer}).Source
	return env.Buckets(t.Context(), &env.Config{}, noEnv, tokens, env.Clock{Now: clock.Now, NewTicker: clock.NewTicker, NewTimer: clock.NewTimer})
}
