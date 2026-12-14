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

func tapLine(t *testing.T, query string, tapped search.SearchResult) string {
	t.Helper()
	line, err := json.Marshal(capture.Tap{QueryNorm: query, Title: tapped.Title, Subtitle: tapped.Subtitle, Signature: domain.ResultSignature(tapped)})
	if err != nil {
		t.Fatal(err)
	}
	return string(line) + "\n"
}

func TestScoreRecords_CountsWhereEachRankingPutsTheTappedResult(t *testing.T) {
	halo, single := track("Halo", "Beyoncé"), track("Single Ladies", "Beyoncé")
	record, err := json.Marshal(search.ReplayRecord{
		Tap:       capture.Tap{QueryNorm: "halo", Title: halo.Title, Subtitle: halo.Subtitle, Signature: domain.ResultSignature(halo)},
		Providers: [][]search.SearchResult{{single, halo}},
	})
	if err != nil {
		t.Fatal(err)
	}
	keep := learning.Ranker{Name: "keep", Rank: func(p [][]search.SearchResult, _ string) []search.SearchResult { return p[0] }}
	flip := learning.Ranker{Name: "flip", Rank: func(p [][]search.SearchResult, _ string) []search.SearchResult {
		return []search.SearchResult{p[0][1], p[0][0]}
	}}

	got, err := learning.ScoreRecords(bytes.NewReader(record), keep, []learning.Ranker{flip})
	if err != nil {
		t.Fatalf("ScoreRecords: %v", err)
	}
	if got.Scores[0].AtOne != 0 || got.Scores[0].MRR != 0.5 || got.Scores[1].AtOne != 1 || got.Scores[1].MRR != 1 {
		t.Errorf("scores = %+v, want keep at #2 (MRR 0.5) and flip at #1 (MRR 1)", got.Scores)
	}
	if len(got.Disagree) != 1 || got.Disagree[0].Positions[0] != 1 || got.Disagree[0].Positions[1] != 0 {
		t.Errorf("disagreements = %+v, want the one query with positions [1 0]", got.Disagree)
	}
}

func TestScoreRecords_RefusesALogLineInTheStreamAndNamesIt(t *testing.T) {
	halo := track("Halo", "Beyoncé")
	in := tapLine(t, "halo", halo) + `{"time":"2026-01-01T00:00:00Z","level":"INFO","msg":"discovery.search"}` + "\n"

	_, err := learning.ScoreRecords(strings.NewReader(in), concat, nil)

	if err == nil || !strings.Contains(err.Error(), "line 2") {
		t.Errorf("err = %v, want a refusal that names line 2", err)
	}
}

func TestScoreRecords_RefusesEmptyAndMalformedInput(t *testing.T) {
	for name, in := range map[string]string{"empty": "", "malformed": "{not json\n"} {
		if _, err := learning.ScoreRecords(strings.NewReader(in), concat, nil); err == nil {
			t.Errorf("%s input: ScoreRecords err = nil, want an error", name)
		}
	}
}
