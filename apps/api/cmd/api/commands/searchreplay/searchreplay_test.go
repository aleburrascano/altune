package searchreplay_test

import (
	"altune/api/cmd/api/commands/searchreplay"
	"altune/api/search"
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

type fixedAnswers [][]search.SearchResult

func (f fixedAnswers) ProviderAnswers(context.Context, *search.SearchQuery) [][]search.SearchResult {
	return f
}

func track(title, artist string) search.SearchResult {
	return search.SearchResult{Kind: search.ResultKindTrack, Title: title, Subtitle: artist}
}

func tapLine(t *testing.T, query string, tapped search.SearchResult) string {
	t.Helper()
	line, err := json.Marshal(searchreplay.Tap{QueryNorm: query, Title: tapped.Title, Subtitle: tapped.Subtitle, Signature: search.ResultSignature(tapped)})
	if err != nil {
		t.Fatal(err)
	}
	return string(line) + "\n"
}

func TestCapture_WritesEachTapWithTheProvidersAnswersAndPacesBetweenQueries(t *testing.T) {
	answers := fixedAnswers{{track("Halo", "Beyoncé")}}
	var slept []time.Duration
	pacing := searchreplay.Pacing{Gap: time.Second, Sleep: func(_ context.Context, d time.Duration) error {
		slept = append(slept, d)
		return nil
	}}
	in := tapLine(t, "halo", track("Halo", "Beyoncé")) + tapLine(t, "beyonce", track("Halo", "Beyoncé"))
	var out bytes.Buffer

	n, err := searchreplay.Capture(t.Context(), answers, pacing, strings.NewReader(in), &out)

	if err != nil || n != 2 {
		t.Fatalf("Capture = %d, %v; want 2 captured", n, err)
	}
	if len(slept) != 1 {
		t.Errorf("paced %d times, want once between the two queries", len(slept))
	}
	if got := strings.Count(out.String(), `"providers":[[`); got != 2 {
		t.Errorf("records with provider answers = %d, want 2:\n%s", got, out.String())
	}
}

func TestScoreRecords_CountsWhereEachRankingPutsTheTappedResult(t *testing.T) {
	halo, single := track("Halo", "Beyoncé"), track("Single Ladies", "Beyoncé")
	record, err := json.Marshal(searchreplay.Record{
		Tap:       searchreplay.Tap{QueryNorm: "halo", Title: halo.Title, Subtitle: halo.Subtitle, Signature: search.ResultSignature(halo)},
		Providers: [][]search.SearchResult{{single, halo}},
	})
	if err != nil {
		t.Fatal(err)
	}
	keep := searchreplay.Ranker{Name: "keep", Rank: func(p [][]search.SearchResult, _ string) []search.SearchResult { return p[0] }}
	flip := searchreplay.Ranker{Name: "flip", Rank: func(p [][]search.SearchResult, _ string) []search.SearchResult {
		return []search.SearchResult{p[0][1], p[0][0]}
	}}

	got, err := searchreplay.ScoreRecords(bytes.NewReader(record), keep, []searchreplay.Ranker{flip})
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

	_, err := searchreplay.ScoreRecords(strings.NewReader(in), concat, nil)

	if err == nil || !strings.Contains(err.Error(), "line 2") {
		t.Errorf("err = %v, want a refusal that names line 2", err)
	}
}

func TestScoreRecords_RefusesEmptyAndMalformedInput(t *testing.T) {
	for name, in := range map[string]string{"empty": "", "malformed": "{not json\n"} {
		if _, err := searchreplay.ScoreRecords(strings.NewReader(in), concat, nil); err == nil {
			t.Errorf("%s input: ScoreRecords err = nil, want an error", name)
		}
	}
}
