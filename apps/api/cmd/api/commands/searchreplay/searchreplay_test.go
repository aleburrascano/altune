package searchreplay_test

import (
	"altune/api/cmd/api/commands/searchreplay"
	"altune/api/search"
	"altune/api/search/searchtest"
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
	line, err := json.Marshal(search.ReplayTap{QueryNorm: query, Title: tapped.Title, Subtitle: tapped.Subtitle, Signature: searchtest.ResultSignature(tapped)})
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
