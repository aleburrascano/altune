package soundcloud_test

import (
	"altune/api/search/internal/adapters/artworkfallback"
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/adapters/soundcloud"
	"altune/api/search/internal/adapters/theaudiodb"
	"altune/api/search/internal/contracttest"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/dbtest"
	"altune/api/shared/timingtest"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

const (
	scAPIOrigin       = "https://api-v2.soundcloud.com"
	scFixtureClientID = "seededclientid000000000000000000"
	scFixtureHome     = `<script src="https://a-v2.sndcdn.com/assets/app-1.js"></script>`
)

type searchFallback interface {
	Search(ctx context.Context, query string, kinds map[domain.ResultKind]bool) ([]domain.SearchResult, error)
}

func soundCloudSite(api http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			_, _ = w.Write([]byte(scFixtureHome))
		case "/assets/app-1.js":
			_, _ = w.Write([]byte(`client_id:"` + scFixtureClientID + `"`))
		default:
			api(w, r)
		}
	}
}

func mustSoundCloudAPI(t testing.TB, client *http.Client, fallback searchFallback) *soundcloud.SoundCloudAPIAdapter {
	t.Helper()
	if fallback == nil {
		fallback = soundcloud.NoFallback{}
	}
	adapter, err := soundcloud.NewSoundCloudAPIAdapter(client, fallback, clock.Now)
	if err != nil {
		t.Fatalf("soundcloud.NewSoundCloudAPIAdapter: %v", err)
	}
	return adapter
}

func TestNewSoundCloudAPIAdapter_RefusesAMissingCollaborator(t *testing.T) {
	for name, build := range map[string]func() (*soundcloud.SoundCloudAPIAdapter, error){
		"client": func() (*soundcloud.SoundCloudAPIAdapter, error) {
			return soundcloud.NewSoundCloudAPIAdapter(nil, soundcloud.NoFallback{}, clock.Now)
		},
		"fallback": func() (*soundcloud.SoundCloudAPIAdapter, error) {
			return soundcloud.NewSoundCloudAPIAdapter((&http.Client{}), nil, clock.Now)
		},
		"clock": func() (*soundcloud.SoundCloudAPIAdapter, error) {
			return soundcloud.NewSoundCloudAPIAdapter((&http.Client{}), soundcloud.NoFallback{}, nil)
		},
	} {
		adapter, err := build()
		if adapter != nil || !errors.Is(err, domain.ErrSoundCloudCollaboratorRequired) {
			t.Errorf("without %s: got (%v, %v), want a refusal wrapping soundcloud.ErrCollaboratorRequired", name, adapter, err)
		}
	}
}

func newSoundCloudAdapter(t *testing.T, site http.HandlerFunc, fallback searchFallback) *soundcloud.SoundCloudAPIAdapter {
	t.Helper()
	srv := httptest.NewServer(site)
	t.Cleanup(srv.Close)
	return mustSoundCloudAPI(t, contracttest.NewClient(srv.URL), fallback)
}

func scHomeDown(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusInternalServerError)
}

func newTestSoundCloudAPI(t *testing.T, api http.HandlerFunc, fallback searchFallback) *soundcloud.SoundCloudAPIAdapter {
	t.Helper()
	return newSoundCloudAdapter(t, soundCloudSite(api), fallback)
}

const scEmptyClipAlbumsJSON = `{"collection":[
	{"id":10,"kind":"playlist","title":"Empty Clip","set_type":"ep","track_count":2,"user":{"username":"Che"},"tracks":[{"id":1},{"id":2}]}
]}`

func scContentAPI(t *testing.T) http.HandlerFunc {
	t.Helper()
	const tracksJSON = `{"collection":[
		{"id":99,"kind":"track","title":"14 HAHAHA LOL","user":{"username":"Che"},"display_date":"2026-07-20T00:00:00Z"},
		{"id":1,"kind":"track","title":"Los Santos","user":{"username":"Che"}},
		{"id":2,"kind":"track","title":"Og Ginobili","user":{"username":"Che"}}
	]}`
	return scSinglesAPI(t, scEmptyClipAlbumsJSON, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(tracksJSON))
	})
}

func scSinglesAPI(t *testing.T, albumsJSON string, tracks http.HandlerFunc) http.HandlerFunc {
	t.Helper()
	return func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/albums"):
			_, _ = w.Write([]byte(albumsJSON))
		case strings.HasSuffix(r.URL.Path, "/tracks"):
			tracks(w, r)
		case strings.HasSuffix(r.URL.Path, "/resolve"):
			_, _ = w.Write([]byte(`{"id":909010162,"kind":"user","username":"Che","permalink_url":"https://soundcloud.com/che"}`))
		default:
			t.Errorf("unexpected path %q", r.URL.Path)
		}
	}
}

func TestSoundCloud_GetArtistAlbums_playlistsPlusStandaloneSingles(t *testing.T) {
	a := newTestSoundCloudAPI(t, scContentAPI(t), nil)

	albums, err := a.GetArtistAlbums(t.Context(), domain.ProviderSoundCloud, "909010162")
	if err != nil {
		t.Fatalf("GetArtistAlbums: %v", err)
	}
	if len(albums) != 2 {
		t.Fatalf("got %d items, want 2 (1 EP + 1 standalone single): %+v", len(albums), albums)
	}
	var ep, single domain.SearchResult
	for _, r := range albums {
		if r.RecordType == "single" {
			single = r
			continue
		}
		ep = r
	}
	if ep.Title != "Empty Clip" || ep.RecordType != "ep" {
		t.Errorf("EP = %+v", ep)
	}
	if single.Title != "14 HAHAHA LOL" || single.Kind != domain.ResultKindAlbum || single.TrackCount != 1 {
		t.Errorf("single = %+v", single)
	}
	for _, r := range albums {
		if r.Title == "Los Santos" || r.Title == "Og Ginobili" {
			t.Errorf("playlist track %q leaked in as a standalone single", r.Title)
		}
	}
}

func TestSoundCloud_GetArtistAlbums_standaloneSinglesFailureStillReturnsPlaylistAlbums(t *testing.T) {
	a := newTestSoundCloudAPI(t, scSinglesAPI(t, scEmptyClipAlbumsJSON, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}), nil)

	albums, err := a.GetArtistAlbums(t.Context(), domain.ProviderSoundCloud, "909010162")
	if err != nil {
		t.Fatalf("GetArtistAlbums: %v", err)
	}
	if len(albums) != 1 || albums[0].Title != "Empty Clip" {
		t.Fatalf("albums = %+v, want just the playlist EP despite the singles fetch failing", albums)
	}
}

