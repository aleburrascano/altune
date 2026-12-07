package handler_test

import (
	"altune/api/library/internal/adapters/handler"
	"altune/api/library/internal/adapters/memory"
	"altune/api/library/internal/domain"
	"altune/api/library/internal/service"
	"altune/api/library/librarytest"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

func libraryRoutes(repo *memory.TrackRepo) chi.Router {
	library := handler.NewLibraryHandler(service.NewLibraryLensService(repo))
	router := chi.NewRouter()
	router.Use(asBearer)
	router.Mount("/library", library.Routes())
	return router
}

func TestLibraryHandler_GroupsCarryIdentityKeysAndAlbumsFilterByArtistKey(t *testing.T) {
	repo := memory.NewTrackRepo()
	user := librarytest.UserId()
	librarytest.SeedTrack(t, repo, user, "Dreams", "Beyoncé", "Lemonade")
	librarytest.SeedTrack(t, repo, user, "Halo", "Someone Else", "Elsewhere")
	router := libraryRoutes(repo)

	rec := request(t, router, http.MethodGet, "/library/albums?artist_key=beyonce", nil)
	assertStatus(t, rec, http.StatusOK)
	var albums handler.ListAlbumsResponse
	decodeJSON(t, rec, &albums)
	if len(albums.Items) != 1 || albums.Items[0].IdentityKey != "lemonade|beyonce" {
		t.Errorf("albums = %+v, want only Lemonade keyed lemonade|beyonce", albums.Items)
	}

	rec = request(t, router, http.MethodGet, "/library/artists", nil)
	assertStatus(t, rec, http.StatusOK)
	var artists handler.ListArtistsResponse
	decodeJSON(t, rec, &artists)
	keys := map[string]bool{}
	for _, a := range artists.Items {
		keys[a.IdentityKey] = true
	}
	if !keys["beyonce"] || !keys["someone else"] || len(keys) != 2 {
		t.Errorf("artist keys = %v, want beyonce and someone else", keys)
	}
}

func TestLibraryHandler_NegativeOffsetRejected(t *testing.T) {
	for _, path := range []string{"/library/albums", "/library/artists"} {
		t.Run(path, func(t *testing.T) {
			repo := memory.NewTrackRepo()
			librarytest.SeedTrack(t, repo, librarytest.UserId(), "One", "Metallica", "And Justice for All")
			router := libraryRoutes(repo)

			rec := request(t, router, http.MethodGet, path+"?offset=-1", nil)

			assertStatus(t, rec, http.StatusBadRequest)
		})
	}
}

func TestLibraryHandler_OutOfRangeOrEmptyLimitRejected(t *testing.T) {
	for _, path := range []string{"/library/albums", "/library/artists"} {
		for _, query := range []string{"?limit=-1", "?limit=", "?limit=2001", "?offset="} {
			t.Run(path+query, func(t *testing.T) {
				repo := memory.NewTrackRepo()
				librarytest.SeedTrack(t, repo, librarytest.UserId(), "One", "Metallica", "And Justice for All")
				router := libraryRoutes(repo)

				rec := request(t, router, http.MethodGet, path+query, nil)

				assertStatus(t, rec, http.StatusBadRequest)
			})
		}
	}
}

func TestLibraryHandler_UnparseableLimitOrOffsetRejected(t *testing.T) {
	for query, wantDetail := range map[string]string{
		"?limit=abc": "limit must be an integer",
		"?offset=x":  "offset must be an integer",
	} {
		t.Run(query, func(t *testing.T) {
			router := libraryRoutes(memory.NewTrackRepo())

			rec := request(t, router, http.MethodGet, "/library/albums"+query, nil)

			assertStatus(t, rec, http.StatusBadRequest)
			assertProblem(t, rec, "catalog.validation_error", wantDetail)
		})
	}
}

func TestLibraryHandler_ZeroAndPositiveOffsetStillServed(t *testing.T) {
	for _, path := range []string{"/library/albums?offset=0", "/library/artists?offset=5"} {
		t.Run(path, func(t *testing.T) {
			repo := memory.NewTrackRepo()
			librarytest.SeedTrack(t, repo, librarytest.UserId(), "One", "Metallica", "And Justice for All")
			router := libraryRoutes(repo)

			rec := request(t, router, http.MethodGet, path, nil)

			assertStatus(t, rec, http.StatusOK)
		})
	}
}

func TestLibraryHandler_SearchTermLengthCapped(t *testing.T) {
	atCap := strings.Repeat("a", domain.MaxLibrarySearchLength)
	overCap := atCap + "a"
	tests := []struct {
		name       string
		path       string
		q          string
		wantStatus int
	}{
		{"albums at cap", "/library/albums", atCap, http.StatusOK},
		{"albums over cap", "/library/albums", overCap, http.StatusBadRequest},
		{"artists over cap", "/library/artists", overCap, http.StatusBadRequest},
		{"surrounding whitespace not counted", "/library/artists", "  " + atCap + "  ", http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := libraryRoutes(memory.NewTrackRepo())

			rec := request(t, router, http.MethodGet, tt.path+"?q="+url.QueryEscape(tt.q), nil)

			assertStatus(t, rec, tt.wantStatus)
		})
	}
}

func TestSearchTermWithNulByteRejected(t *testing.T) {
	for _, path := range []string{"/library/albums", "/library/artists"} {
		t.Run(path, func(t *testing.T) {
			router := libraryRoutes(memory.NewTrackRepo())

			rec := request(t, router, http.MethodGet, path+"?q=%00", nil)

			assertStatus(t, rec, http.StatusBadRequest)
		})
	}
	t.Run("/tracks", func(t *testing.T) {
		router := trackRoutes(memory.NewTrackRepo())

		rec := request(t, router, http.MethodGet, "/tracks?q=%00", nil)

		assertStatus(t, rec, http.StatusBadRequest)
	})
}

func TestHandleListTracks_SearchTermLengthCapped(t *testing.T) {
	router := trackRoutes(memory.NewTrackRepo())
	overCap := strings.Repeat("a", domain.MaxLibrarySearchLength+1)

	rec := request(t, router, http.MethodGet, "/tracks?q="+overCap, nil)

	assertStatus(t, rec, http.StatusBadRequest)
}
