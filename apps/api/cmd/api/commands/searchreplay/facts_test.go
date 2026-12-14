package searchreplay_test

import (
	"altune/api/cmd/api/commands/searchreplay"
	"altune/api/search"
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

var byISRC = searchreplay.Ranker{Name: "by isrc", Rank: func(groups [][]search.SearchResult, _ string) []search.SearchResult {
	var out []search.SearchResult
	for _, g := range groups {
		for _, r := range g {
			if r.ISRC != "" {
				out = append([]search.SearchResult{r}, out...)
				continue
			}
			out = append(out, r)
		}
	}
	return out
}}

func factsRecord(t *testing.T, facts map[string]searchreplay.Fact) string {
	t.Helper()
	track := search.ResultKindTrack
	a := sourced(t, track, "Halo", "Beyoncé", "deezer:1")
	b := sourced(t, track, "Single Ladies", "Beyoncé", "deezer:2")
	line, err := json.Marshal(searchreplay.Record{
		Tap:       searchreplay.Tap{QueryNorm: "halo", Title: b.Title, Subtitle: b.Subtitle, Signature: search.ResultSignature(b)},
		Providers: [][]search.SearchResult{{a, b}},
		Facts:     facts,
	})
	if err != nil {
		t.Fatal(err)
	}
	return string(line) + "\n"
}

func TestScoreRecords_ScoresWithFactsNextToWithoutWhenTheCaptureHoldsFacts(t *testing.T) {
	in := factsRecord(t, map[string]searchreplay.Fact{"deezer:2": {ISRC: "ISRC2"}})

	got, err := searchreplay.ScoreRecords(strings.NewReader(in), byISRC, nil)
	if err != nil {
		t.Fatalf("ScoreRecords: %v", err)
	}
	if got.Scores[0].AtOne != 0 || got.WithFacts == nil || got.WithFacts.AtOne != 1 {
		t.Fatalf("no facts = %+v, with facts = %+v; want the fact to lift the tap to #1", got.Scores[0], got.WithFacts)
	}
	var out bytes.Buffer
	if err := searchreplay.Report(&out, got); err != nil {
		t.Fatalf("Report: %v", err)
	}
	for _, want := range []string{"by isrc (no facts)", "by isrc (with facts)"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("report lacks %q:\n%s", want, out.String())
		}
	}
}

func TestScoreRecords_ScoresAnOldCaptureWithoutFactsExactlyAsBefore(t *testing.T) {
	got, err := searchreplay.ScoreRecords(strings.NewReader(factsRecord(t, nil)), byISRC, nil)
	if err != nil {
		t.Fatalf("ScoreRecords: %v", err)
	}
	var out bytes.Buffer
	if err := searchreplay.Report(&out, got); err != nil {
		t.Fatalf("Report: %v", err)
	}
	if got.WithFacts != nil || strings.Contains(out.String(), "facts") {
		t.Errorf("an old capture must print no facts row:\n%s", out.String())
	}
}
