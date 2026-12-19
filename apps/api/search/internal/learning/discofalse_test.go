package learning_test

import (
	"altune/api/search"
	"altune/api/search/internal/adapters/capture"
	"altune/api/search/internal/core"
	"altune/api/search/internal/learning"
	"strings"
	"testing"
)

func foldEverything(t *testing.T) core.Matcher {
	t.Helper()
	n := len(core.PairFeatureNames())
	ones := make([]float64, n)
	for i := range ones {
		ones[i] = 1
	}
	m, err := core.NewMatcher(core.MatcherParams{
		Features: core.PairFeatureNames(), Weights: make([]float64, n), Means: make([]float64, n), Scales: ones, Bias: 10, Cutoff: 0.5,
	})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestScore_CountsAMergedReleaseThatHoldsTwoUPCsOfOneProviderAsAFalseMerge(t *testing.T) {
	in := pageLine(t,
		capture.Listing{Provider: "deezer", Releases: []search.SearchResult{
			album(t, "Night Songs", "111", "deezer", "d1"),
			album(t, "Night Songs Deluxe", "222", "deezer", "d2"),
		}},
		capture.Listing{Provider: "spotify", Releases: []search.SearchResult{album(t, "Night Songs", "333", "spotify", "s1")}},
	)

	folding, err := learning.ScoreDiscography(strings.NewReader(in), foldEverything(t))
	if err != nil {
		t.Fatalf("Score: %v", err)
	}
	apart, err := learning.ScoreDiscography(strings.NewReader(in), core.Matcher{})
	if err != nil {
		t.Fatalf("Score: %v", err)
	}

	if folding.FalseMerges != 1 || folding.FalseMergePages != 1 {
		t.Errorf("a model that folds everything: false merges = %d in %d pages, want 1 in 1", folding.FalseMerges, folding.FalseMergePages)
	}
	if apart.FalseMerges != 0 {
		t.Errorf("no model: false merges = %d, want 0 (nothing folded)", apart.FalseMerges)
	}
}

func TestScore_TwoProvidersListingOneReleaseUnderDifferentUPCsIsNoFalseMerge(t *testing.T) {
	in := pageLine(t,
		capture.Listing{Provider: "deezer", Releases: []search.SearchResult{album(t, "Night Songs", "111", "deezer", "d1")}},
		capture.Listing{Provider: "spotify", Releases: []search.SearchResult{album(t, "Night Songs", "333", "spotify", "s1")}},
	)

	got, err := learning.ScoreDiscography(strings.NewReader(in), foldEverything(t))
	if err != nil {
		t.Fatalf("Score: %v", err)
	}

	if got.Releases != 1 || got.FalseMerges != 0 {
		t.Errorf("releases = %d, false merges = %d, want one release and no false merge", got.Releases, got.FalseMerges)
	}
}
