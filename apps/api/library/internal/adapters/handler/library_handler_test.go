package handler_test

import (
	"altune/api/library/internal/adapters/handler"
	"altune/api/library/internal/adapters/memory"
	"altune/api/library/internal/domain"
	"altune/api/library/internal/service"
	"altune/api/library/librarytest"
	"altune/api/shared/clock"
	"maps"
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

func TestLibraryHandler_TrackGroupKeysEqualTheKeysOfTheGroupsListingEachTrack(t *testing.T) {
	repo := memory.NewTrackRepo()
	user := librarytest.UserId()
	for _, track := range []*domain.Track{
		librarytest.Track(t, librarytest.WithUser(user), librarytest.WithTitle("Dreams"), librarytest.WithArtist("Beyoncé"), librarytest.WithAlbum("Lemonade")),
		librarytest.Track(t, librarytest.WithUser(user), librarytest.WithTitle("Hold Up"), librarytest.WithArtist("BEYONCÉ"), librarytest.WithAlbum("  LEMONADE ")),
		librarytest.Track(t, librarytest.WithUser(user), librarytest.WithTitle("Run"), librarytest.WithArtist("Guest  Star"), librarytest.WithAlbum("Compilation"), librarytest.WithAlbumArtist("Various Artists")),
		librarytest.Track(t, librarytest.WithUser(user), librarytest.WithTitle("Walk"), librarytest.WithArtist("Other Guest"), librarytest.WithAlbum("compilation"), librarytest.WithAlbumArtist("various artists")),
		librarytest.Track(t, librarytest.WithUser(user), librarytest.WithTitle("Song"), librarytest.WithArtist("Drake"), librarytest.WithAlbum("Views"), librarytest.WithFeatured("Rihanna")),
		librarytest.Track(t, librarytest.WithUser(user), librarytest.WithTitle("Lonely Single"), librarytest.WithArtist("Solo Act"), librarytest.WithAlbum("")),
	} {
		repo.Seed(track)
	}
	router := newRouter()
	mountTracks(router, repo, trackDeps{}, clock.Now)
	router.Mount("/library", handler.NewLibraryHandler(service.NewLibraryLensService(repo)).Routes())

	var tracks handler.ListTracksResponse
	rec := request(t, router, http.MethodGet, "/tracks?limit=2000", nil)
	assertStatus(t, rec, http.StatusOK)
	decodeJSON(t, rec, &tracks)
	if len(tracks.Items) != 6 {
		t.Fatalf("tracks = %d, want 6", len(tracks.Items))
	}

	var albums handler.ListAlbumsResponse
	rec = request(t, router, http.MethodGet, "/library/albums?limit=2000", nil)
	assertStatus(t, rec, http.StatusOK)
	decodeJSON(t, rec, &albums)
	var artists handler.ListArtistsResponse
	rec = request(t, router, http.MethodGet, "/library/artists?limit=2000", nil)
	assertStatus(t, rec, http.StatusOK)
	decodeJSON(t, rec, &artists)
	albumSize := map[string]int{}
	for _, a := range albums.Items {
		albumSize[a.IdentityKey] += a.TrackCount
	}
	artistSize := map[string]int{}
	for _, a := range artists.Items {
		artistSize[a.IdentityKey] += a.TrackCount
	}

	albumTracks, artistTracks := map[string]int{}, map[string]int{}
	for _, track := range tracks.Items {
		artistTracks[track.ArtistKey]++
		if track.AlbumKey == nil {
			t.Errorf("%q: album_identity_key is null, want the key of its album group", track.Title)
			continue
		}
		albumTracks[*track.AlbumKey]++
	}
	if !maps.Equal(albumTracks, albumSize) {
		t.Errorf("tracks per album_identity_key = %v, album groups hold %v", albumTracks, albumSize)
	}
	if !maps.Equal(artistTracks, artistSize) {
		t.Errorf("tracks per artist_identity_key = %v, artist groups hold %v", artistTracks, artistSize)
	}
	if len(albumSize) != 4 {
		t.Errorf("album groups = %v, want 4 (case and whitespace variants merge; the single is its own album)", albumSize)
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
