package learning_test

import (
	"altune/api/search"
	"altune/api/search/internal/adapters/capture"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/learning"
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func fromProvider(t *testing.T, kind search.ResultKind, title, provider, isrc, upc string) search.SearchResult {
	t.Helper()
	var r search.SearchResult
	raw := fmt.Sprintf(`{"Title":%q,"Subtitle":"Artist","ISRC":%q,"UPC":%q,"Sources":[{"Provider":%q}]}`, title, isrc, upc, provider)
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		t.Fatal(err)
	}
	r.Kind = kind
	return r
}

func recordLine(t *testing.T, query string, tapped search.SearchResult, groups ...[]search.SearchResult) string {
	t.Helper()
	line, err := json.Marshal(search.ReplayRecord{
		Tap:       capture.Tap{QueryNorm: query, Title: tapped.Title, Subtitle: tapped.Subtitle, Signature: domain.ResultSignature(tapped)},
		Providers: groups,
	})
	if err != nil {
		t.Fatal(err)
	}
	return string(line) + "\n"
}

func TestScoreRecords_CountsTitleOracleDuplicatesTheGlobalIDsMiss(t *testing.T) {
	track := search.ResultKindTrack
	in := recordLine(t, "halo", sourced(t, track, "Halo (Remix)", "Beyoncé", "deezer:1"),
		[]search.SearchResult{sourced(t, track, "Halo (Remix)", "Beyoncé", "deezer:1")},
		[]search.SearchResult{sourced(t, track, "Halo - Remix", "Beyoncé", "spotify:9")})

	got, err := learning.ScoreRecords(strings.NewReader(in), concat, nil)
	if err != nil {
		t.Fatalf("ScoreRecords: %v", err)
	}

	if got.Duplicates.InTop10 != 0 || got.Oracle.InTop3 != 1 || got.Oracle.InTop10 != 1 || got.Oracle.Queries != 1 {
		t.Errorf("global = %+v, oracle = %+v; want no ID duplicate and one oracle duplicate in the top 3", got.Duplicates, got.Oracle)
	}
	var out bytes.Buffer
	if err := learning.Report(&out, got); err != nil {
		t.Fatalf("Report: %v", err)
	}
	if !strings.Contains(out.String(), "evaluation oracle, not a merge rule") {
		t.Errorf("report does not label the oracle:\n%s", out.String())
	}
}

var concat = learning.Ranker{Name: "concat", Rank: func(groups [][]search.SearchResult, _ string) []search.SearchResult {
	var out []search.SearchResult
	for _, g := range groups {
		out = append(out, g...)
	}
	return out
}}

func TestScoreRecords_CountsQueriesWhereTheSameRecordingAppearsTwice(t *testing.T) {
	track := search.ResultKindTrack
	album := search.ResultKindAlbum
	shared := recordLine(t, "shared isrc", fromProvider(t, track, "One", "deezer", "ISRC1", ""),
		[]search.SearchResult{fromProvider(t, track, "One", "deezer", "ISRC1", "")},
		[]search.SearchResult{fromProvider(t, track, "One (Remastered)", "spotify", "ISRC1", "")})
	late := recordLine(t, "late upc", fromProvider(t, album, "A1", "deezer", "", "UPC1"),
		[]search.SearchResult{
			fromProvider(t, album, "A1", "deezer", "", "UPC1"), fromProvider(t, album, "A2", "deezer", "", "UPC2"),
			fromProvider(t, album, "A3", "deezer", "", "UPC3"), fromProvider(t, album, "A1 deluxe", "deezer", "", "UPC1"),
		})
	clean := recordLine(t, "no ids", fromProvider(t, track, "Same title", "deezer", "", ""),
		[]search.SearchResult{fromProvider(t, track, "Same title", "deezer", "", ""), fromProvider(t, track, "Same title", "spotify", "", "")})
	kindsDiffer := recordLine(t, "kinds", fromProvider(t, track, "T", "deezer", "X", ""),
		[]search.SearchResult{fromProvider(t, track, "T", "deezer", "X", ""), fromProvider(t, album, "T", "deezer", "", "X")})

	got, err := learning.ScoreRecords(strings.NewReader(shared+late+clean+kindsDiffer), concat, nil)
	if err != nil {
		t.Fatalf("ScoreRecords: %v", err)
	}

	d := got.Duplicates
	if d.Queries != 4 || d.InTop3 != 1 || d.InTop10 != 2 {
		t.Errorf("duplicates = %+v, want 4 queries, 1 with a duplicate in the top 3, 2 in the top 10", d)
	}
	if len(d.Examples) != 2 || d.Examples[0].QueryNorm != "shared isrc" || d.Examples[0].AbovePos != 1 || d.Examples[0].BelowPos != 2 {
		t.Fatalf("examples = %+v, want the shared-ISRC query first at #1 and #2", d.Examples)
	}
	if !strings.Contains(d.Examples[0].Above, "[deezer]") || !strings.Contains(d.Examples[0].Below, "[spotify]") {
		t.Errorf("example = %+v, want both providers named", d.Examples[0])
	}
}

func TestReport_PrintsTheDuplicateCountsAndExamples(t *testing.T) {
	track := search.ResultKindTrack
	line := recordLine(t, "shared isrc", fromProvider(t, track, "One", "deezer", "ISRC1", ""),
		[]search.SearchResult{fromProvider(t, track, "One", "deezer", "ISRC1", ""), fromProvider(t, track, "One again", "spotify", "ISRC1", "")})
	c, err := learning.ScoreRecords(strings.NewReader(line), concat, nil)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer

	if err := learning.Report(&out, c); err != nil {
		t.Fatalf("Report: %v", err)
	}

	for _, want := range []string{"1 of 1 queries in the top 3, 1 in the top 10", "One again — Artist [spotify]"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("report lacks %q:\n%s", want, out.String())
		}
	}
}