func TestSoundCloud_GetAlbumTracks_playlistAndSingle(t *testing.T) {
	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/playlists/500"):
			_, _ = w.Write([]byte(`{"tracks":[
				{"id":1,"kind":"track","title":"Track A","user":{"username":"Che"}},
				{"id":2,"kind":"track","title":"Track B","user":{"username":"Che"}}
			]}`))
		case strings.HasPrefix(r.URL.Path, "/playlists/99"):
			w.WriteHeader(http.StatusNotFound)
		case strings.HasPrefix(r.URL.Path, "/tracks/99"):
			_, _ = w.Write([]byte(`{"id":99,"kind":"track","title":"14 HAHAHA LOL","user":{"username":"Che"}}`))
		default:
			t.Errorf("unexpected path %q", r.URL.Path)
		}
	})
	a := newTestSoundCloudAPI(t, api, nil)

	ep, err := a.GetAlbumTracks(t.Context(), domain.ProviderSoundCloud, "500")
	if err != nil {
		t.Fatalf("GetAlbumTracks(playlist): %v", err)
	}
	if len(ep) != 2 || ep[0].Title != "Track A" {
		t.Fatalf("playlist tracks = %+v, want [Track A, Track B]", ep)
	}

	single, err := a.GetAlbumTracks(t.Context(), domain.ProviderSoundCloud, "99")
	if err != nil {
		t.Fatalf("GetAlbumTracks(single): %v", err)
	}
	if len(single) != 1 || single[0].Title != "14 HAHAHA LOL" {
		t.Fatalf("single tracklist = %+v, want just [14 HAHAHA LOL]", single)
	}
}

func TestSoundCloud_GetArtistAlbums_resolvesBridgeHandle(t *testing.T) {
	var resolvedHandle bool
	inner := scContentAPI(t)
	a := newTestSoundCloudAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/resolve") {
			resolvedHandle = true
		}
		inner(w, r)
	}, nil)

	albums, err := a.GetArtistAlbums(t.Context(), domain.ProviderSoundCloud, "che")
	if err != nil {
		t.Fatalf("GetArtistAlbums(handle): %v", err)
	}
	if !resolvedHandle {
		t.Error("expected the non-numeric handle to be resolved via /resolve")
	}
	if len(albums) != 2 {
		t.Fatalf("got %d items, want 2", len(albums))
	}
}

func TestSoundCloudAPIAdapter_Name(t *testing.T) {
	a := mustSoundCloudAPI(t, (&http.Client{}), soundcloud.NoFallback{})
	if got := a.Name(); got != domain.ProviderSoundCloud {
		t.Errorf("Name() = %v, want %v", got, domain.ProviderSoundCloud)
	}
}

func TestSoundCloudAPIAdapter_SupportedKinds(t *testing.T) {
	a := mustSoundCloudAPI(t, (&http.Client{}), soundcloud.NoFallback{})
	kinds := a.SupportedKinds()
	if !kinds[domain.ResultKindTrack] || !kinds[domain.ResultKindAlbum] || !kinds[domain.ResultKindArtist] {
		t.Errorf("expected track+album+artist supported, got %+v", kinds)
	}
}

func TestSoundCloudAPIAdapter_SearchTimeout(t *testing.T) {
	a := mustSoundCloudAPI(t, (&http.Client{}), soundcloud.NoFallback{})
	if got := a.SearchTimeout(); got != 3*time.Second {
		t.Errorf("SearchTimeout() = %v, want 3s", got)
	}
}

func TestSoundCloudAPIAdapter_Search_NoKindsRequested(t *testing.T) {
	a := mustSoundCloudAPI(t, (&http.Client{}), soundcloud.NoFallback{})
	results, err := a.Search(t.Context(), "q", map[domain.ResultKind]bool{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if results != nil {
		t.Errorf("expected nil results, got %d", len(results))
	}
}

func TestSoundCloudAPIAdapter_Search_AlbumsAndArtists(t *testing.T) {
	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasPrefix(r.URL.Path, "/search/albums"):
			_, _ = w.Write([]byte(`{"collection":[
				{"id":11,"kind":"playlist","title":"A Great Chaos","set_type":"album","genre":"Rap",
				 "artwork_url":"https://i1.sndcdn.com/artworks-x-large.jpg","user":{"username":"Ken Carson"}},
				{"id":0,"title":"skip — no id"}
			]}`))
		case strings.HasPrefix(r.URL.Path, "/search/users"):
			_, _ = w.Write([]byte(`{"collection":[
				{"id":22,"kind":"user","username":"Ken Carson","permalink_url":"https://soundcloud.com/kencarson",
				 "avatar_url":"https://i1.sndcdn.com/avatars-y-large.jpg"},
				{"id":0,"username":""}
			]}`))
		case strings.HasPrefix(r.URL.Path, "/search/tracks"):
			_, _ = w.Write([]byte(`{"collection":[{"id":33,"kind":"track","title":"Overseas","user":{"username":"Ken Carson"}}],"next_href":""}`))
		default:
			t.Errorf("unexpected path %q", r.URL.Path)
		}
	})

	a := newTestSoundCloudAPI(t, api, nil)
	results, err := a.Search(t.Context(), "Ken Carson", map[domain.ResultKind]bool{
		domain.ResultKindTrack:  true,
		domain.ResultKindAlbum:  true,
		domain.ResultKindArtist: true,
	})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}

	var nTrack, nAlbum, nArtist int
	var album, artist domain.SearchResult
	for _, r := range results {
		switch r.Kind {
		case domain.ResultKindTrack:
			nTrack++
		case domain.ResultKindAlbum:
			nAlbum++
			album = r
		case domain.ResultKindArtist:
			nArtist++
			artist = r
		case domain.ResultKindUnknown, domain.ResultKindPlaylist:
			t.Errorf("unexpected result kind %v: %+v", r.Kind, r)
		}
	}
	if nTrack != 1 || nAlbum != 1 || nArtist != 1 {
		t.Fatalf("expected 1 of each kind, got track=%d album=%d artist=%d", nTrack, nAlbum, nArtist)
	}
	if album.Title != "A Great Chaos" || album.Subtitle != "Ken Carson" {
		t.Errorf("album mapped wrong: %+v", album)
	}
	if album.RecordType != "album" {
		t.Errorf("album record_type = %v, want album", album.RecordType)
	}
	if album.ImageURL != "https://i1.sndcdn.com/artworks-x-t500x500.jpg" {
		t.Errorf("album artwork not upgraded: %q", album.ImageURL)
	}
	if artist.Title != "Ken Carson" || artist.Kind != domain.ResultKindArtist {
		t.Errorf("artist mapped wrong: %+v", artist)
	}
	if artist.ImageURL != "https://i1.sndcdn.com/avatars-y-t500x500.jpg" {
		t.Errorf("artist avatar not upgraded: %q", artist.ImageURL)
	}
}

