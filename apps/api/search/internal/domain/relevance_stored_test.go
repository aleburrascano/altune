package domain_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/domain"
	"strings"
	"testing"
)

func answersForQuery() [][]domain.SearchResult {
	return [][]domain.SearchResult{
		{
			memory.TrackFrom(domain.ProviderDeezer, "d1", "First Light", "Ada Artist"),
			memory.TrackFrom(domain.ProviderDeezer, "d2", "Unrelated", "Someone"),
		},
		{memory.TrackFrom(domain.ProviderSpotify, "s1", "First Light", "Ada Artist")},
	}
}

func TestRelevanceOf_KeepsOnlyItemsSharingAQueryWordAndScoresThemLikeTheScorer(t *testing.T) {
	groups := answersForQuery()

	rel := domain.RelevanceOf("first light", groups)

	if _, ok := rel.Of(groups[0][1]); ok {
		t.Error("an item sharing no query word has a stored relevance, want it left out")
	}
	got, ok := rel.Of(groups[0][0])
	want := domain.NewScorer("first light", []domain.SearchResult{groups[0][0], groups[1][0]}).Score(groups[0][0])
	if !ok || got != want {
		t.Errorf("relevance = %v (stored %v), want the scorer's %v", got, ok, want)
	}
}

func TestRelevanceOf_HoldsNoQueryTextInItsKeys(t *testing.T) {
	rel := domain.RelevanceOf("secretquery first", [][]domain.SearchResult{{memory.TrackFrom(domain.ProviderDeezer, "d1", "First Light", "Ada")}})

	for key := range rel {
		if strings.Contains(key, "secretquery") || strings.Contains(key, "first") {
			t.Errorf("key %q carries text of the query or the title", key)
		}
	}
}

func TestRelevance_AMergedItemTakesTheBestOfItsSources(t *testing.T) {
	rel := domain.Relevance{"deezer|d1": 0.4, "spotify|s1": 0.9}
	merged := memory.NewResult(domain.ResultKindTrack, "x",
		memory.WithSources([]domain.ProviderLink{{Provider: domain.ProviderDeezer, ExternalID: "d1"}, {Provider: domain.ProviderSpotify, ExternalID: "s1"}}))

	got, ok := rel.Of(merged)

	if !ok || got != 0.9 {
		t.Errorf("relevance of the merged item = %v (%v), want the best, 0.9", got, ok)
	}
}

func TestGroupOf_IsTheSameForTheSameAnswersInAnyOrderAndDiffersForOthers(t *testing.T) {
	groups := answersForQuery()
	reversed := [][]domain.SearchResult{groups[1], groups[0]}

	if domain.GroupOf(groups) != domain.GroupOf(reversed) {
		t.Error("the group depends on the order the providers answered in")
	}
	if domain.GroupOf(groups) == domain.GroupOf(groups[:1]) {
		t.Error("different answers share a group")
	}
	if strings.Contains(domain.GroupOf(groups), "first") {
		t.Error("the group is not opaque")
	}
}
