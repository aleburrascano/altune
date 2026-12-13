package itunes_test

import (
	"altune/api/search/internal/adapters/itunes"
	"altune/api/search/internal/contracttest"
	"altune/api/search/internal/domain"
	"altune/api/shared/clock"
	"altune/api/shared/errtest"
	"altune/api/shared/resilience"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
)

func TestITunesAdapter_Resolve_HighRes(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"results": [{
				"collectionName": "Discovery",
				"artistName": "Daft Punk",
				"artworkUrl100": "https://is1-ssl.mzstatic.com/image/100x100bb.jpg"
			}]
		}`))
	}))
	defer server.Close()

	adapter := itunes.NewITunesAdapter(contracttest.NewClient(server.URL))
	art, err := adapter.Resolve(t.Context(), domain.ResultKindAlbum, "Discovery", "Daft Punk", "")
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if !strings.Contains(art, "1500x1500") {
		t.Errorf("hero artwork should be 1500x1500, got %q", art)
	}
}

func TestITunesAdapter_GetArtistAlbums(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"results": [
				{"wrapperType": "artist", "artistId": 368183298, "artistName": "Kendrick Lamar"},
				{"wrapperType": "collection", "collectionId": 1440881047, "collectionName": "DAMN.", "artistName": "Kendrick Lamar", "trackCount": 15, "releaseDate": "2017-04-14T07:00:00Z", "collectionViewUrl": "https://music.apple.com/album/1440881047", "artworkUrl100": "https://is1-ssl.mzstatic.com/image/100x100bb.jpg"},
				{"wrapperType": "collection", "collectionId": 1781270319, "collectionName": "GNX", "artistName": "Kendrick Lamar", "trackCount": 12}
			]
		}`))
	}))
	defer server.Close()

	adapter := itunes.NewITunesAdapter(contracttest.NewClient(server.URL))
	results, err := adapter.GetArtistAlbums(t.Context(), domain.ProviderITunes, "368183298")
	if err != nil {
		t.Fatalf("GetArtistAlbums: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 albums, got %d", len(results))
	}
	first := results[0]
	if first.Kind != domain.ResultKindAlbum {
		t.Errorf("kind: got %v, want album", first.Kind)
	}
	if first.Title != "DAMN." {
		t.Errorf("title: got %q, want %q", first.Title, "DAMN.")
	}
	if first.Sources[0].ExternalID != "1440881047" {
		t.Errorf("externalID: got %q, want collectionId 1440881047", first.Sources[0].ExternalID)
	}
	if first.TrackCount != 15 {
		t.Errorf("TrackCount: got %d, want 15", first.TrackCount)
	}
}

