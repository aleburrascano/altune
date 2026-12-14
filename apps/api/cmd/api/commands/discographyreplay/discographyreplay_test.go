package discographyreplay_test

import (
	"altune/api/cmd/api/commands/discographyreplay"
	"altune/api/cmd/api/commands/searchreplay"
	"altune/api/search"
	"altune/api/shared/ids"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

type fixedLister struct {
	listings []search.ReleaseListing
	partial  bool
	asked    []string
	known    []map[string]string
}

func (f *fixedLister) ReleaseListings(_ context.Context, provider, id string, known map[string]string) ([]search.ReleaseListing, bool) {
	f.asked = append(f.asked, provider+":"+id)
	f.known = append(f.known, known)
	return f.listings, f.partial
}

type fakeNames struct {
	name  string
	err   error
	asked []string
}

func (f *fakeNames) ArtistName(_ context.Context, provider, id string) (string, error) {
	f.asked = append(f.asked, provider+":"+id)
	return f.name, f.err
}

type fakeSearch struct {
	results []search.SearchResult
	err     error
	queries []string
}

func (f *fakeSearch) Execute(_ context.Context, _ ids.UserId, query *search.SearchQuery) (*search.SearchOutput, error) {
	f.queries = append(f.queries, query.Raw)
	return &search.SearchOutput{Results: f.results}, f.err
}

func depsOf(lister *fixedLister, names *fakeNames, searcher *fakeSearch) discographyreplay.Deps {
	return discographyreplay.Deps{
		Lister:   lister,
		Names:    names,
		Searcher: searcher,
		Pacing:   searchreplay.Pacing{Gap: time.Second, Sleep: func(context.Context, time.Duration) error { return nil }},
	}
}

func artistResult(t *testing.T, sources ...string) search.SearchResult {
	t.Helper()
	links := make([]map[string]string, 0, len(sources))
	for _, s := range sources {
		provider, id, _ := strings.Cut(s, ":")
		links = append(links, map[string]string{"Provider": provider, "ExternalID": id})
	}
	raw, err := json.Marshal(map[string]any{"Kind": search.ResultKindArtist, "Title": "Some Artist", "Sources": links})
	if err != nil {
		t.Fatal(err)
	}
	var r search.SearchResult
	if err := json.Unmarshal(raw, &r); err != nil {
		t.Fatal(err)
	}
	return r
}

func TestCapture_ASeedOnlyLineTakesItsKnownIDsFromTheArtistSearchResultThatCarriesTheSeed(t *testing.T) {
	lister := &fixedLister{listings: []search.ReleaseListing{{Provider: "deezer", Releases: []search.SearchResult{{Title: "A"}, {Title: "B"}}}}}
	names := &fakeNames{name: "Some Artist"}
	searcher := &fakeSearch{results: []search.SearchResult{
		artistResult(t, "deezer:999", "spotify:other"),
		artistResult(t, "deezer:1", "spotify:s1", "applemusic:a1", "youtube:y1"),
	}}
	var out, report bytes.Buffer

	_, err := discographyreplay.Capture(t.Context(), depsOf(lister, names, searcher), strings.NewReader("deezer:1\n"), &out, &report)
	if err != nil {
		t.Fatalf("Capture: %v", err)
	}
	if len(searcher.queries) != 1 || searcher.queries[0] != "Some Artist" {
		t.Errorf("searched %v, want the name from the artist lookup, not from release subtitles (the listing has none)", searcher.queries)
	}
	if len(names.asked) != 1 || names.asked[0] != "deezer:1" {
		t.Errorf("name lookups = %v, want one for deezer:1", names.asked)
	}
	last := lister.known[len(lister.known)-1]
	if len(last) != 3 || last["spotify"] != "s1" || last["applemusic"] != "a1" || last["youtube"] != "y1" || last["deezer"] != "" {
		t.Errorf("known ids = %v, want the other sources of the result that carries the seed", last)
	}
	if !strings.Contains(report.String(), "deezer:1 found 3 known ids") {
		t.Errorf("report = %q, want the count of known ids", report.String())
	}
}

func TestCapture_ALineWithKnownIDsSkipsTheLookup(t *testing.T) {
	names, searcher := &fakeNames{}, &fakeSearch{}
	var out, report bytes.Buffer

	_, err := discographyreplay.Capture(t.Context(), depsOf(&fixedLister{listings: oneListing()}, names, searcher), strings.NewReader("deezer:1 spotify:s1\n"), &out, &report)

	if err != nil || len(searcher.queries) != 0 || len(names.asked) != 0 {
		t.Errorf("err = %v, searched %v, looked up %v; want no lookup for a line that lists known ids", err, searcher.queries, names.asked)
	}
}

func TestCapture_ASeedWithNoMatchingArtistResultStaysSeedOnlyAndSaysSo(t *testing.T) {
	lister := &fixedLister{listings: []search.ReleaseListing{{Provider: "deezer", Releases: []search.SearchResult{{Title: "A"}}}}}
	searcher := &fakeSearch{results: []search.SearchResult{artistResult(t, "deezer:999", "spotify:other")}}
	var out, report bytes.Buffer

	n, err := discographyreplay.Capture(t.Context(), depsOf(lister, &fakeNames{name: "Some Artist"}, searcher), strings.NewReader("deezer:1\n"), &out, &report)

	if err != nil || n != 1 {
		t.Fatalf("Capture = %d, %v; want the page written anyway", n, err)
	}
	if len(lister.known[len(lister.known)-1]) != 0 || !strings.Contains(report.String(), "found no known ids") {
		t.Errorf("known = %v, report = %q; want seed-only and a stated reason", lister.known, report.String())
	}
}

func TestCapture_ASeedWhoseNameLookupFailsStaysSeedOnlyAndSaysWhy(t *testing.T) {
	searcher := &fakeSearch{}
	var out, report bytes.Buffer

	n, err := discographyreplay.Capture(t.Context(), depsOf(&fixedLister{listings: oneListing()}, &fakeNames{err: errors.New("provider down")}, searcher), strings.NewReader("deezer:1\n"), &out, &report)

	if err != nil || n != 1 || len(searcher.queries) != 0 {
		t.Fatalf("Capture = %d, %v, searched %v; want the page written and no search", n, err, searcher.queries)
	}
	if !strings.Contains(report.String(), "look up the artist name") {
		t.Errorf("report = %q, want the name lookup named as the failure", report.String())
	}
}

func TestCapture_WritesOnePagePerSeedLineWithEachProvidersRawListing(t *testing.T) {
	lister := &fixedLister{
		listings: []search.ReleaseListing{{Provider: "deezer", Releases: []search.SearchResult{{Title: "Album One"}}}},
		partial:  true,
	}
	var out bytes.Buffer

	n, err := discographyreplay.Capture(t.Context(), depsOf(lister, &fakeNames{}, &fakeSearch{}), strings.NewReader("deezer:1 spotify:s1\n\ndeezer:2\n"), &out, &bytes.Buffer{})

	if err != nil || n != 2 {
		t.Fatalf("Capture = %d, %v; want 2 pages", n, err)
	}
	if lister.asked[0] != "deezer:1" || lister.known[0]["spotify"] != "s1" || lister.asked[1] != "deezer:2" {
		t.Errorf("asked %v with known %v, want the first pair as the seed and the rest as known ids", lister.asked, lister.known)
	}
	var page discographyreplay.Page
	if err := json.Unmarshal(bytes.SplitN(out.Bytes(), []byte("\n"), 2)[0], &page); err != nil {
		t.Fatal(err)
	}
	if page.Seed != "deezer:1 spotify:s1" || !page.Partial || len(page.Listings) != 1 || page.Listings[0].Provider != "deezer" {
		t.Errorf("page = %+v, want the seed, the partial flag and the deezer listing", page)
	}
}

func oneListing() []search.ReleaseListing {
	return []search.ReleaseListing{{Provider: "deezer", Releases: []search.SearchResult{{Title: "A"}}}}
}

type perSeedLister struct {
	byID map[string][]search.ReleaseListing
}

func (p perSeedLister) ReleaseListings(_ context.Context, _, id string, _ map[string]string) ([]search.ReleaseListing, bool) {
	return p.byID[id], false
}

func TestCapture_ALineWhoseSeedListingIsEmptyWritesNothingSaysWhyAndFailsTheRun(t *testing.T) {
	lister := perSeedLister{byID: map[string][]search.ReleaseListing{
		"1": oneListing(),
		"2": {{Provider: "deezer"}, {Provider: "spotify", Releases: []search.SearchResult{{Title: "B"}}}},
		"3": oneListing(),
	}}
	var out, report bytes.Buffer

	n, err := discographyreplay.Capture(t.Context(), discographyreplay.Deps{
		Lister: lister, Names: &fakeNames{}, Searcher: &fakeSearch{},
		Pacing: searchreplay.Pacing{Sleep: func(context.Context, time.Duration) error { return nil }},
	}, strings.NewReader("deezer:1 spotify:s\ndeezer:2 spotify:s\ndeezer:3 spotify:s\n"), &out, &report)

	if err == nil || !strings.Contains(err.Error(), "1 of 3 lines") {
		t.Fatalf("err = %v, want the run to fail and count the failed line", err)
	}
	if n != 2 || strings.Count(out.String(), "\n") != 2 || strings.Contains(out.String(), "deezer:2") {
		t.Errorf("captured %d, stdout = %q, want pages for lines 1 and 3 only", n, out.String())
	}
	if !strings.Contains(report.String(), "deezer:2 spotify:s wrote no page") || !strings.Contains(report.String(), "deezer listing") {
		t.Errorf("report = %q, want the failed line and the reason", report.String())
	}
}

func TestCapture_StopsAtOnceWhenTheHostRefusesAndWritesNothingForThatLine(t *testing.T) {
	refused := errors.New("api.deezer.com answered 429")
	lister := &fixedLister{listings: oneListing()}
	deps := depsOf(lister, &fakeNames{}, &fakeSearch{})
	deps.Pacing.Stop = func() error {
		if len(lister.asked) >= 2 {
			return refused
		}
		return nil
	}
	var out bytes.Buffer

	n, err := discographyreplay.Capture(t.Context(), deps, strings.NewReader("deezer:1 spotify:s\ndeezer:2 spotify:s\ndeezer:3 spotify:s\n"), &out, &bytes.Buffer{})

	if !errors.Is(err, refused) || n != 1 || strings.Count(out.String(), "\n") != 1 || len(lister.asked) != 2 {
		t.Fatalf("n=%d err=%v lines=%d asked=%v, want the run stopped on the second line with only the first written", n, err, strings.Count(out.String(), "\n"), lister.asked)
	}
}

func TestCapture_RefusesEmptyAndMalformedInputWithAClearError(t *testing.T) {
	for name, in := range map[string]string{"empty": "", "blank": "\n \n", "no id": "deezer\n", "empty id": "deezer:\n"} {
		_, err := discographyreplay.Capture(t.Context(), depsOf(&fixedLister{}, &fakeNames{}, &fakeSearch{}), strings.NewReader(in), &bytes.Buffer{}, &bytes.Buffer{})
		if err == nil {
			t.Errorf("%s input: err = nil, want an error", name)
		}
	}
	_, err := discographyreplay.Capture(t.Context(), depsOf(&fixedLister{}, &fakeNames{}, &fakeSearch{}), strings.NewReader("deezer:1\nbad\n"), &bytes.Buffer{}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "line 2") {
		t.Errorf("err = %v, want it to name line 2", err)
	}
}