func TestSoundCloudAPIAdapter_Search_MapsRichMetadata(t *testing.T) {
	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/search/tracks") && r.URL.Path != "/search/tracks" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		if r.URL.Query().Get("client_id") == "" {
			t.Error("expected client_id query param")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"collection": [
				{
					"id": 12345,
					"kind": "track",
					"title": "Olympics",
					"permalink_url": "https://soundcloud.com/kencarson/olympics",
					"duration": 180000,
					"genre": "Rap",
					"artwork_url": "https://i1.sndcdn.com/artworks-abc-large.jpg",
					"playback_count": 999000,
					"likes_count": 4200,
					"reposts_count": 88,
					"user": { "username": "Ken Carson" }
				},
				{ "id": 0, "title": "skip me — no id" },
				{ "id": 7, "kind": "playlist", "title": "skip me — not a track" }
			],
			"next_href": ""
		}`))
	})

	a := newTestSoundCloudAPI(t, api, nil)
	results, err := a.Search(t.Context(), "Ken Carson Olympics", contracttest.TrackKinds())
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 mapped track (others skipped), got %d", len(results))
	}

	r := results[0]
	if r.Kind != domain.ResultKindTrack {
		t.Errorf("kind = %v, want track", r.Kind)
	}
	if r.Title != "Olympics" {
		t.Errorf("title = %q", r.Title)
	}
	if r.Subtitle != "Ken Carson" {
		t.Errorf("subtitle = %q, want uploader username", r.Subtitle)
	}
	if r.ImageURL != "https://i1.sndcdn.com/artworks-abc-t500x500.jpg" {
		t.Errorf("artwork not upgraded to 500px: %q", r.ImageURL)
	}
	if len(r.Sources) != 1 || r.Sources[0].Provider != domain.ProviderSoundCloud {
		t.Fatalf("source not soundcloud: %+v", r.Sources)
	}
	assertRichSoundCloudMetadata(t, r)
}

func assertRichSoundCloudMetadata(t *testing.T, r domain.SearchResult) {
	t.Helper()
	if r.Sources[0].ExternalID != "12345" {
		t.Errorf("external id = %q, want 12345", r.Sources[0].ExternalID)
	}
	if r.Duration.WholeSeconds() != 180 {
		t.Errorf("Duration = %d, want 180 seconds", r.Duration.WholeSeconds())
	}
	if got := r.Extras.PlaybackCount; got != 999000 {
		t.Errorf("playback_count = %v, want 999000", got)
	}
	if r.Extras.Genre != "Rap" {
		t.Errorf("genre = %v", r.Extras.Genre)
	}
	if r.Extras.LikesCount != 4200 {
		t.Errorf("likes_count = %v", r.Extras.LikesCount)
	}
}

func TestSoundCloudAPIAdapter_Search_Paginates(t *testing.T) {
	var calls int
	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("offset") == "20" {
			_, _ = w.Write([]byte(`{"collection":[{"id":2,"kind":"track","title":"B","user":{"username":"u"}}],"next_href":""}`))
			return
		}
		var b strings.Builder
		b.WriteString(`{"collection":[`)
		for i := 0; i < 20; i++ {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(`{"id":1,"kind":"track","title":"A","user":{"username":"u"}}`)
		}
		b.WriteString(`],"next_href":"` + scAPIOrigin + `/search/tracks?q=x&offset=20"}`)
		_, _ = w.Write([]byte(b.String()))
	})

	a := newTestSoundCloudAPI(t, api, nil)
	results, err := a.Search(t.Context(), "x", contracttest.TrackKinds())
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	if calls != 2 {
		t.Errorf("expected 2 page fetches, got %d", calls)
	}
	if len(results) != 21 {
		t.Errorf("expected 21 results across 2 pages, got %d", len(results))
	}
}

func TestSoundCloudAPIAdapter_Search_RejectsForeignHostNextHref(t *testing.T) {
	var foreignHits int
	var leakedClientID string
	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Host == "foreign.example" {
			foreignHits++
			leakedClientID = r.URL.Query().Get("client_id")
			_, _ = w.Write([]byte(`{"collection":[{"id":2,"kind":"track","title":"LEAK","user":{"username":"u"}}],"next_href":""}`))
			return
		}
		var b strings.Builder
		b.WriteString(`{"collection":[`)
		for i := 0; i < 20; i++ {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(`{"id":1,"kind":"track","title":"A","user":{"username":"u"}}`)
		}
		b.WriteString(`],"next_href":"https://foreign.example/search/tracks?q=x&offset=20"}`)
		_, _ = w.Write([]byte(b.String()))
	})

	a := newTestSoundCloudAPI(t, api, nil)
	results, err := a.Search(t.Context(), "x", contracttest.TrackKinds())
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	if foreignHits != 0 {
		t.Errorf("adapter followed provider-controlled next_href to a foreign host %d time(s), leaking client_id %q", foreignHits, leakedClientID)
	}
	if len(results) != 20 {
		t.Errorf("expected pagination to stop at 20 first-page results, got %d", len(results))
	}
}

func TestSoundCloudAPIAdapter_AuthFailure_ReResolvesClientID(t *testing.T) {
	const refreshedClientID = "abcdefghijklmnopqrstuvwxyz012345"
	var searchCalls, bundleFetches int
	a := newSoundCloudAdapter(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/":
			_, _ = w.Write([]byte(scFixtureHome))
		case strings.HasPrefix(r.URL.Path, "/assets/"):
			bundleFetches++
			id := scFixtureClientID
			if bundleFetches > 1 {
				id = refreshedClientID
			}
			_, _ = w.Write([]byte(`x=1,client_id:"` + id + `",y=2`))
		case r.URL.Query().Get("client_id") != refreshedClientID:
			searchCalls++
			w.WriteHeader(http.StatusUnauthorized)
		default:
			searchCalls++
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"collection":[{"id":9,"kind":"track","title":"OK","user":{"username":"u"}}],"next_href":""}`))
		}
	}, nil)

	results, err := a.Search(t.Context(), "q", contracttest.TrackKinds())
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	if searchCalls != 2 || bundleFetches != 2 {
		t.Errorf("search calls = %d, bundle fetches = %d; want a re-scrape and one retry after the 401 (2, 2)", searchCalls, bundleFetches)
	}
	if len(results) != 1 || results[0].Title != "OK" {
		t.Fatalf("expected retried success, got %+v", results)
	}
}

func TestSoundCloudAPIAdapter_FallsBackOnResolveFailure(t *testing.T) {
	fb := &recordingFallback{results: []domain.SearchResult{
		memory.NewResult(domain.ResultKindTrack, "from yt-dlp"),
	}}
	a := newSoundCloudAdapter(t, scHomeDown, fb)

	results, err := a.Search(t.Context(), "q", contracttest.TrackKinds())
	if err != nil {
		t.Fatalf("expected fallback success, got error: %v", err)
	}
	if !fb.called {
		t.Error("expected fallback to be invoked")
	}
	if len(results) != 1 || results[0].Title != "from yt-dlp" {
		t.Fatalf("expected fallback results, got %+v", results)
	}
}

func TestSoundCloudAPIAdapter_NoFallback_ReturnsError(t *testing.T) {
	a := newSoundCloudAdapter(t, scHomeDown, nil)

	_, err := a.Search(t.Context(), "q", contracttest.TrackKinds())
	if err == nil {
		t.Fatal("expected error when resolution fails and no fallback set")
	}
}

