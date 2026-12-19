package core_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	"strings"
	"testing"
)

func answersForQuery() [][]core.SearchResult {
	return [][]core.SearchResult{
		{
			memory.TrackFrom(core.ProviderDeezer, "d1", "First Light", "Ada Artist"),
			memory.TrackFrom(core.ProviderDeezer, "d2", "Unrelated", "Someone"),
		},
		{memory.TrackFrom(core.ProviderSpotify, "s1", "First Light", "Ada Artist")},
	}
}

func TestRelevanceOf_KeepsOnlyItemsSharingAQueryWordAndScoresThemLikeTheScorer(t *testing.T) {
	groups := answersForQuery()

	rel := core.RelevanceOf("first light", groups)

	if _, ok := rel.Of(groups[0][1]); ok {
		t.Error("an item sharing no query word has a stored relevance, want it left out")
	}
	got, ok := rel.Of(groups[0][0])
	want := core.NewScorer("first light", []core.SearchResult{groups[0][0], groups[1][0]}).Score(groups[0][0])
	if !ok || got != want {
		t.Errorf("relevance = %v (stored %v), want the scorer's %v", got, ok, want)
	}
}

func TestRelevanceOf_HoldsNoQueryTextInItsKeys(t *testing.T) {
	rel := core.RelevanceOf("secretquery first", [][]core.SearchResult{{memory.TrackFrom(core.ProviderDeezer, "d1", "First Light", "Ada")}})

	for key := range rel {
		if strings.Contains(key, "secretquery") || strings.Contains(key, "first") {
			t.Errorf("key %q carries text of the query or the title", key)
		}
	}
}

func TestRelevance_AMergedItemTakesTheBestOfItsSources(t *testing.T) {
	rel := core.Relevance{"deezer|d1": 0.4, "spotify|s1": 0.9}
	merged := memory.NewResult(core.ResultKindTrack, "x",
		memory.WithSources([]core.ProviderLink{{Provider: core.ProviderDeezer, ExternalID: "d1"}, {Provider: core.ProviderSpotify, ExternalID: "s1"}}))

	got, ok := rel.Of(merged)

	if !ok || got != 0.9 {
		t.Errorf("relevance of the merged item = %v (%v), want the best, 0.9", got, ok)
	}
}

func TestGroupOf_IsTheSameForTheSameAnswersInAnyOrderAndDiffersForOthers(t *testing.T) {
	groups := answersForQuery()
	reversed := [][]core.SearchResult{groups[1], groups[0]}

	if core.GroupOf(groups) != core.GroupOf(reversed) {
		t.Error("the group depends on the order the providers answered in")
	}
	if core.GroupOf(groups) == core.GroupOf(groups[:1]) {
		t.Error("different answers share a group")
	}
	if strings.Contains(core.GroupOf(groups), "first") {
		t.Error("the group is not opaque")
	}
}
