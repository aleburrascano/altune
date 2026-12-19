package core_test

import (
	"altune/api/download/internal/core"
	"testing"
)

func TestISRC_CanonicalDropsTheSpellingAndKeepsTheCode(t *testing.T) {
	if got := core.ISRC(" us-rc1-76-07839 ").Canonical(); got != "USRC17607839" {
		t.Errorf("Canonical = %q, want USRC17607839", got)
	}
}