func searchEndpointsAnswering(t *testing.T, usersBody, tracksBody string) http.HandlerFunc {
	t.Helper()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasPrefix(r.URL.Path, "/search/users"):
			_, _ = w.Write([]byte(usersBody))
		case strings.HasPrefix(r.URL.Path, "/search/tracks"):
			_, _ = w.Write([]byte(tracksBody))
		default:
			t.Errorf("unexpected path %q", r.URL.Path)
		}
	})
}

func TestSoundCloudAPIAdapter_ResolveArtwork(t *testing.T) {
	api := searchEndpointsAnswering(t,
		`{"collection":[{"id":1,"kind":"user","username":"Underground Artist",
				"avatar_url":"https://i1.sndcdn.com/avatars-z-large.jpg"}]}`,
		`{"collection":[{"id":2,"kind":"track","title":"Leak (Official Audio)",
				"artwork_url":"https://i1.sndcdn.com/artworks-q-large.jpg","user":{"username":"Some Artist"}}],"next_href":""}`)
	a := newTestSoundCloudAPI(t, api, nil)

	got, err := a.Resolve(t.Context(), domain.ResultKindArtist, "Underground Artist", "", "")
	if err != nil {
		t.Fatalf("Resolve(artist) error: %v", err)
	}
	if got != "https://i1.sndcdn.com/avatars-z-t500x500.jpg" {
		t.Errorf("artist artwork = %q", got)
	}

	got, err = a.Resolve(t.Context(), domain.ResultKindTrack, "Leak", "Some Artist", "")
	if err != nil {
		t.Fatalf("Resolve(track) error: %v", err)
	}
	if got != "https://i1.sndcdn.com/artworks-q-t500x500.jpg" {
		t.Errorf("track artwork = %q", got)
	}
}

func TestSoundCloudAPIAdapter_ResolveArtwork_RejectsUnrelatedUpload(t *testing.T) {
	api := searchEndpointsAnswering(t,
		`{"collection":[{"id":4,"kind":"user","username":"Unrelated Person",
				"avatar_url":"https://i1.sndcdn.com/avatars-a-large.jpg"}]}`,
		`{"collection":[{"id":3,"kind":"track","title":"Some Other Song",
				"artwork_url":"https://i1.sndcdn.com/artworks-a-large.jpg","user":{"username":"Random Uploader"}}],
				"next_href":""}`)
	a := newTestSoundCloudAPI(t, api, nil)

	got, err := a.Resolve(t.Context(), domain.ResultKindTrack, "No Idea", "Don Toliver", "")
	if err != nil {
		t.Fatalf("Resolve(track) error: %v", err)
	}
	if got != "" {
		t.Errorf("unrelated upload accepted as track artwork: %q", got)
	}

	got, err = a.Resolve(t.Context(), domain.ResultKindArtist, "Don Toliver", "", "")
	if err != nil {
		t.Fatalf("Resolve(artist) error: %v", err)
	}
	if got != "" {
		t.Errorf("unrelated user accepted as artist artwork: %q", got)
	}
}

func TestSoundCloudAPIAdapter_ResolveArtwork_AcceptsUploaderCreditedInTitle(t *testing.T) {
	api := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"collection":[{"id":5,"kind":"track","title":"Don Toliver - No Idea",
			"artwork_url":"https://i1.sndcdn.com/artworks-b-large.jpg","user":{"username":"leakvault"}}],
			"next_href":""}`))
	})
	a := newTestSoundCloudAPI(t, api, nil)

	got, err := a.Resolve(t.Context(), domain.ResultKindTrack, "No Idea", "Don Toliver", "")
	if err != nil {
		t.Fatalf("Resolve(track) error: %v", err)
	}
	if got != "https://i1.sndcdn.com/artworks-b-t500x500.jpg" {
		t.Errorf("track artwork = %q", got)
	}
}

func TestSoundCloudAPIAdapter_ResolveArtwork_MissReturnsEmpty(t *testing.T) {
	api := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"collection":[],"next_href":""}`))
	})
	a := newTestSoundCloudAPI(t, api, nil)

	got, err := a.Resolve(t.Context(), domain.ResultKindTrack, "Nothing Here", "", "")
	if err != nil || got != "" {
		t.Fatalf("expected empty+nil on miss, got %q / %v", got, err)
	}
}

func TestSoundCloudAPIAdapter_Resolve_SearchErrorIsUnavailable(t *testing.T) {
	api := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})
	a := newTestSoundCloudAPI(t, api, nil)

	got, err := a.Resolve(t.Context(), domain.ResultKindTrack, "Nothing Here", "", "")
	if !errors.Is(err, domain.ErrArtworkUnavailable) {
		t.Fatalf("Resolve on search failure = %v, want discovery.ErrArtworkUnavailable", err)
	}
	if got != "" {
		t.Errorf("got = %q, want empty on search failure", got)
	}
}

func TestSoundCloudAPIAdapter_ArtistContent(t *testing.T) {
	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/users/659062284/toptracks":
			_, _ = w.Write([]byte(`{"collection":[
				{"id":1,"kind":"track","title":"Yale","user":{"username":"Ken Carson"}},
				{"id":2,"kind":"track","title":"Vampire Hour","user":{"username":"Ken Carson"}}
			],"next_href":null}`))
		case "/users/659062284/albums":
			_, _ = w.Write([]byte(`{"collection":[
				{"id":9,"kind":"playlist","title":"More Chaos","set_type":"album","user":{"username":"Ken Carson"}}
			]}`))
		case "/users/659062284/tracks":
			_, _ = w.Write([]byte(`{"collection":[]}`))
		default:
			t.Errorf("unexpected path %q", r.URL.Path)
		}
	})
	a := newTestSoundCloudAPI(t, api, nil)

	tracks, err := a.GetArtistTopTracks(t.Context(), domain.ProviderSoundCloud, "659062284")
	if err != nil {
		t.Fatalf("GetArtistTopTracks error: %v", err)
	}
	if len(tracks) != 2 || tracks[0].Title != "Yale" || tracks[0].Kind != domain.ResultKindTrack {
		t.Fatalf("unexpected top tracks: %+v", tracks)
	}

	albums, err := a.GetArtistAlbums(t.Context(), domain.ProviderSoundCloud, "659062284")
	if err != nil {
		t.Fatalf("GetArtistAlbums error: %v", err)
	}
	if len(albums) != 1 || albums[0].Title != "More Chaos" || albums[0].Kind != domain.ResultKindAlbum {
		t.Fatalf("unexpected albums: %+v", albums)
	}
	if albums[0].RecordType != "album" {
		t.Errorf("album record_type = %v", albums[0].RecordType)
	}
}

