package learning_test

import (
	"altune/api/search"
	"altune/api/search/internal/core"
	"altune/api/search/internal/learning"
	"encoding/json"
	"strings"
	"testing"
)

func sourced(t *testing.T, kind core.ResultKind, title, artist string, sources ...string) search.SearchResult {
	t.Helper()
	links := make([]map[string]string, 0, len(sources))
	for _, s := range sources {
		provider, id, _ := strings.Cut(s, ":")
		links = append(links, map[string]string{"Provider": provider, "ExternalID": id})
	}
	raw, err := json.Marshal(map[string]any{"Title": title, "Subtitle": artist, "Sources": links})
	if err != nil {
		t.Fatal(err)
	}
	var r search.SearchResult
	if err := json.Unmarshal(raw, &r); err != nil {
		t.Fatal(err)
	}
	r.Kind = kind
	return r
}

func TestScoreRecords_FindsTheTapByItsSourceWhenTheMergeKeptAnotherTitle(t *testing.T) {
	track := search.ResultKindTrack
	tappedAnswer := sourced(t, track, "Halo (Remix)", "Beyoncé", "deezer:1")
	other := sourced(t, track, "Halo - Remix", "Beyoncé", "spotify:9")
	record := recordLine(t, "halo", tappedAnswer, []search.SearchResult{tappedAnswer}, []search.SearchResult{other})
	merged := learning.Ranker{Name: "merged", Rank: func(_ [][]search.SearchResult, _ string) []search.SearchResult {
		return []search.SearchResult{sourced(t, track, "Halo - Remix", "Beyoncé", "spotify:9", "deezer:1")}
	}}

	got, err := learning.ScoreRecords(strings.NewReader(record), merged, nil)
	if err != nil {
		t.Fatalf("ScoreRecords: %v", err)
	}
	if got.Scores[0].Found != 1 || got.Scores[0].AtOne != 1 {
		t.Errorf("score = %+v, want the tap found at #1 through its deezer source", got.Scores[0])
	}
}

func TestScoreRecords_DoesNotMatchAnotherResultWithTheSameTitleWhenTheSourceIsKnown(t *testing.T) {
	track := search.ResultKindTrack
	tappedAnswer := sourced(t, track, "Halo", "Beyoncé", "deezer:1")
	record := recordLine(t, "halo", tappedAnswer, []search.SearchResult{tappedAnswer})
	impostor := learning.Ranker{Name: "impostor", Rank: func(_ [][]search.SearchResult, _ string) []search.SearchResult {
		return []search.SearchResult{sourced(t, track, "Halo", "Beyoncé", "deezer:2")}
	}}

	got, err := learning.ScoreRecords(strings.NewReader(record), impostor, nil)
	if err != nil {
		t.Fatalf("ScoreRecords: %v", err)
	}
	if got.Scores[0].Found != 0 {
		t.Errorf("found = %d, want 0: a different source is a different result", got.Scores[0].Found)
	}
}
