package searchreplay_test

import (
	"altune/api/cmd/api/commands/searchreplay"
	"altune/api/search"
	"altune/api/search/searchtest"
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

const (
	fillISRC = "USRC17607839"
	fillUPC  = "012345678905"
)

func captureOf(t *testing.T, groups ...[]search.SearchResult) string {
	t.Helper()
	line, err := json.Marshal(searchreplay.Record{
		Tap:       searchreplay.Tap{QueryNorm: "halo", Title: "Halo", Signature: "track|halo|beyonce"},
		Providers: groups,
	})
	if err != nil {
		t.Fatal(err)
	}
	return string(line) + "\n"
}

func fill(t *testing.T, fetcher *searchtest.StubFactFetcher, in string) (searchreplay.Record, *bytes.Buffer, *searchreplay.FactCache) {
	t.Helper()
	var out, report bytes.Buffer
	cache := searchreplay.NewFactCache(fetcher, searchreplay.Pacing{})
	if _, err := cache.FillCapture(t.Context(), strings.NewReader(in), &out, &report); err != nil {
		t.Fatalf("FillCapture: %v", err)
	}
	var rec searchreplay.Record
	if err := json.NewDecoder(&out).Decode(&rec); err != nil {
		t.Fatalf("decode the filled capture: %v", err)
	}
	return rec, &report, cache
}

func TestFactCache_FillsTheFactsOfItemsThatLackThem(t *testing.T) {
	bare := sourced(t, search.ResultKindTrack, "Halo", "Beyoncé", "deezer:1")
	album := sourced(t, search.ResultKindAlbum, "I Am", "Beyoncé", "deezer:2")
	fetcher := &searchtest.StubFactFetcher{ISRC: map[string]string{"deezer:1": fillISRC}, UPC: map[string]string{"deezer:2": fillUPC}}

	rec, _, _ := fill(t, fetcher, captureOf(t, []search.SearchResult{bare, album}))

	if rec.Facts["deezer:1"].ISRC != fillISRC || rec.Facts["deezer:2"].UPC != fillUPC {
		t.Fatalf("facts = %+v, want the fetched ISRC and UPC under their sources", rec.Facts)
	}
}

func TestFactCache_AsksOncePerItemAcrossQueries(t *testing.T) {
	bare := sourced(t, search.ResultKindTrack, "Halo", "Beyoncé", "deezer:1")
	fetcher := &searchtest.StubFactFetcher{ISRC: map[string]string{"deezer:1": fillISRC}}
	in := captureOf(t, []search.SearchResult{bare}) + captureOf(t, []search.SearchResult{bare})

	fill(t, fetcher, in)

	if len(fetcher.Calls) != 1 {
		t.Fatalf("fetches = %v, want one for an item seen twice", fetcher.Calls)
	}
}

func TestFactCache_LeavesItemsThatCarryTheirIdsAlone(t *testing.T) {
	carried := sourced(t, search.ResultKindTrack, "Halo", "Beyoncé", "deezer:1")
	carried.ISRC = fillISRC
	fetcher := &searchtest.StubFactFetcher{}

	rec, _, _ := fill(t, fetcher, captureOf(t, []search.SearchResult{carried}))

	if len(fetcher.Calls) != 0 || len(rec.Facts) != 0 {
		t.Fatalf("fetches = %v, facts = %+v, want none for an item with its id", fetcher.Calls, rec.Facts)
	}
}

func TestFactCache_AFailedFetchIsReportedCountedAndLeftOut(t *testing.T) {
	bare := sourced(t, search.ResultKindTrack, "Halo", "Beyoncé", "deezer:1")
	ok := sourced(t, search.ResultKindTrack, "Halo", "Beyoncé", "deezer:2")
	fetcher := &searchtest.StubFactFetcher{
		ISRC: map[string]string{"deezer:2": fillISRC},
		Fail: map[string]error{"deezer:1": errors.New("upstream status 503")},
	}

	rec, report, cache := fill(t, fetcher, captureOf(t, []search.SearchResult{bare, ok}))

	if _, has := rec.Facts["deezer:1"]; has || rec.Facts["deezer:2"].ISRC != fillISRC {
		t.Fatalf("facts = %+v, want only the fetch that worked", rec.Facts)
	}
	if cache.Failed() != 1 || !strings.Contains(report.String(), "deezer:1") || !strings.Contains(report.String(), "503") {
		t.Errorf("failed = %d, report = %q, want the failure counted and named", cache.Failed(), report.String())
	}
}

func TestFactCache_StopsTheRunTheMomentTheHostRefusesAndWritesNothingMore(t *testing.T) {
	first := sourced(t, search.ResultKindTrack, "Halo", "Beyoncé", "deezer:1")
	second := sourced(t, search.ResultKindTrack, "Halo", "Beyoncé", "deezer:2")
	third := sourced(t, search.ResultKindTrack, "Halo", "Beyoncé", "deezer:3")
	fetcher := &searchtest.StubFactFetcher{ISRC: map[string]string{"deezer:1": fillISRC, "deezer:2": fillISRC, "deezer:3": fillISRC}}
	refused := errors.New("api.deezer.com answered 403")
	stop := func() error {
		if len(fetcher.Calls) >= 2 {
			return refused
		}
		return nil
	}
	cache := searchreplay.NewFactCache(fetcher, searchreplay.Pacing{Stop: stop})
	var out, report bytes.Buffer
	in := captureOf(t, []search.SearchResult{first, second, third}) + captureOf(t, []search.SearchResult{third})

	n, err := cache.FillCapture(t.Context(), strings.NewReader(in), &out, &report)

	if !errors.Is(err, refused) || n != 0 || out.Len() != 0 || len(fetcher.Calls) != 2 {
		t.Fatalf("n=%d err=%v written=%d calls=%v, want the run stopped on the second fetch with nothing written", n, err, out.Len(), fetcher.Calls)
	}
}

func TestFactCache_RefusesAnInputThatIsNotACapture(t *testing.T) {
	cache := searchreplay.NewFactCache(&searchtest.StubFactFetcher{}, searchreplay.Pacing{})

	_, err := cache.FillCapture(t.Context(), strings.NewReader("not json\n"), &bytes.Buffer{}, &bytes.Buffer{})

	if err == nil {
		t.Fatal("FillCapture accepted a line that is not a record")
	}
}

func TestScoreRecords_CountsTheDuplicatesWithAndWithoutFacts(t *testing.T) {
	a := sourced(t, search.ResultKindTrack, "Halo", "Beyoncé", "deezer:1")
	b := sourced(t, search.ResultKindTrack, "Halo", "Beyoncé", "applemusic:1")
	b.ISRC = fillISRC
	line := captureOfFacts(t, map[string]searchreplay.Fact{"deezer:1": {ISRC: fillISRC}}, []search.SearchResult{a, b})
	inOrder := searchreplay.Ranker{Name: "in order", Rank: func(groups [][]search.SearchResult, _ string) []search.SearchResult {
		var out []search.SearchResult
		for _, g := range groups {
			out = append(out, g...)
		}
		return out
	}}

	got, err := searchreplay.ScoreRecords(strings.NewReader(line), inOrder, nil)
	if err != nil {
		t.Fatalf("ScoreRecords: %v", err)
	}
	var report bytes.Buffer
	if err := searchreplay.Report(&report, got); err != nil {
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

func captureOfFacts(t *testing.T, facts map[string]searchreplay.Fact, groups ...[]search.SearchResult) string {
	t.Helper()
	line, err := json.Marshal(searchreplay.Record{
		Tap:       searchreplay.Tap{QueryNorm: "halo", Title: "Halo", Signature: "track|halo|beyonce"},
		Providers: groups,
		Facts:     facts,
	})
	if err != nil {
		t.Fatal(err)
	}
	return string(line) + "\n"
}