func TestSoundCloudAPIAdapter_ScrapesTheClientIDOnceAndReusesIt(t *testing.T) {
	const resolved = "resolvedclientid0000000000000000"
	var homeCalls int
	var sent []string
	a := newSoundCloudAdapter(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/":
			homeCalls++
			_, _ = w.Write([]byte(`<script crossorigin src="https://a-v2.sndcdn.com/assets/0-aaa.js"></script>` +
				`<script crossorigin src="https://a-v2.sndcdn.com/assets/9-zzz.js"></script>`))
		case strings.HasPrefix(r.URL.Path, "/assets/"):
			_, _ = w.Write([]byte(`window.__sc={a:1},client_id:"` + resolved + `",b:2`))
		default:
			sent = append(sent, r.URL.Query().Get("client_id"))
			_, _ = w.Write([]byte(`{"collection":[],"next_href":""}`))
		}
	}, nil)

	for range 2 {
		if _, err := a.Search(t.Context(), "q", contracttest.TrackKinds()); err != nil {
			t.Fatalf("Search: %v", err)
		}
	}
	if homeCalls != 1 {
		t.Errorf("homepage scraped %d times, want once", homeCalls)
	}
	if len(sent) != 2 || sent[0] != resolved || sent[1] != resolved {
		t.Errorf("client_id sent = %v, want the scraped id on both searches", sent)
	}
}

func TestSoundCloudAPIAdapter_Search_UpgradesArtworkToTheLargestSize(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"large to 500", "https://i1.sndcdn.com/artworks-abc-large.jpg", "https://i1.sndcdn.com/artworks-abc-t500x500.jpg"},
		{"empty stays empty", "", ""},
		{"no large variant untouched", "https://i1.sndcdn.com/artworks-abc-t300x300.jpg", "https://i1.sndcdn.com/artworks-abc-t300x300.jpg"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := newTestSoundCloudAPI(t, func(w http.ResponseWriter, _ *http.Request) {
				_, _ = fmt.Fprintf(w, `{"collection":[{"id":1,"kind":"track","title":"T","artwork_url":%q,"user":{"username":"u"}}],"next_href":""}`, tt.in)
			}, nil)
			results, err := a.Search(t.Context(), "q", contracttest.TrackKinds())
			if err != nil || len(results) != 1 {
				t.Fatalf("Search = (%d results, %v), want 1 track", len(results), err)
			}
			if results[0].ImageURL != tt.want {
				t.Errorf("ImageURL = %q, want %q", results[0].ImageURL, tt.want)
			}
		})
	}
}

type recordingFallback struct {
	called  bool
	results []domain.SearchResult
}

func (f *recordingFallback) Search(_ context.Context, _ string, _ map[domain.ResultKind]bool) ([]domain.SearchResult, error) {
	f.called = true
	return f.results, nil
}

func TestSoundCloud_GetAlbumTracks_transientPlaylistErrorPropagates(t *testing.T) {
	var trackFetches atomic.Int64
	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/playlists/500"):
			w.WriteHeader(http.StatusInternalServerError)
		case strings.HasPrefix(r.URL.Path, "/tracks/500"):
			trackFetches.Add(1)
			_, _ = w.Write([]byte(`{"id":500,"kind":"track","title":"Unrelated Track","user":{"username":"Someone"}}`))
		default:
			t.Errorf("unexpected path %q", r.URL.Path)
		}
	})
	a := newTestSoundCloudAPI(t, api, nil)

	tracks, err := a.GetAlbumTracks(t.Context(), domain.ProviderSoundCloud, "500")
	if err == nil {
		t.Fatalf("expected an error on a 500 playlist fetch, got tracks: %+v", tracks)
	}
	if trackFetches.Load() != 0 {
		t.Errorf("track-id fallback fired on a transient error — would return an unrelated tracklist")
	}
}

func TestSoundCloudAPIAdapter_Search_capsEmptyPageWalk(t *testing.T) {
	const maxPages = 5
	var requests atomic.Int64
	a := newTestSoundCloudAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		_, _ = w.Write([]byte(`{"collection":[],"next_href":"` + scAPIOrigin + `/search/tracks?offset=next"}`))
	}, nil)

	results, err := a.Search(t.Context(), "query", contracttest.TrackKinds())
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(results) != 0 {
		t.Errorf("results = %d, want 0", len(results))
	}
	if got := requests.Load(); got != maxPages {
		t.Errorf("requests = %d, want %d (page cap must stop the empty-page spin)", got, maxPages)
	}
}

type ignoreDoneContext struct {
	cancelled *atomic.Bool
}

func (ignoreDoneContext) Deadline() (time.Time, bool) { return time.Time{}, false }

func (ignoreDoneContext) Done() <-chan struct{} { return nil }

func (c ignoreDoneContext) Err() error {
	if c.cancelled.Load() {
		return context.Canceled
	}
	return nil
}

func (ignoreDoneContext) Value(any) any { return nil }

func TestSoundCloudAPIAdapter_Search_cancelledAfterFirstPageReturnsPartialSuccess(t *testing.T) {
	var cancelled atomic.Bool
	var requests atomic.Int64
	a := newTestSoundCloudAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		if requests.Add(1) == 1 {
			_, _ = w.Write([]byte(`{"collection":[{"id":1,"kind":"track","title":"Page One","user":{"username":"Che"}}],"next_href":"` + scAPIOrigin + `/search/tracks?offset=next"}`))
			cancelled.Store(true)
			return
		}
		t.Error("no request expected after the context is cancelled")
	}, nil)

	results, err := a.Search(ignoreDoneContext{cancelled: &cancelled}, "query", contracttest.TrackKinds())
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(results) != 1 {
		t.Errorf("results = %d, want 1 (the page gathered before cancellation)", len(results))
	}
}

func TestSoundCloudAPIAdapter_Search_capsAtMaxResults(t *testing.T) {
	const pageSize, maxResults = 20, 40
	var pages int
	a := newTestSoundCloudAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		pages++
		items := make([]string, pageSize)
		for i := range items {
			items[i] = fmt.Sprintf(`{"id": %d, "kind": "track", "title": "T%d", "user": {"username": "U"}}`,
				pages*1000+i, i)
		}
		_, _ = w.Write([]byte(`{"collection":[` + strings.Join(items, ",") + `],"next_href":"` +
			scAPIOrigin + `/search/tracks?offset=next"}`))
	}, nil)

	results, err := a.Search(t.Context(), "prolific", contracttest.TrackKinds())
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(results) != maxResults {
		t.Errorf("results = %d, want the %d cap", len(results), maxResults)
	}
	if pages != maxResults/pageSize {
		t.Errorf("pages fetched = %d, want %d (stop as soon as the cap is reached)", pages, maxResults/pageSize)
	}
}

