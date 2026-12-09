package handler_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/domain"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func filterRouterCatalog() *memory.GeniusSongCatalog {
	return &memory.GeniusSongCatalog{
		ArtistID: 7, ArtistFound: true,
		Songs: []domain.UnreleasedSong{
			{GeniusID: 1, Title: "Magnolia", GeniusURL: "https://genius.com/m"},
			{GeniusID: 2, Title: "Café del Mar", GeniusURL: "https://genius.com/c"},
			{GeniusID: 3, Title: "Naruto Run", GeniusURL: "https://genius.com/n"},
			{GeniusID: 4, Title: "Don't Stop", GeniusURL: "https://genius.com/d"},
		},
	}
}

func unreleasedTitles(t *testing.T, path string) []string {
	t.Helper()
	router := unreleasedRouter(t, filterRouterCatalog(), nil)
	rec := discServe(t, router, http.MethodGet, path, nil)
	discAssertStatus(t, rec, http.StatusOK)
	titles := []string{}
	for _, it := range decodeUnreleased(t, rec.Body.Bytes()).Items {
		titles = append(titles, it.Title)
	}
	return titles
}

func unreleasedPath(q string) string {
	return "/discovery/artists/deezer/1/unreleased?name=Artist&q=" + url.QueryEscape(q)
}

func TestHandleArtistUnreleased_QKeepsOnlyMatchingTitles(t *testing.T) {
	got := unreleasedTitles(t, unreleasedPath("magn"))
	if len(got) != 1 || got[0] != "Magnolia" {
		t.Errorf("titles = %v, want [Magnolia]", got)
	}
}

func TestHandleArtistUnreleased_QWithNoMatchIsAnEmptyListNotPending(t *testing.T) {
	router := unreleasedRouter(t, filterRouterCatalog(), nil)
	rec := discServe(t, router, http.MethodGet, unreleasedPath("zzzz"), nil)
	discAssertStatus(t, rec, http.StatusOK)
	if got := rec.Body.String(); got != "{\"items\":[],\"pending\":false}\n" {
		t.Errorf("body = %q, want an empty items list", got)
	}
}

func TestHandleArtistUnreleased_EmptyOrBlankQIsTreatedAsAbsent(t *testing.T) {
	absent := unreleasedTitles(t, "/discovery/artists/deezer/1/unreleased?name=Artist")
	if len(absent) != 4 {
		t.Fatalf("absent q gave %v, want all four", absent)
	}
	for _, q := range []string{"", "   ", "!!"} {
		if got := unreleasedTitles(t, unreleasedPath(q)); len(got) != len(absent) {
			t.Errorf("q=%q gave %v, want all %d", q, got, len(absent))
		}
	}
}

func TestHandleArtistUnreleased_QFoldsCaseDiacriticsAndPunctuation(t *testing.T) {
	cases := map[string]string{
		"cafe":     "Café del Mar",
		"CAFÉ":     "Café del Mar",
		"dont":     "Don't Stop",
		"don't":    "Don't Stop",
		"NARUTO  ": "Naruto Run",
	}
	for q, want := range cases {
		got := unreleasedTitles(t, unreleasedPath(q))
		if len(got) != 1 || got[0] != want {
			t.Errorf("q=%q gave %v, want [%s]", q, got, want)
		}
	}
}

func TestHandleArtistUnreleased_OverLongQIsA400(t *testing.T) {
	router := unreleasedRouter(t, filterRouterCatalog(), nil)
	rec := discServe(t, router, http.MethodGet, unreleasedPath(strings.Repeat("a", 201)), nil)
	discAssertStatus(t, rec, http.StatusBadRequest)

	rec = discServe(t, router, http.MethodGet, unreleasedPath(strings.Repeat("é", 200)), nil)
	discAssertStatus(t, rec, http.StatusOK)
}