func TestITunesAdapter_GetAlbumTracks(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"results": [
				{"wrapperType": "collection", "collectionId": 1440881722, "collectionName": "DAMN.", "artistName": "Kendrick Lamar"},
				{"wrapperType": "track", "trackId": 1440881736, "trackName": "BLOOD.", "artistName": "Kendrick Lamar", "collectionName": "DAMN.", "trackViewUrl": "https://music.apple.com/track/1440881736"},
				{"wrapperType": "track", "trackId": 1440881990, "trackName": "DNA.", "artistName": "Kendrick Lamar", "collectionName": "DAMN."}
			]
		}`))
	}))
	defer server.Close()

	adapter := itunes.NewITunesAdapter(contracttest.NewClient(server.URL))
	results, err := adapter.GetAlbumTracks(t.Context(), domain.ProviderITunes, "1440881722")
	if err != nil {
		t.Fatalf("GetAlbumTracks: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 tracks, got %d", len(results))
	}
	if results[0].Kind != domain.ResultKindTrack {
		t.Errorf("kind: got %v, want track", results[0].Kind)
	}
	if results[0].Title != "BLOOD." {
		t.Errorf("title: got %q, want %q", results[0].Title, "BLOOD.")
	}
	if results[0].Sources[0].ExternalID != "1440881736" {
		t.Errorf("externalID: got %q, want trackId 1440881736", results[0].Sources[0].ExternalID)
	}
}

func TestStripAlbumTypeSuffix(t *testing.T) {
	cases := map[string]string{
		"Fully Loaded - EP":                    "Fully Loaded",
		"still freestyle r.i.p moe 3 - Single": "still freestyle r.i.p moe 3",
		"REST IN BASS: ENCORE":                 "REST IN BASS: ENCORE",
		"Deluxe - Remastered":                  "Deluxe - Remastered",
		"Single Ladies":                        "Single Ladies",
	}
	for in, want := range cases {
		if got := itunes.StripAlbumTypeSuffix(in); got != want {
			t.Errorf("stripAlbumTypeSuffix(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestITunesAdapter_Resolve_500IsArtworkUnavailable(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	adapter := itunes.NewITunesAdapter(contracttest.NewClient(server.URL))
	art, err := adapter.Resolve(t.Context(), domain.ResultKindAlbum, "Discovery", "Daft Punk", "")
	if art != "" || !errors.Is(err, domain.ErrArtworkUnavailable) {
		t.Errorf("Resolve on HTTP 500 = (%q, %v), want (\"\", ErrArtworkUnavailable)", art, err)
	}
}

func TestITunesAdapter_Resolve_ContextCancelledBeforeTheRequestIsArtworkUnavailable(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("should not reach the network for a cancelled context")
	}))
	defer server.Close()

	adapter := itunes.NewITunesAdapter(contracttest.NewClient(server.URL))
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	art, err := adapter.Resolve(ctx, domain.ResultKindAlbum, "Discovery", "Daft Punk", "")
	if art != "" || !errors.Is(err, domain.ErrArtworkUnavailable) {
		t.Errorf("Resolve with a cancelled context = (%q, %v), want (\"\", ErrArtworkUnavailable)", art, err)
	}
}

func TestITunesAdapter_Resolve_RateLimitIsArtworkUnavailable(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer server.Close()

	art, err := itunes.NewITunesAdapter(contracttest.NewClient(server.URL)).Resolve(t.Context(), domain.ResultKindAlbum, "Discovery", "Daft Punk", "")
	if art != "" || !errors.Is(err, domain.ErrArtworkUnavailable) {
		t.Errorf("Resolve on HTTP 429 = (%q, %v), want (\"\", ErrArtworkUnavailable)", art, err)
	}
}

func TestITunesAdapter_Resolve_ForbiddenIsArtworkUnavailable(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer server.Close()

	art, err := itunes.NewITunesAdapter(contracttest.NewClient(server.URL)).Resolve(t.Context(), domain.ResultKindAlbum, "Discovery", "Daft Punk", "")
	if art != "" || !errors.Is(err, domain.ErrArtworkUnavailable) {
		t.Errorf("Resolve on HTTP 403 = (%q, %v), want (\"\", ErrArtworkUnavailable)", art, err)
	}
}

func TestITunesAdapter_Resolve_BadRequestIsAVerifiedMiss(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer server.Close()

	art, err := itunes.NewITunesAdapter(contracttest.NewClient(server.URL)).Resolve(t.Context(), domain.ResultKindAlbum, "Discovery", "Daft Punk", "")
	if art != "" || err != nil {
		t.Errorf("Resolve on HTTP 400 = (%q, %v), want (\"\", nil)", art, err)
	}
}

func TestITunesAdapter_Resolve_NoResultsIsAVerifiedMiss(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"resultCount":0,"results":[]}`))
	}))
	defer server.Close()

	art, err := itunes.NewITunesAdapter(contracttest.NewClient(server.URL)).Resolve(t.Context(), domain.ResultKindAlbum, "Nothing", "Nobody", "")
	if art != "" || err != nil {
		t.Errorf("Resolve with no results = (%q, %v), want (\"\", nil)", art, err)
	}
}