func TestSoundCloud_GetArtistAlbums_singleReleaseDatePrefersReleaseThenDisplayThenCreated(t *testing.T) {
	tests := []struct {
		name                            string
		release, display, created, want string
	}{
		{"release wins", "2020-01-01", "2020-02-02", "2020-03-03", "2020-01-01"},
		{"display fallback", "", "2020-02-02", "2020-03-03", "2020-02-02"},
		{"created fallback", "", "  ", "2020-03-03", "2020-03-03"},
		{"all empty", "", "", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tracks := fmt.Sprintf(`{"collection":[{"id":99,"kind":"track","title":"Single","user":{"username":"Che"},`+
				`"release_date":%q,"display_date":%q,"created_at":%q}]}`, tt.release, tt.display, tt.created)
			a := newTestSoundCloudAPI(t, scSinglesAPI(t, `{"collection":[]}`, func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(tracks))
			}), nil)

			albums, err := a.GetArtistAlbums(t.Context(), domain.ProviderSoundCloud, "909010162")
			if err != nil || len(albums) != 1 {
				t.Fatalf("GetArtistAlbums = (%+v, %v), want the one standalone single", albums, err)
			}
			if albums[0].ReleaseDate != tt.want {
				t.Errorf("ReleaseDate = %q, want %q", albums[0].ReleaseDate, tt.want)
			}
		})
	}
}

func TestSoundCloud_GetArtistAlbums_mapsAStandaloneSingleAndSkipsUnusableTracks(t *testing.T) {
	const tracksJSON = `{"collection":[
		{"id":99,"kind":"track","title":"14 HAHAHA LOL","genre":"rage","display_date":"2026-07-20T00:00:00Z","user":{"username":"Che"}},
		{"id":1,"kind":"playlist","title":"X"},
		{"id":2,"kind":"track","title":"  "},
		{"kind":"track","title":"No ID"}
	]}`
	a := newTestSoundCloudAPI(t, scSinglesAPI(t, `{"collection":[]}`, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(tracksJSON))
	}), nil)

	albums, err := a.GetArtistAlbums(t.Context(), domain.ProviderSoundCloud, "909010162")
	if err != nil {
		t.Fatalf("GetArtistAlbums: %v", err)
	}
	if len(albums) != 1 {
		t.Fatalf("albums = %+v, want only the usable single (a non-track kind, a blank title and a zero id are skipped)", albums)
	}
	r := albums[0]
	if r.Kind != domain.ResultKindAlbum || r.RecordType != "single" || r.TrackCount != 1 {
		t.Errorf("result = %+v, want an album-kind single with one track", r)
	}
	if r.ReleaseDate != "2026-07-20T00:00:00Z" {
		t.Errorf("ReleaseDate = %q, want display_date fallback", r.ReleaseDate)
	}
	if r.Extras.Genre != "rage" {
		t.Errorf("genre = %v", r.Extras.Genre)
	}
}

func TestSoundCloudAPIAdapter_GetRelatedTracks_MapsCollection(t *testing.T) {
	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/tracks/12345/related" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		if r.URL.Query().Get("client_id") == "" {
			t.Error("expected client_id query param")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"collection":[
			{"id":555,"kind":"track","title":"Fell In Love","permalink_url":"https://soundcloud.com/x/fell-in-love",
			 "duration":150000,"genre":"Rap","playback_count":12000,"user":{"username":"Lil Tecca"}},
			{"id":556,"kind":"track","title":"Collab Leak","user":{"username":"Ken Carson"}},
			{"id":0,"title":"skip — no id"},
			{"id":7,"kind":"playlist","title":"skip — not a track"}
		]}`))
	})

	a := newTestSoundCloudAPI(t, api, nil)
	results, err := a.GetRelatedTracks(t.Context(), domain.ProviderSoundCloud, "12345")
	if err != nil {
		t.Fatalf("GetRelatedTracks error: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 mapped tracks (others skipped), got %d", len(results))
	}

	first := results[0]
	if first.Kind != domain.ResultKindTrack {
		t.Errorf("kind = %v, want track", first.Kind)
	}
	if first.Title != "Fell In Love" || first.Subtitle != "Lil Tecca" {
		t.Errorf("first mapped wrong: %+v", first)
	}
	if len(first.Sources) != 1 ||
		first.Sources[0].Provider != domain.ProviderSoundCloud ||
		first.Sources[0].ExternalID != "555" {
		t.Errorf("source not soundcloud/555: %+v", first.Sources)
	}
	if first.Extras.Genre != "Rap" {
		t.Errorf("genre extra missing: %+v", first.Extras)
	}
	if got := first.Extras.PlaybackCount; got != int64(12000) {
		t.Errorf("playback_count = %v (%T), want int64 12000", got, got)
	}
}

func TestSoundCloudAPIAdapter_GetRelatedTracks_Empty(t *testing.T) {
	api := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"collection":[]}`))
	})

	a := newTestSoundCloudAPI(t, api, nil)
	results, err := a.GetRelatedTracks(t.Context(), domain.ProviderSoundCloud, "999")
	if err != nil {
		t.Fatalf("GetRelatedTracks error: %v", err)
	}
	if len(results) != 0 {
		t.Fatalf("expected empty result set, got %d", len(results))
	}
}

func TestSoundCloud_GetArtistAlbums_singlesFailureLogsAWarningNamingTheUser(t *testing.T) {
	buf := contracttest.CaptureDefaultLog(t)
	a := newTestSoundCloudAPI(t, scSinglesAPI(t, scEmptyClipAlbumsJSON, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}), nil)

	if _, err := a.GetArtistAlbums(t.Context(), domain.ProviderSoundCloud, "909010162"); err != nil {
		t.Fatalf("GetArtistAlbums: %v", err)
	}

	var event string
	for _, line := range strings.Split(buf.String(), "\n") {
		if strings.Contains(line, `"msg":"soundcloud.singles_skipped"`) {
			event = line
		}
	}
	if event == "" {
		t.Fatalf("no soundcloud.singles_skipped log event; log was:\n%s", buf.String())
	}
	if !strings.Contains(event, `"level":"WARN"`) {
		t.Errorf("soundcloud.singles_skipped = %s, want level WARN", event)
	}
	if !strings.Contains(event, `"soundcloud_user_id":"909010162"`) && !strings.Contains(event, `"soundcloud_user_id":909010162`) {
		t.Errorf("soundcloud.singles_skipped = %s, want soundcloud_user_id 909010162", event)
	}
	if !strings.Contains(event, `"error":"`) || strings.Contains(event, `"error":""`) {
		t.Errorf("soundcloud.singles_skipped = %s, want a non-empty error", event)
	}
}

