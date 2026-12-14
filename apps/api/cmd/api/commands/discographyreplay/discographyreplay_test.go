package discographyreplay_test

import (
	"altune/api/cmd/api/commands/discographyreplay"
	"altune/api/cmd/api/commands/searchreplay"
	"altune/api/search"
	"bytes"
	"context"
	"encoding/json"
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

func noPause() searchreplay.Pacing {
	return searchreplay.Pacing{Gap: time.Second, Sleep: func(context.Context, time.Duration) error { return nil }}
}

func TestCapture_WritesOnePagePerSeedLineWithEachProvidersRawListing(t *testing.T) {
	lister := &fixedLister{
		listings: []search.ReleaseListing{{Provider: "deezer", Releases: []search.SearchResult{{Title: "Album One"}}}},
		partial:  true,
	}
	var out bytes.Buffer

	n, err := discographyreplay.Capture(t.Context(), lister, noPause(), strings.NewReader("deezer:1 spotify:s1\n\napple_music:2\n"), &out)

	if err != nil || n != 2 {
		t.Fatalf("Capture = %d, %v; want 2 pages", n, err)
	}
	if lister.asked[0] != "deezer:1" || lister.known[0]["spotify"] != "s1" || lister.asked[1] != "apple_music:2" {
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

func TestCapture_RefusesEmptyAndMalformedInputWithAClearError(t *testing.T) {
	for name, in := range map[string]string{"empty": "", "blank": "\n \n", "no id": "deezer\n", "empty id": "deezer:\n"} {
		_, err := discographyreplay.Capture(t.Context(), &fixedLister{}, noPause(), strings.NewReader(in), &bytes.Buffer{})
		if err == nil {
			t.Errorf("%s input: err = nil, want an error", name)
		}
	}
	_, err := discographyreplay.Capture(t.Context(), &fixedLister{}, noPause(), strings.NewReader("deezer:1\nbad\n"), &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "line 2") {
		t.Errorf("err = %v, want it to name line 2", err)
	}
}