func TestITunesAdapter_Resolve_MalformedBodyIsArtworkUnavailable(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"results":[{"artworkUrl100":`))
	}))
	defer server.Close()

	art, err := itunes.NewITunesAdapter(contracttest.NewClient(server.URL)).Resolve(t.Context(), domain.ResultKindAlbum, "Discovery", "Daft Punk", "")
	if art != "" || !errors.Is(err, domain.ErrArtworkUnavailable) {
		t.Errorf("Resolve on a truncated body = (%q, %v), want (\"\", ErrArtworkUnavailable)", art, err)
	}
}

func TestITunesAdapter_Resolve_TransportErrorIsArtworkUnavailable(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))
	serverURL := server.URL
	server.Close()

	art, err := itunes.NewITunesAdapter(contracttest.NewClient(serverURL)).Resolve(t.Context(), domain.ResultKindAlbum, "Discovery", "Daft Punk", "")
	if art != "" || !errors.Is(err, domain.ErrArtworkUnavailable) {
		t.Errorf("Resolve against an unreachable host = (%q, %v), want (\"\", ErrArtworkUnavailable)", art, err)
	}
}

func TestITunesAdapter_Resolve_CancelledContextKeepsTheCause(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))
	defer server.Close()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := itunes.NewITunesAdapter(contracttest.NewClient(server.URL)).Resolve(ctx, domain.ResultKindAlbum, "Discovery", "Daft Punk", "")
	if !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want context.Canceled kept in the chain", err)
	}
}

func TestITunesAdapter_Resolve_FailureNamesITunes(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer server.Close()

	_, err := itunes.NewITunesAdapter(contracttest.NewClient(server.URL)).Resolve(t.Context(), domain.ResultKindAlbum, "Discovery", "Daft Punk", "")
	if err == nil || !strings.Contains(err.Error(), "itunes") {
		t.Errorf("err = %v, want a failure that names itunes", err)
	}
}

func TestAdapterNames(t *testing.T) {
	tests := []struct {
		got, want domain.Provider
	}{
		{(&itunes.ITunesAdapter{}).Name(), domain.ProviderITunes},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("Name() = %v, want %v", tt.got, tt.want)
		}
	}
}

func TestArtworkSourceTags(t *testing.T) {
	tests := []struct {
		got  domain.Provider
		want string
	}{
		{(&itunes.ITunesAdapter{}).ArtworkSource(), "itunes"},
	}
	for _, tt := range tests {
		if tt.got.String() != tt.want {
			t.Errorf("ArtworkSource = %q, want %q", tt.got, tt.want)
		}
	}
}

func albumTracksLookup(client *http.Client) func(context.Context) error {
	adapter := itunes.NewITunesAdapter(client)
	return func(ctx context.Context) error {
		_, err := adapter.GetAlbumTracks(ctx, domain.ProviderITunes, "1")
		return errtest.Surface(err)
	}
}

func TestITunesAdapter_PacesNothingItself(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		lookup := albumTracksLookup(&http.Client{Transport: contracttest.FakeRoundTripper{Fn: func(r *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": {"application/json"}},
				Body:       io.NopCloser(strings.NewReader(`{"results":[]}`)),
				Request:    r,
			}, nil
		}}})
		start := clock.Now()

		for i := range 10 {
			if err := lookup(t.Context()); err != nil {
				t.Fatalf("lookup %d: %v", i+1, err)
			}
		}

		if elapsed := clock.Now().Sub(start); elapsed != 0 {
			t.Fatalf("ten back-to-back lookups took %v, want no wait of the adapter's own because the transport paces the host", elapsed)
		}
	})
}

func TestITunesAdapter_PassesATransportQueueTimeoutThroughClassified(t *testing.T) {
	shed := fmt.Errorf("%w: %w", resilience.ErrQueueTimeout, context.DeadlineExceeded)
	lookup := albumTracksLookup(&http.Client{Transport: contracttest.FakeRoundTripper{Fn: func(*http.Request) (*http.Response, error) {
		return nil, shed
	}}})

	err := lookup(t.Context())

	if !errors.Is(err, domain.ErrProviderRateLimitQueueTimeout) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want the shed to stay a queue timeout and a DeadlineExceeded", err)
	}
}

func TestITunesAdapter_GetArtistTopTracks(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/lookup" {
			http.NotFound(w, r)
			return
		}
		if got := r.URL.Query().Get("entity"); got != "song" {
			t.Errorf("entity = %q, want song", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"resultCount": 2, "results": [
			{"wrapperType": "artist", "artistName": "Che"},
			{"wrapperType": "track", "trackId": 111, "trackName": "Los Santos", "artistName": "Che", "trackTimeMillis": 125000}
		]}`))
	}))
	defer server.Close()

	adapter := itunes.NewITunesAdapter(contracttest.NewClient(server.URL))
	tracks, err := adapter.GetArtistTopTracks(t.Context(), domain.ProviderITunes, "42")
	if err != nil {
		t.Fatalf("GetArtistTopTracks: %v", err)
	}
	if len(tracks) != 1 {
		t.Fatalf("tracks = %d, want 1 (parent wrapper dropped)", len(tracks))
	}
	if tracks[0].Kind != domain.ResultKindTrack || tracks[0].Title != "Los Santos" {
		t.Errorf("track = %+v", tracks[0])
	}
}