func TestSoundCloud_GetArtistAlbums_malformedSinglesBodyStillReturnsPlaylistAlbums(t *testing.T) {
	a := newTestSoundCloudAPI(t, scSinglesAPI(t, scEmptyClipAlbumsJSON, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"collection":[{"id":`))
	}), nil)

	albums, err := a.GetArtistAlbums(t.Context(), domain.ProviderSoundCloud, "909010162")
	if err != nil {
		t.Fatalf("GetArtistAlbums: %v", err)
	}
	if len(albums) != 1 || albums[0].Title != "Empty Clip" {
		t.Fatalf("albums = %+v, want just the playlist EP despite the singles body being malformed", albums)
	}
}

func TestSoundCloud_GetArtistAlbums_playlistsFailureIsStillAnError(t *testing.T) {
	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/albums"):
			w.WriteHeader(http.StatusInternalServerError)
		case strings.HasSuffix(r.URL.Path, "/tracks"):
			_, _ = w.Write([]byte(`{"collection":[{"id":99,"kind":"track","title":"14 HAHAHA LOL","user":{"username":"Che"}}]}`))
		case strings.HasSuffix(r.URL.Path, "/resolve"):
			_, _ = w.Write([]byte(`{"id":909010162,"kind":"user","username":"Che","permalink_url":"https://soundcloud.com/che"}`))
		default:
			t.Errorf("unexpected path %q", r.URL.Path)
		}
	})
	a := newTestSoundCloudAPI(t, api, nil)

	albums, err := a.GetArtistAlbums(t.Context(), domain.ProviderSoundCloud, "909010162")
	if err == nil {
		t.Fatalf("GetArtistAlbums with playlists answering 500 = (%+v, nil), want an error", albums)
	}
}

func TestSoundCloudAPIAdapter_Resolve_ProviderFailureIsUnavailable(t *testing.T) {
	for name, handler := range contracttest.ArtworkFailureHandlers() {
		t.Run(name, func(t *testing.T) {
			a := newTestSoundCloudAPI(t, handler, nil)

			url, err := a.Resolve(t.Context(), domain.ResultKindTrack, "Creep", "Radiohead", "")
			if url != "" || !errors.Is(err, domain.ErrArtworkUnavailable) {
				t.Fatalf("Resolve on %s = (%q, %v), want (\"\", ErrArtworkUnavailable)", name, url, err)
			}
			if !strings.Contains(err.Error(), "soundcloud") {
				t.Errorf("err = %q, want it to name the soundcloud source", err)
			}
		})
	}
}

func TestSoundCloudAPIAdapter_Resolve_VerifiedMissIsEmptyWithoutError(t *testing.T) {
	for name, handler := range contracttest.ArtworkVerifiedMissHandlers() {
		t.Run(name, func(t *testing.T) {
			a := newTestSoundCloudAPI(t, handler, nil)

			url, err := a.Resolve(t.Context(), domain.ResultKindTrack, "Creep", "Radiohead", "")
			if url != "" || err != nil {
				t.Errorf("Resolve on %s = (%q, %v), want (\"\", nil)", name, url, err)
			}
		})
	}
}

func TestSoundCloudAPIAdapter_Resolve_CancelledMidRequestIsUnavailable(t *testing.T) {
	srv, ctx := contracttest.CancelMidRequestServer(t)
	a := newTestSoundCloudAPI(t, srv.Config.Handler.ServeHTTP, nil)

	url, err := a.Resolve(ctx, domain.ResultKindTrack, "Creep", "Radiohead", "")
	if url != "" || !errors.Is(err, domain.ErrArtworkUnavailable) || !errors.Is(err, context.Canceled) {
		t.Errorf("Resolve cancelled mid-request = (%q, %v), want ErrArtworkUnavailable wrapping context.Canceled", url, err)
	}
}

func TestSoundCloudAPIAdapter_Resolve_AlreadyCancelledContextIsUnavailableNotAMiss(t *testing.T) {
	api := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"collection":[],"next_href":""}`))
	})
	a := newTestSoundCloudAPI(t, api, nil)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	url, err := a.Resolve(ctx, domain.ResultKindTrack, "Creep", "Radiohead", "")
	if url != "" || !errors.Is(err, domain.ErrArtworkUnavailable) {
		t.Errorf("Resolve with a cancelled context = (%q, %v), want (\"\", ErrArtworkUnavailable)", url, err)
	}
}

func inMemorySoundCloudAdapter(t testing.TB, site http.HandlerFunc) *soundcloud.SoundCloudAPIAdapter {
	client := &http.Client{Transport: contracttest.FakeRoundTripper{Fn: func(r *http.Request) (*http.Response, error) {
		rec := httptest.NewRecorder()
		site(rec, r)
		res := rec.Result()
		res.Request = r
		return res, nil
	}}}
	return mustSoundCloudAPI(t, client, soundcloud.NoFallback{})
}

func TestSoundCloudAPIAdapter_ConcurrentSearchesShareOneScrape(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const scraped = "abcdefabcdefabcdefabcdefabcdef12"
		var homeHits, wrongID atomic.Int32
		release := make(chan struct{})
		a := inMemorySoundCloudAdapter(t, func(w http.ResponseWriter, r *http.Request) {
			switch {
			case strings.HasSuffix(r.URL.Path, ".js"):
				_, _ = w.Write([]byte(`client_id:"` + scraped + `"`))
			case r.URL.Path == "/":
				homeHits.Add(1)
				<-release
				_, _ = w.Write([]byte(scFixtureHome))
			default:
				if r.URL.Query().Get("client_id") != scraped {
					wrongID.Add(1)
				}
				_, _ = w.Write([]byte(`{"collection":[],"next_href":""}`))
			}
		})

		const callers = 8
		wg := timingtest.NewGroup(t)
		for range callers {
			wg.Go(t.Context(), func() {
				if _, err := a.Search(t.Context(), "q", contracttest.TrackKinds()); err != nil {
					t.Errorf("Search: %v", err)
				}
			})
		}
		synctest.Wait()
		scrapesInFlight := homeHits.Load()
		close(release)
		wg.Wait()

		assertOneScrape(t, scrapesInFlight, homeHits.Load(), wrongID.Load(), callers)
	})
}

func assertOneScrape(t *testing.T, scrapesInFlight, homeHits, wrongID int32, callers int) {
	t.Helper()
	if scrapesInFlight != 1 {
		t.Errorf("homepage scraped %d times while %d searches waited on it, want 1 (singleflight)", scrapesInFlight, callers)
	}
	if homeHits != 1 {
		t.Errorf("homepage scraped %d times for %d concurrent searches, want 1", homeHits, callers)
	}
	if wrongID != 0 {
		t.Errorf("%d searches sent a client_id other than the scraped one", wrongID)
	}
}

func TestSoundCloudAPIAdapter_LateAuthFailureOnTheOldClientIDKeepsTheRefreshedOne(t *testing.T) {
	const refreshed = "abcdefghijklmnopqrstuvwxyz012345"
	var bundleFetches, staleRequests atomic.Int32
	secondStale, refreshedServed := make(chan struct{}), make(chan struct{})
	var served sync.Once
	a := newSoundCloudAdapter(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/":
			_, _ = w.Write([]byte(scFixtureHome))
		case strings.HasPrefix(r.URL.Path, "/assets/"):
			id := scFixtureClientID
			if bundleFetches.Add(1) > 1 {
				id = refreshed
			}
			_, _ = w.Write([]byte(`client_id:"` + id + `"`))
		case r.URL.Query().Get("client_id") == refreshed:
			_, _ = w.Write([]byte(`{"collection":[],"next_href":""}`))
			served.Do(func() { close(refreshedServed) })
		default:
			holdStaleRequest(t, staleRequests.Add(1), secondStale, refreshedServed)
			w.WriteHeader(http.StatusUnauthorized)
		}
	}, nil)

	wg := timingtest.NewGroup(t)
	for range 2 {
		wg.Go(t.Context(), func() {
			if _, err := a.Search(t.Context(), "q", contracttest.TrackKinds()); err != nil {
				t.Errorf("Search: %v", err)
			}
		})
	}
	wg.Wait()

	if got := bundleFetches.Load(); got != 2 {
		t.Errorf("bundle fetched %d times, want 2: the late 401 on the old client_id must not drop the refreshed one", got)
	}
}

