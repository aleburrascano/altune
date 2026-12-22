package core_test

import (
	"altune/api/download/internal/core"
	"testing"
)

func TestSearchPass_OnlyAFallbackOnlyPassAsksForTheFallbackTierAlone(t *testing.T) {
	cases := map[core.SearchPass]core.SourceTier{
		core.PassAllTiers:        core.TierFirstThenFallback,
		core.PassFallbackSkipped: core.TierFirstThenFallback,
		core.PassFallbackOnly:    core.TierFallbackOnly,
	}
	for pass, want := range cases {
		if got := pass.Tier(); got != want {
			t.Errorf("SearchPass(%d).Tier() = %v, want %v", pass, got, want)
		}
	}
}

func TestSearchPass_AfterASearchFollowsTheSkippedFallbackUnlessThePassIsFallbackOnly(t *testing.T) {
	cases := []struct {
		name            string
		pass            core.SearchPass
		fallbackSkipped bool
		want            core.SearchPass
	}{
		{"all tiers, fallback skipped", core.PassAllTiers, true, core.PassFallbackSkipped},
		{"all tiers, fallback ran", core.PassAllTiers, false, core.PassAllTiers},
		{"fallback skipped before, fallback ran now", core.PassFallbackSkipped, false, core.PassAllTiers},
		{"fallback skipped before and now", core.PassFallbackSkipped, true, core.PassFallbackSkipped},
		{"fallback only stays fallback only when nothing was skipped", core.PassFallbackOnly, false, core.PassFallbackOnly},
		{"fallback only stays fallback only even when a skip is reported", core.PassFallbackOnly, true, core.PassFallbackOnly},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.pass.AfterSearch(tc.fallbackSkipped); got != tc.want {
				t.Errorf("AfterSearch(%v) = %v, want %v", tc.fallbackSkipped, got, tc.want)
			}
		})
	}
}

func TestPreferredISRC_TheTracksOwnISRCWinsAndTheResolvedOneFillsAGap(t *testing.T) {
	cases := []struct {
		name     string
		own      core.ISRC
		resolved core.ResolvedRecording
		want     core.ISRC
	}{
		{"only the resolver knows one", "", core.ResolvedRecording{ISRC: "CAA509814003"}, "CAA509814003"},
		{"the track's own beats the resolver's", "USWB19901214", core.ResolvedRecording{ISRC: "DEUM71724939"}, "USWB19901214"},
		{"the track's own with nothing resolved", "USWB19901214", core.ResolvedRecording{}, "USWB19901214"},
		{"neither knows one", "", core.ResolvedRecording{}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := core.PreferredISRC(tc.own, tc.resolved); got != tc.want {
				t.Errorf("PreferredISRC(%q, %q) = %q, want %q", tc.own, tc.resolved.ISRC, got, tc.want)
			}
		})
	}
}
