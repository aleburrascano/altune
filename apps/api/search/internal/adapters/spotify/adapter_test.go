package spotify_test

import (
	"altune/api/search/internal/adapters/spotify"
	"altune/api/search/internal/contracttest"
	"altune/api/search/internal/domain"
	"altune/api/shared/clock"
	"altune/api/shared/dbtest"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const spotifyFixtureResponse = `{
  "data": {
    "searchV2": {
      "tracksV2": {
        "items": [{
          "item": {
            "data": {
              "id": "0VjIjW4GlUZAMYd2vXMi3b",
              "name": "Blinding Lights",
              "uri": "spotify:track:0VjIjW4GlUZAMYd2vXMi3b",
              "duration": {"totalMilliseconds": 200000},
              "contentRating": {"label": "NONE"},
              "albumOfTrack": {
                "id": "4yP0hdKOZPNshxUOjY0cZj",
                "name": "After Hours",
                "uri": "spotify:album:4yP0hdKOZPNshxUOjY0cZj",
                "coverArt": {"sources": [
                  {"url": "https://example.com/64.jpg", "width": 64, "height": 64},
                  {"url": "https://example.com/640.jpg", "width": 640, "height": 640}
                ]}
              },
              "artists": {"items": [{"profile": {"name": "The Weeknd"}, "uri": "spotify:artist:1Xyo4u8uXC1ZmMpatF05PJ"}]}
            }
          }
        }]
      },
      "albumsV2": {
        "items": [{
          "data": {
            "id": "4yP0hdKOZPNshxUOjY0cZj",
            "name": "After Hours",
            "uri": "spotify:album:4yP0hdKOZPNshxUOjY0cZj",
            "type": "ALBUM",
            "coverArt": {"sources": [{"url": "https://example.com/album.jpg", "width": 300, "height": 300}]},
            "artists": {"items": [{"profile": {"name": "The Weeknd"}}]},
            "date": {"year": 2020}
          }
        }]
      },
      "artists": {
        "items": [{
          "data": {
            "id": "1Xyo4u8uXC1ZmMpatF05PJ",
            "uri": "spotify:artist:1Xyo4u8uXC1ZmMpatF05PJ",
            "profile": {"name": "The Weeknd"},
            "visuals": {"avatarImage": {"sources": [{"url": "https://example.com/artist.jpg", "width": 500, "height": 500}]}}
          }
        }]
      }
    }
  }
}`

func TestSpotifyAdapter_MarksEveryReadOnlyPostRetrySafe(t *testing.T) {
	pathfinder := servePathfinder(t, spotifyFixtureResponse)
	tokens := serveTokens(t, tokenEndpoints{})
	marks := &contracttest.PostMarks{Next: spotifyClient(tokens.Server, pathfinder).Transport}
	a := spotify.NewSpotifyAdapter(&http.Client{Transport: marks}, clock.Now)

	if _, err := a.Search(t.Context(), "Blinding Lights", contracttest.AllKinds()); err != nil {
		t.Fatalf("Search: %v", err)
	}
	_, _ = a.GetArtistTopTracks(t.Context(), domain.ProviderSpotify, "artist-1")

	marks.RequireEveryPostMarkedRetrySafe(t, 3)
}

func TestSpotifyAdapter_Search_mapsAllKinds(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer test-access-token" {
			t.Errorf("Authorization = %q, want Bearer test-access-token", got)
		}
		if got := r.Header.Get("client-token"); got != "test-client-token" {
			t.Errorf("client-token = %q, want test-client-token", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(spotifyFixtureResponse))
	}))
	defer srv.Close()

	a := newTestSpotifyAdapter(t, srv)
	results, err := a.Search(t.Context(), "Blinding Lights", contracttest.AllKinds())
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if len(results) != 3 {
		t.Fatalf("results = %d, want 3 (track+album+artist)", len(results))
	}

	byKind := map[domain.ResultKind]domain.SearchResult{}
	for _, r := range results {
		byKind[r.Kind] = r
	}

	track := byKind[domain.ResultKindTrack]
	if track.Title != "Blinding Lights" || track.Subtitle != "The Weeknd" {
		t.Errorf("track = %+v", track)
	}
	if track.Album != "After Hours" {
		t.Errorf("track.Album = %q, want After Hours", track.Album)
	}
	if track.Duration.WholeSeconds() != 200 {
		t.Errorf("track.Duration = %d, want 200", track.Duration.WholeSeconds())
	}
	if track.ImageURL != "https://example.com/640.jpg" {
		t.Errorf("track.ImageURL = %q, want the widest source (640.jpg)", track.ImageURL)
	}
	if len(track.Sources) != 1 || track.Sources[0].ExternalID != "0VjIjW4GlUZAMYd2vXMi3b" {
		t.Errorf("track source = %+v", track.Sources)
	}

	assertSpotifyAlbumAndArtist(t, byKind)
}