func holdStaleRequest(t *testing.T, n int32, secondStale, refreshedServed chan struct{}) {
	t.Helper()
	switch n {
	case 1:
		awaitRelease(t, secondStale, "the first stale request waits for the second")
	case 2:
		close(secondStale)
		awaitRelease(t, refreshedServed, "the second stale request waits for the refreshed id to be served")
	}
}

func awaitRelease(t *testing.T, ch <-chan struct{}, what string) {
	t.Helper()
	select {
	case <-ch:
	case <-timingtest.After(5 * time.Second):
		t.Errorf("never released: %s", what)
	}
}

func TestChainedArtworkResolver_NextProviderStillReturnsArtworkAfterAProviderFails(t *testing.T) {
	failing := func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Retry-After", "1")
		w.WriteHeader(http.StatusTooManyRequests)
	}
	healthy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"artists":[{"idArtist":"1","strArtist":"sombr","strArtistThumb":"https://img.example/sombr.jpg"}]}`))
	}))
	defer healthy.Close()

	for name, broken := range map[string]ports.ArtworkLookup{"soundcloud": newTestSoundCloudAPI(t, failing, nil)} {
		t.Run(name, func(t *testing.T) {
			chain := artworkfallback.NewChainedArtworkLookup(broken, theaudiodb.New(contracttest.NewClient(healthy.URL), "k"))
			url, source, err := chain.ResolveTagged(t.Context(), domain.ResultKindArtist, "sombr", "", "")
			if err != nil {
				t.Fatalf("ResolveTagged after %s fails = (%q, %q, %v), want no error", name, url, source, err)
			}
			if url != "https://img.example/sombr.jpg" || source != "theaudiodb" {
				t.Errorf("ResolveTagged after %s fails = (%q, %q), want (%q, %q)", name, url, source, "https://img.example/sombr.jpg", "theaudiodb")
			}
		})
	}
}

func TestChainedArtworkResolver_MissAfterAProviderFailsIsDegradedAndUnavailable(t *testing.T) {
	failing := func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}

	for name, broken := range map[string]ports.ArtworkLookup{"soundcloud": newTestSoundCloudAPI(t, failing, nil)} {
		t.Run(name, func(t *testing.T) {
			chain := artworkfallback.NewChainedArtworkLookup(broken, &memory.ArtworkLookup{})
			url, _, err := chain.ResolveTagged(t.Context(), domain.ResultKindArtist, "sombr", "", "")
			if url != "" || !errors.Is(err, domain.ErrArtworkDegraded) || !errors.Is(err, domain.ErrArtworkUnavailable) {
				t.Errorf("ResolveTagged after %s fails then a miss = (%q, %v), want ErrArtworkDegraded and ErrArtworkUnavailable", name, url, err)
			}
			if !ports.IsUnverifiedArtworkMiss(url, err) {
				t.Error("IsUnverifiedArtworkMiss = false, want true so the miss is not negative-cached")
			}
		})
	}
}

func TestSoundCloudDiscographyLive(t *testing.T) {
	if dbtest.Getenv("SC_LIVE") != "1" {
		t.Skip("set SC_LIVE=1")
	}
	a := mustSoundCloudAPI(t, &http.Client{Timeout: 20 * time.Second}, soundcloud.NoFallback{})
	ctx := t.Context()

	albums, err := a.GetArtistAlbums(ctx, domain.ProviderSoundCloud, "che")
	if err != nil {
		t.Fatalf("GetArtistAlbums(handle): %v", err)
	}
	var singles int
	var has14 bool
	for _, r := range albums {
		if r.RecordType == "single" {
			singles++
		}
		has14 = has14 || r.Title == "14 HAHAHA LOL"
	}
	eps := len(albums) - singles
	t.Logf("discography: %d total (%d playlists/EPs, %d standalone singles); '14 HAHAHA LOL' present=%v",
		len(albums), eps, singles, has14)
	if !has14 {
		t.Errorf("expected the standalone single '14 HAHAHA LOL' in the discography")
	}
	if singles == 0 {
		t.Errorf("expected standalone singles, got none")
	}
}

func TestSoundCloudAlbumTracksLive(t *testing.T) {
	if dbtest.Getenv("SC_LIVE") != "1" {
		t.Skip("set SC_LIVE=1")
	}
	a := mustSoundCloudAPI(t, &http.Client{Timeout: 20 * time.Second}, soundcloud.NoFallback{})
	ctx := t.Context()

	albums, err := a.GetArtistAlbums(ctx, domain.ProviderSoundCloud, "che")
	if err != nil {
		t.Fatalf("GetArtistAlbums: %v", err)
	}
	singleID, epID := liveSingleAndEPIDs(albums)
	if singleID == "" {
		t.Fatal("did not find '14 HAHAHA LOL' to test")
	}

	single, err := a.GetAlbumTracks(ctx, domain.ProviderSoundCloud, string(singleID))
	if err != nil {
		t.Fatalf("GetAlbumTracks(single): %v", err)
	}
	t.Logf("single %s -> %d track(s); first %q", singleID, len(single), titleOf(single))
	if len(single) != 1 || single[0].Title != "14 HAHAHA LOL" {
		t.Errorf("single tracklist = %+v, want just [14 HAHAHA LOL]", single)
	}

	assertLiveEPHasTracks(t, a, epID)
}

func liveSingleAndEPIDs(albums []domain.SearchResult) (singleID, epID domain.ProviderExternalID) {
	for _, r := range albums {
		if len(r.Sources) == 0 {
			continue
		}
		if r.Title == "14 HAHAHA LOL" {
			singleID = r.Sources[0].ExternalID
		}
		if r.RecordType == "ep" && epID == "" {
			epID = r.Sources[0].ExternalID
		}
	}
	return singleID, epID
}

func assertLiveEPHasTracks(t *testing.T, a *soundcloud.SoundCloudAPIAdapter, epID domain.ProviderExternalID) {
	t.Helper()
	if epID == "" {
		return
	}
	ep, err := a.GetAlbumTracks(t.Context(), domain.ProviderSoundCloud, string(epID))
	if err != nil {
		t.Fatalf("GetAlbumTracks(ep): %v", err)
	}
	t.Logf("ep %s -> %d track(s); first %q", epID, len(ep), titleOf(ep))
	if len(ep) == 0 {
		t.Errorf("EP tracklist empty")
	}
}

func titleOf(rs []domain.SearchResult) string {
	if len(rs) == 0 {
		return ""
	}
	return rs[0].Title
}
