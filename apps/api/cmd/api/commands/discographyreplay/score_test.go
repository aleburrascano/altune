package discographyreplay_test

import (
	"altune/api/cmd/api/commands/discographyreplay"
	"altune/api/cmd/api/commands/searchreplay"
	"altune/api/search"
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func album(t *testing.T, title, upc, provider, id string) search.SearchResult {
	t.Helper()
	raw, err := json.Marshal(map[string]any{
		"Kind": search.ResultKindAlbum, "Title": title, "Subtitle": "Some Artist", "UPC": upc,
		"Sources": []map[string]string{{"Provider": provider, "ExternalID": id}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var r search.SearchResult
	if err := json.Unmarshal(raw, &r); err != nil {
		t.Fatal(err)
	}
	return r
}

func pageLine(t *testing.T, listings ...discographyreplay.Listing) string {
	t.Helper()
	line, err := json.Marshal(discographyreplay.Page{Seed: "deezer:1", Listings: listings})
	if err != nil {
		t.Fatal(err)
	}
	return string(line) + "\n"
}

func TestScore_CountsMergedReleasesSingleProviderReleasesAndTheSplitPairsThatStay(t *testing.T) {
	in := pageLine(t,
		discographyreplay.Listing{Provider: "deezer", Releases: []search.SearchResult{
			album(t, "First Light", "111", "deezer", "d1"),
			album(t, "Night Songs", "222", "deezer", "d2"),
			album(t, "Echoes of Winter", "", "deezer", "d3"),
		}},
		discographyreplay.Listing{Provider: "spotify", Releases: []search.SearchResult{
			album(t, "First Light", "111", "spotify", "s1"),
			album(t, "Night Songs Anthology", "222", "spotify", "s2"),
			album(t, "Echoes of Winter - Live", "", "spotify", "s3"),
			album(t, "Echoes of Winter (Live)", "", "spotify", "s4"),
		}},
	)

	got, err := discographyreplay.Score(strings.NewReader(in), search.Matcher{})
	if err != nil {
		t.Fatalf("Score: %v", err)
	}

	if got.Pages != 1 {
		t.Errorf("pages = %d, want 1", got.Pages)
	}
	if got.Releases != 5 || got.SingleProvider != 3 {
		t.Errorf("releases = %d single-provider = %d, want 5 and 3 (First Light and Night Songs share a UPC across providers and fold, the three Echoes of Winter stay apart without a model): %+v", got.Releases, got.SingleProvider, got)
	}
	if got.SharedUPCPairs != 0 || got.OracleFoldPairs != 1 || got.SplitPairs != 1 {
		t.Errorf("pairs = %+v, want no shared-UPC pair (one UPC is one release) and one oracle fold (Echoes of Winter - Live)", got)
	}
}

func TestScore_ScoresWithFactsNextToWithoutWhenAPageCarriesFacts(t *testing.T) {
	page := discographyreplay.Page{
		Seed: "deezer:1",
		Listings: []discographyreplay.Listing{
			{Provider: "deezer", Releases: []search.SearchResult{album(t, "Night Songs", "", "deezer", "d1")}},
			{Provider: "spotify", Releases: []search.SearchResult{album(t, "Night Songs Anthology", "012345678905", "spotify", "s1")}},
		},
		Facts: map[string]searchreplay.Fact{"deezer:d1": {UPC: "012345678905"}},
	}
	line, err := json.Marshal(page)
	if err != nil {
		t.Fatal(err)
	}

	got, err := discographyreplay.Score(strings.NewReader(string(line)+"\n"), search.Matcher{})
	if err != nil {
		t.Fatalf("Score: %v", err)
	}
	var out bytes.Buffer
	if err := discographyreplay.Report(&out, got); err != nil {
		t.Fatalf("Report: %v", err)
	}

	if got.WithFacts == nil || got.Releases != 2 || got.WithFacts.Releases != 1 || got.WithFacts.SharedUPCPairs != 0 {
		t.Fatalf("no facts %+v, with facts %+v, want the filled UPC to fold the two titles into one release", got, got.WithFacts)
	}
	for _, want := range []string{"(no facts)", "(with facts)"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("report lacks %q:\n%s", want, out.String())
		}
	}
}

func TestScore_RefusesAPageWhoseSeedListingIsEmptyAndNamesTheLine(t *testing.T) {
	good := pageLine(t, discographyreplay.Listing{Provider: "deezer", Releases: []search.SearchResult{album(t, "Solo", "", "deezer", "d1")}})
	empty := pageLine(t, discographyreplay.Listing{Provider: "deezer"}, discographyreplay.Listing{Provider: "spotify", Releases: []search.SearchResult{album(t, "Solo", "", "spotify", "s1")}})

	_, err := discographyreplay.Score(strings.NewReader(good+empty), search.Matcher{})

	if err == nil || !strings.Contains(err.Error(), "line 2") || !strings.Contains(err.Error(), "deezer listing") {
		t.Fatalf("err = %v, want a refusal naming line 2 and the empty seed listing", err)
	}
}

func TestScore_ReportLabelsTheTitleOracle(t *testing.T) {
	got, err := discographyreplay.Score(strings.NewReader(pageLine(t, discographyreplay.Listing{Provider: "deezer", Releases: []search.SearchResult{album(t, "Solo", "", "deezer", "d1")}})), search.Matcher{})
	if err != nil {
		t.Fatalf("Score: %v", err)
	}
	var out bytes.Buffer
	if err := discographyreplay.Report(&out, got); err != nil {
		t.Fatalf("Report: %v", err)
	}
	if !strings.Contains(out.String(), "evaluation oracle, not a merge rule") {
		t.Errorf("report does not label the oracle:\n%s", out.String())
	}
}

const logLine = `{"time":"2026-01-01T00:00:00Z","level":"INFO","source":{"function":"x","file":"y.go","line":1},"msg":"discovery.search"}` + "\n"

func TestScore_RefusesALogLineInTheStreamAndNamesIt(t *testing.T) {
	page := pageLine(t, discographyreplay.Listing{Provider: "deezer", Releases: []search.SearchResult{album(t, "Solo", "", "deezer", "d1")}})

	_, err := discographyreplay.Score(strings.NewReader(page+logLine+page), search.Matcher{})

	if err == nil || !strings.Contains(err.Error(), "line 2") {
		t.Errorf("err = %v, want a refusal that names line 2, not a page counted from the log line", err)
	}
}

func TestScore_RefusesEmptyAndMalformedInput(t *testing.T) {
	for name, in := range map[string]string{"empty": "", "malformed": "{not json\n"} {
		if _, err := discographyreplay.Score(strings.NewReader(in), search.Matcher{}); err == nil {
			t.Errorf("%s input: err = nil, want an error", name)
		}
	}
}