func assertSpotifyAlbumAndArtist(t *testing.T, byKind map[domain.ResultKind]domain.SearchResult) {
	t.Helper()
	album := byKind[domain.ResultKindAlbum]
	if len(album.Sources) != 1 || album.Sources[0].ExternalID != "4yP0hdKOZPNshxUOjY0cZj" {
		t.Errorf("album source = %+v", album.Sources)
	}
	if album.Subtitle != "The Weeknd" {
		t.Errorf("album.Subtitle = %q, want The Weeknd (first artist)", album.Subtitle)
	}
	if album.Year != 2020 {
		t.Errorf("album.Year = %d, want 2020", album.Year)
	}
	if album.RecordType != "album" {
		t.Errorf("album RecordType = %v, want %q (type lowercased)", album.RecordType, "album")
	}

	artist := byKind[domain.ResultKindArtist]
	if artist.Title != "The Weeknd" {
		t.Errorf("artist.Title = %q", artist.Title)
	}
}

func TestSpotifyAdapter_Search_graphqlErrorIsSurfaced(t *testing.T) {
	const persistedQueryNotFound = `{"errors":[{"message":"PersistedQueryNotFound"}]}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(persistedQueryNotFound))
	}))
	defer srv.Close()

	a := newTestSpotifyAdapter(t, srv)
	results, err := a.Search(t.Context(), "Blinding Lights", contracttest.AllKinds())
	if err == nil {
		t.Fatalf("Search() error = nil, want a surfaced GraphQL error (got %d results)", len(results))
	}
	if results != nil {
		t.Errorf("results = %+v, want nil on a GraphQL error", results)
	}
}

func TestSpotifyAdapter_Search_explicitFlag(t *testing.T) {
	explicitResponse := `{"data":{"searchV2":{"tracksV2":{"items":[{"item":{"data":{
		"id":"x","name":"Explicit Track","uri":"spotify:track:x",
		"contentRating":{"label":"EXPLICIT"},
		"albumOfTrack":{"id":"a","name":"Album","uri":"spotify:album:a","coverArt":{"sources":[]}},
		"artists":{"items":[{"profile":{"name":"Artist"},"uri":"spotify:artist:a"}]}
	}}}]},"albumsV2":{"items":[]},"artists":{"items":[]}}}}`

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(explicitResponse))
	}))
	defer srv.Close()

	a := newTestSpotifyAdapter(t, srv)
	results, err := a.Search(t.Context(), "x", contracttest.AllKinds())
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if len(results) != 1 || results[0].Explicit == nil || !*results[0].Explicit {
		t.Errorf("results = %+v, want one track with explicit=true", results)
	}
}

func TestSpotifyAdapter_Search_reResolvesSessionOnAuthFailure(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 1 {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if got := r.Header.Get("Authorization"); got != "Bearer fresh-access-token" {
			t.Errorf("Authorization on retry = %q, want the freshly re-resolved token", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(spotifyFixtureResponse))
	}))
	defer srv.Close()
	tokens := serveTokens(t, tokenEndpoints{accessToken: grantAccessInTurn(farFutureExpiry, "stale-token", "fresh-access-token")})

	a := newSpotifyAdapterWithTokens(tokens, srv, clock.Now)
	results, err := a.Search(t.Context(), "Blinding Lights", contracttest.AllKinds())
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if calls != 2 {
		t.Errorf("calls = %d, want 2 (initial 401 then retry after re-resolve)", calls)
	}
	if got := tokens.resolves.Load(); got != 2 {
		t.Errorf("session resolved %d times, want 2 (the 401 drops the cached session)", got)
	}
	if len(results) != 3 {
		t.Errorf("results = %d, want 3", len(results))
	}
}

func TestSpotifyAdapter_Search_filtersByRequestedKinds(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(spotifyFixtureResponse))
	}))
	defer srv.Close()

	a := newTestSpotifyAdapter(t, srv)
	results, err := a.Search(t.Context(), "x", map[domain.ResultKind]bool{domain.ResultKindArtist: true})
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if len(results) != 1 || results[0].Kind != domain.ResultKindArtist {
		t.Errorf("results = %+v, want exactly one artist", results)
	}
}

func TestSpotifyAdapter_Name(t *testing.T) {
	a := spotify.NewSpotifyAdapter((&http.Client{}), clock.Now)
	if got := a.Name(); got != domain.ProviderSpotify {
		t.Errorf("Name() = %v, want %v", got, domain.ProviderSpotify)
	}
}

func TestSpotifyAdapter_Search_resolvesASessionAndSendsBothTokens(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer resolved-token" {
			t.Errorf("Authorization = %q, want Bearer resolved-token", got)
		}
		if got := r.Header.Get("client-token"); got != "resolved-client-token" {
			t.Errorf("client-token = %q, want resolved-client-token", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(spotifyFixtureResponse))
	}))
	defer srv.Close()
	tokens := serveTokens(t, tokenEndpoints{
		accessToken: grantAccess("resolved-token", func() int64 { return farFutureExpiryMs }),
		clientToken: grantClient("resolved-client-token", longClientLifetimeSec),
	})

	if _, err := newSpotifyAdapterWithTokens(tokens, srv, clock.Now).Search(t.Context(), "x", contracttest.AllKinds()); err != nil {
		t.Fatalf("Search() error = %v", err)
	}
}

func TestSpotifyAdapter_Search_fallsBackOnTotpVerExpired(t *testing.T) {
	var seenVersions []string
	tokens := serveTokens(t, tokenEndpoints{accessToken: func(w http.ResponseWriter, r *http.Request) {
		ver := r.URL.Query().Get("totpVer")
		seenVersions = append(seenVersions, ver)
		if ver == "61" {
			writeJSON(w, map[string]any{"error": "totpVerExpired"})
			return
		}
		grantAccess("token-for-"+ver, func() int64 { return farFutureExpiryMs })(w, r)
	}})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer token-for-60" {
			t.Errorf("Authorization = %q, want Bearer token-for-60 (fell back past the expired v61)", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(spotifyFixtureResponse))
	}))
	defer srv.Close()

	if _, err := newSpotifyAdapterWithTokens(tokens, srv, clock.Now).Search(t.Context(), "x", contracttest.AllKinds()); err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if len(seenVersions) < 2 || seenVersions[0] != "61" {
		t.Errorf("seenVersions = %v, want to start with 61 and fall back", seenVersions)
	}
}

func TestSpotifyContentLive_E2E(t *testing.T) {
	if dbtest.Getenv("SPOTIFY_LIVE") != "1" {
		t.Skip("set SPOTIFY_LIVE=1 to run the live Spotify content E2E")
	}
	a := spotify.NewSpotifyAdapter(&http.Client{Timeout: 15 * time.Second}, clock.Now)
	ctx := t.Context()
	const weeknd = "1Xyo4u8uXC1ZmMpatF05PJ"

	albums, err := a.GetArtistAlbums(ctx, domain.ProviderSpotify, weeknd)
	if err != nil {
		t.Fatalf("GetArtistAlbums error = %v", err)
	}
	if len(albums) == 0 {
		t.Fatal("GetArtistAlbums returned 0 albums")
	}
	t.Logf("albums: %d; first: %q date=%q tracks=%d type=%v img=%t url=%q",
		len(albums), albums[0].Title, albums[0].ReleaseDate, albums[0].TrackCount,
		albums[0].RecordType, albums[0].ImageURL != "", albums[0].Sources[0].URL)

	tracks, err := a.GetArtistTopTracks(ctx, domain.ProviderSpotify, weeknd)
	if err != nil {
		t.Fatalf("GetArtistTopTracks error = %v", err)
	}
	if len(tracks) == 0 {
		t.Fatal("GetArtistTopTracks returned 0 tracks")
	}
	t.Logf("topTracks: %d; first: %q by %q dur=%ds img=%t",
		len(tracks), tracks[0].Title, tracks[0].Subtitle, tracks[0].Duration.WholeSeconds(), tracks[0].ImageURL != "")
}

func TestSpotifyAdapter_Search_marksSpotifysTopResult(t *testing.T) {
	withTop := strings.Replace(spotifyFixtureResponse, `"searchV2": {`, `"searchV2": {
      "topResultsV2": {"itemsV2": [
        {"item": {"data": {"__typename": "Artist", "uri": "spotify:artist:1Xyo4u8uXC1ZmMpatF05PJ"}}},
        {"item": {"data": {"__typename": "Track", "uri": "spotify:track:0VjIjW4GlUZAMYd2vXMi3b"}}}
      ]},`, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(withTop))
	}))
	defer srv.Close()

	results, err := newTestSpotifyAdapter(t, srv).Search(t.Context(), "The Weeknd", contracttest.AllKinds())
	if err != nil {
		t.Fatal(err)
	}

	for _, r := range results {
		picked := r.Extras.TopPick
		if want := r.Kind == domain.ResultKindArtist; picked != want {
			t.Errorf("%s %q top pick = %v, want %v (only Spotify's first top result)", r.Kind, r.Title, picked, want)
		}
	}
}

func TestSpotifyAdapter_Search_noTopResultsMarksNothing(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(spotifyFixtureResponse))
	}))
	defer srv.Close()

	results, err := newTestSpotifyAdapter(t, srv).Search(t.Context(), "The Weeknd", contracttest.AllKinds())
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range results {
		if r.Extras.TopPick {
			t.Errorf("%q is marked as a top pick with no top results in the response", r.Title)
		}
	}
}

func TestSpotifyAdapter_Search_skipsTopResultsWeDoNotSearch(t *testing.T) {
	withTop := strings.Replace(spotifyFixtureResponse, `"searchV2": {`, `"searchV2": {
      "topResultsV2": {"itemsV2": [
        {"item": {"data": {"__typename": "Podcast", "uri": "spotify:show:01jpwYaJalv5OZN4CcE2Rj"}}},
        {"item": {"data": {"__typename": "Artist", "uri": "spotify:artist:1Xyo4u8uXC1ZmMpatF05PJ"}}}
      ]},`, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(withTop))
	}))
	defer srv.Close()

	results, err := newTestSpotifyAdapter(t, srv).Search(t.Context(), "The Weeknd", contracttest.AllKinds())
	if err != nil {
		t.Fatal(err)
	}

	for _, r := range results {
		if picked := r.Extras.TopPick; picked != (r.Kind == domain.ResultKindArtist) {
			t.Errorf("%s %q top pick = %v, want only the artist after the podcast", r.Kind, r.Title, picked)
		}
	}
}

func TestSpotifyAdapter_Search_skipsTopResultsMissingFromTheResults(t *testing.T) {
	withTop := strings.Replace(spotifyFixtureResponse, `"searchV2": {`, `"searchV2": {
      "topResultsV2": {"itemsV2": [
        {"item": {"data": {"__typename": "Track", "uri": "spotify:track:notInTheResults"}}},
        {"item": {"data": {"__typename": "Artist", "uri": "spotify:artist:1Xyo4u8uXC1ZmMpatF05PJ"}}}
      ]},`, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(withTop))
	}))
	defer srv.Close()

	results, err := newTestSpotifyAdapter(t, srv).Search(t.Context(), "The Weeknd", contracttest.AllKinds())
	if err != nil {
		t.Fatal(err)
	}

	for _, r := range results {
		if picked := r.Extras.TopPick; picked != (r.Kind == domain.ResultKindArtist) {
			t.Errorf("%s %q top pick = %v, want only the artist after the missing track", r.Kind, r.Title, picked)
		}
	}
}

func TestAlbumTracksLive_E2E(t *testing.T) {
	if dbtest.Getenv("SPOTIFY_LIVE") != "1" {
		t.Skip("set SPOTIFY_LIVE=1")
	}
	ctx := t.Context()
	client := &http.Client{Timeout: 15 * time.Second}

	sp := spotify.NewSpotifyAdapter(client, clock.Now)
	spTracks, err := sp.GetAlbumTracks(ctx, domain.ProviderSpotify, "6HBXwJApSdQ7qjr4Komyst")
	if err != nil {
		t.Fatalf("spotify GetAlbumTracks: %v", err)
	}
	if len(spTracks) == 0 {
		t.Fatal("spotify returned 0 tracks")
	}
	t.Logf("spotify Empty Clip: %d tracks; first %q by %q", len(spTracks), spTracks[0].Title, spTracks[0].Subtitle)
}
