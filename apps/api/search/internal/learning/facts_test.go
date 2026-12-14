package learning_test

import (
	"altune/api/search"
	"altune/api/search/internal/adapters/capture"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/learning"
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

var byISRC = learning.Ranker{Name: "by isrc", Rank: func(groups [][]search.SearchResult, _ string) []search.SearchResult {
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

func factsRecord(t *testing.T, facts map[string]capture.Fact) string {
	t.Helper()
	track := search.ResultKindTrack
	a := sourced(t, track, "Halo", "Beyoncé", "deezer:1")
	b := sourced(t, track, "Single Ladies", "Beyoncé", "deezer:2")
	line, err := json.Marshal(search.ReplayRecord{
		Tap:       capture.Tap{QueryNorm: "halo", Title: b.Title, Subtitle: b.Subtitle, Signature: domain.ResultSignature(b)},
		Providers: [][]search.SearchResult{{a, b}},
		Facts:     facts,
	})
	if err != nil {
		t.Fatal(err)
	}
	return string(line) + "\n"
}

func TestScoreRecords_ScoresWithFactsNextToWithoutWhenTheCaptureHoldsFacts(t *testing.T) {
	in := factsRecord(t, map[string]capture.Fact{"deezer:2": {ISRC: "ISRC2"}})

	got, err := learning.ScoreRecords(strings.NewReader(in), byISRC, nil)
	if err != nil {
		t.Fatalf("ScoreRecords: %v", err)
	}
	if got.Scores[0].AtOne != 0 || got.WithFacts == nil || got.WithFacts.AtOne != 1 {
		t.Fatalf("no facts = %+v, with facts = %+v; want the fact to lift the tap to #1", got.Scores[0], got.WithFacts)
	}
	var out bytes.Buffer
	if err := learning.Report(&out, got); err != nil {
		t.Fatalf("Report: %v", err)
	}
	for _, want := range []string{"by isrc (no facts)", "by isrc (with facts)"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("report lacks %q:\n%s", want, out.String())
		}
	}
}

func TestScoreRecords_ScoresAnOldCaptureWithoutFactsExactlyAsBefore(t *testing.T) {
	got, err := learning.ScoreRecords(strings.NewReader(factsRecord(t, nil)), byISRC, nil)
	if err != nil {
		t.Fatalf("ScoreRecords: %v", err)
	}
	var out bytes.Buffer
	if err := learning.Report(&out, got); err != nil {
		t.Fatalf("Report: %v", err)
	}
	if got.WithFacts != nil || strings.Contains(out.String(), "facts") {
		t.Errorf("an old capture must print no facts row:\n%s", out.String())
	}
}

func TestScoreRecords_CountsTheDuplicatesWithAndWithoutFacts(t *testing.T) {
	const isrc = "USRC17607839"
	a := sourced(t, search.ResultKindTrack, "Halo", "Beyoncé", "deezer:1")
	b := sourced(t, search.ResultKindTrack, "Halo", "Beyoncé", "applemusic:1")
	b.ISRC = isrc
	line, err := json.Marshal(search.ReplayRecord{
		Tap:       capture.Tap{QueryNorm: "halo", Title: "Halo", Signature: "track|halo|beyonce"},
		Providers: [][]search.SearchResult{{a, b}},
		Facts:     map[string]capture.Fact{"deezer:1": {ISRC: isrc}},
	})
	if err != nil {
		t.Fatal(err)
	}

	got, err := learning.ScoreRecords(strings.NewReader(string(line)+"\n"), concat, nil)
	if err != nil {
		t.Fatalf("ScoreRecords: %v", err)
	}
	var report bytes.Buffer
	if err := learning.Report(&report, got); err != nil {
		t.Fatalf("Report: %v", err)
	}

	if got.Duplicates.InTop3 != 0 || got.DuplicatesWithFacts.InTop3 != 1 {
		t.Fatalf("duplicates without facts %+v, with facts %+v, want the filled ISRC to expose the pair", got.Duplicates, got.DuplicatesWithFacts)
	}
	for _, want := range []string{"as served (no facts), by ISRC or UPC", "as served (with facts), by ISRC or UPC"} {
		if !strings.Contains(report.String(), want) {
			t.Errorf("report lacks %q:\n%s", want, report.String())
		}
	}
}
