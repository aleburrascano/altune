package handler_test

import (
	"altune/go-api/internal/search/internal/adapters/handler"
	"altune/go-api/internal/search/internal/adapters/memory"
	"altune/go-api/internal/search/internal/domain"
	"altune/go-api/internal/search/internal/ports"
	"altune/go-api/internal/shared/clock"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/go-chi/chi/v5"
)

func contentTrack(title string) domain.SearchResult {
	return memory.NewResult(domain.ResultKindTrack, title,
		memory.WithConfidence(domain.ConfidenceLow),
		memory.WithSource(domain.ProviderDeezer, title, "https://deezer.com/"+title))
}

func seedTracks(n int) []domain.SearchResult {
	out := make([]domain.SearchResult, n)
	for i := range out {
		out[i] = contentTrack(string(rune('a' + i)))
	}
	return out
}

func TestHandleAlbumTracks_LimitClamping(t *testing.T) {
	cases := []struct {
		name      string
		query     string
		wantItems int
	}{
		{"explicit limit truncates", "?limit=2", 2},
		{"absent limit serves the whole album", "", 3},
		{"non-positive limit falls back to default", "?limit=-5", 3},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			albumProviders := map[domain.ProviderName]ports.AlbumContentProvider{
				domain.ProviderDeezer: &memory.AlbumContentProvider{Results: seedTracks(3)},
			}
			router := buildDiscoveryRouter(t, nil, &fakeSearchHistoryRepo{}, albumProviders, nil)

			rec := discServe(t, router, http.MethodGet, "/discovery/albums/deezer/1/tracks"+c.query, nil)
			discAssertStatus(t, rec, http.StatusOK)

			var resp handler.ContentFetchResponseDTO
			discDecodeJSON(t, rec, &resp)
			if len(resp.Items) != c.wantItems {
				t.Errorf("len(Items) = %d, want %d", len(resp.Items), c.wantItems)
			}
		})
	}
}

func TestHandleArtistTopTracks_LimitClamping(t *testing.T) {
	cases := []struct {
		name      string
		query     string
		wantItems int
	}{
		{"absent limit uses default 5", "", 5},
		{"explicit limit truncates", "?limit=3", 3},
		{"limit at cap 50 keeps all 7", "?limit=50", 7},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			artistProviders := map[domain.ProviderName]ports.ArtistContentProvider{
				domain.ProviderDeezer: &memory.ArtistContentProvider{TopTracks: seedTracks(7)},
			}
			router := buildDiscoveryRouter(t, nil, &fakeSearchHistoryRepo{}, nil, artistProviders)

			rec := discServe(t, router, http.MethodGet, "/discovery/artists/deezer/1/top-tracks"+c.query, nil)
			discAssertStatus(t, rec, http.StatusOK)

			var resp handler.ContentFetchResponseDTO
			discDecodeJSON(t, rec, &resp)
			if len(resp.Items) != c.wantItems {
				t.Errorf("len(Items) = %d, want %d", len(resp.Items), c.wantItems)
			}
		})
	}
}

func TestContentEndpoints_AnOverRangeLimitIsA400NamingTheRange(t *testing.T) {
	for name, path := range map[string]string{
		"top tracks":      "/discovery/artists/deezer/1/top-tracks?limit=51",
		"artist albums":   "/discovery/artists/deezer/1/albums?limit=101",
		"related tracks":  "/discovery/tracks/deezer/1/related?limit=51",
		"album tracks":    "/discovery/albums/deezer/1/tracks?limit=251",
		"artist content":  "/discovery/artists/deezer/1/content?tracks_limit=51",
		"content albums":  "/discovery/artists/deezer/1/content?albums_limit=201",
		"absurdly large":  "/discovery/artists/deezer/1/top-tracks?limit=1000000000",
		"unparseable too": "/discovery/artists/deezer/1/top-tracks?limit=lots",
	} {
		t.Run(name, func(t *testing.T) {
			router := buildDiscoveryRouter(t, nil, &fakeSearchHistoryRepo{}, nil, nil)

			rec := discServe(t, router, http.MethodGet, path, nil)

			discAssertStatus(t, rec, http.StatusBadRequest)
			if body := rec.Body.String(); !strings.Contains(body, "discovery.invalid_param") || !strings.Contains(body, "limit") {
				t.Errorf("body = %s, want the invalid_param code naming the limit", body)
			}
		})
	}
}

func TestContentEndpoints_ExternalIDTooLongReturns400(t *testing.T) {
	albumProviders := map[domain.ProviderName]ports.AlbumContentProvider{
		domain.ProviderDeezer: &memory.AlbumContentProvider{},
	}
	router := buildDiscoveryRouter(t, nil, &fakeSearchHistoryRepo{}, albumProviders, nil)

	longID := strings.Repeat("a", 257)
	rec := discServe(t, router, http.MethodGet, "/discovery/albums/deezer/"+longID+"/tracks", nil)
	discAssertStatus(t, rec, http.StatusBadRequest)
}

func TestContentEndpoints_UnknownProviderOnArtistAndRelated(t *testing.T) {
	router := buildDiscoveryRouter(t, nil, &fakeSearchHistoryRepo{}, nil, nil)
	rec := discServe(t, router, http.MethodGet, "/discovery/tracks/not_a_provider/1/related", nil)
	discAssertStatus(t, rec, http.StatusBadRequest)
}

func TestContentEndpoints_NoProvidersIsTheUnservedEnvelope(t *testing.T) {
	router := buildDiscoveryRouter(t, nil, &fakeSearchHistoryRepo{}, nil, nil)

	paths := []string{
		"/discovery/albums/deezer/1/tracks",
		"/discovery/artists/deezer/1/top-tracks",
		"/discovery/artists/deezer/1/albums",
		"/discovery/tracks/deezer/1/related",
	}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			rec := discServe(t, router, http.MethodGet, path, nil)
			assertErrorCode(t, rec, http.StatusNotFound, "discovery.content_unserved")
		})
	}
}

func TestHandleRelatedTracks_LimitClamping(t *testing.T) {
	provider := &fakeRelatedTracksProvider{results: seedTracks(5)}
	svc := memory.NewRelatedTracks(t, map[string]ports.RelatedTracksProvider{
		"soundcloud": provider,
	})
	h := handler.MustNewDiscoveryHandler(memory.CompleteServices(t, handler.DiscoveryServices{Related: svc}), clock.Now)
	router := chi.NewRouter()
	router.Use(discAsTestUser)
	router.Mount("/discovery", h.Routes())

	rec := discServe(t, router, http.MethodGet, "/discovery/tracks/soundcloud/1/related?limit=2", nil)
	discAssertStatus(t, rec, http.StatusOK)

	var resp handler.ContentFetchResponseDTO
	discDecodeJSON(t, rec, &resp)
	if len(resp.Items) != 2 {
		t.Errorf("len(Items) = %d, want 2 (limit applied)", len(resp.Items))
	}
}

type stubIdentityStore struct {
	xref map[domain.ProviderKey]string
}

func (s stubIdentityStore) LookupByProviderID(context.Context, domain.ResultKind, domain.ProviderKey, string) (string, map[domain.ProviderKey]string, bool) {
	return "mbid-artist", s.xref, true
}

func (s stubIdentityStore) LookupByProviderIDs(_ context.Context, refs []ports.IdentityRef) map[ports.IdentityRef]ports.IdentityHit {
	hits := map[ports.IdentityRef]ports.IdentityHit{}
	for _, ref := range refs {
		hits[ref] = ports.IdentityHit{MBID: "mbid-artist", Xref: s.xref}
	}
	return hits
}

type partialContentProvider struct {
	provider domain.ProviderName
	down     bool
}

func (p partialContentProvider) result(kind domain.ResultKind, id string) ([]domain.SearchResult, error) {
	if p.down {
		return nil, errors.New("upstream unavailable")
	}
	return []domain.SearchResult{memory.NewResult(
		kind,
		"Real Song",
		memory.WithSubtitle("Artist"),
		memory.WithSources([]domain.ProviderLink{{Provider: p.provider, ExternalID: domain.ProviderExternalID(id)}}),
		memory.WithExtras(domain.Extras{}),
	)}, nil
}

func (p partialContentProvider) GetArtistTopTracks(_ context.Context, _ domain.ProviderName, id string) ([]domain.SearchResult, error) {
	return p.result(domain.ResultKindTrack, id)
}

func (p partialContentProvider) GetArtistAlbums(_ context.Context, _ domain.ProviderName, id string) ([]domain.SearchResult, error) {
	return p.result(domain.ResultKindAlbum, id)
}

func identityContentRouter(t testing.TB, down map[domain.ProviderName]bool) chi.Router {
	all := []domain.ProviderName{
		domain.ProviderDeezer, domain.ProviderMusicBrainz, domain.ProviderSoundCloud,
		domain.ProviderITunes, domain.ProviderTheAudioDB,
		domain.ProviderDiscogs, domain.ProviderYouTube,
		domain.ProviderAppleMusic, domain.ProviderSpotify,
	}
	providers := make(map[domain.ProviderName]ports.ArtistContentProvider, len(all))
	xref := make(map[domain.ProviderKey]string, len(all))
	for _, pn := range all {
		providers[pn] = partialContentProvider{provider: pn, down: down[pn]}
		xref[pn.Key()] = "id-" + pn.String()
	}
	svc := memory.NewArtistContent(t, providers, memory.ArtistIdentities(stubIdentityStore{xref: xref}))
	h := handler.MustNewDiscoveryHandler(memory.CompleteServices(t, handler.DiscoveryServices{Artist: svc}), clock.Now)
	router := chi.NewRouter()
	router.Use(discAsTestUser)
	router.Mount("/discovery", h.Routes())
	return router
}

func allButDeezerDown() map[domain.ProviderName]bool {
	return map[domain.ProviderName]bool{
		domain.ProviderMusicBrainz: true, domain.ProviderSoundCloud: true,
		domain.ProviderITunes: true, domain.ProviderTheAudioDB: true,
		domain.ProviderDiscogs: true, domain.ProviderYouTube: true,
		domain.ProviderAppleMusic: true, domain.ProviderSpotify: true,
	}
}

func decodeContentWire(t *testing.T, raw json.RawMessage) (status string, items int, partial *bool) {
	t.Helper()
	var body struct {
		Status  string            `json:"status"`
		Items   []json.RawMessage `json:"items"`
		Partial *bool             `json:"partial"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatalf("decode %s: %v", raw, err)
	}
	return body.Status, len(body.Items), body.Partial
}

func TestArtistContentEndpoints_IdentityFanOutReportsPartial(t *testing.T) {
	cases := []struct {
		name        string
		down        map[domain.ProviderName]bool
		wantPartial bool
	}{
		{name: "10 of 11 providers failed", down: allButDeezerDown(), wantPartial: true},
		{name: "every provider answered", down: nil, wantPartial: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			router := identityContentRouter(t, tc.down)
			bodies := map[string]json.RawMessage{}
			for _, path := range []string{"top-tracks", "albums"} {
				rec := discServe(t, router, http.MethodGet, "/discovery/artists/deezer/id-deezer/"+path+"?name=Artist", nil)
				discAssertStatus(t, rec, http.StatusOK)
				bodies[path] = rec.Body.Bytes()
			}
			rec := discServe(t, router, http.MethodGet, "/discovery/artists/deezer/id-deezer/content?name=Artist", nil)
			discAssertStatus(t, rec, http.StatusOK)
			var combined map[string]json.RawMessage
			if err := json.Unmarshal(rec.Body.Bytes(), &combined); err != nil {
				t.Fatalf("decode combined: %v", err)
			}
			bodies["content.top_tracks"] = combined["top_tracks"]
			bodies["content.albums"] = combined["albums"]

			for label, raw := range bodies {
				status, items, partial := decodeContentWire(t, raw)
				if status != "ok" || items == 0 {
					t.Errorf("%s: status = %q, items = %d, want ok with items", label, status, items)
				}
				if partial == nil || *partial != tc.wantPartial {
					t.Errorf("%s: partial = %v, want %v (body %s)", label, partial, tc.wantPartial, raw)
				}
			}
		})
	}
}

type panickingArtistContentProvider struct{}

func (panickingArtistContentProvider) GetArtistTopTracks(context.Context, domain.ProviderName, string) ([]domain.SearchResult, error) {
	panic("top tracks exploded")
}

func (panickingArtistContentProvider) GetArtistAlbums(context.Context, domain.ProviderName, string) ([]domain.SearchResult, error) {
	panic("albums exploded")
}

func TestHandleArtistContent_PanickingProviderReturns500(t *testing.T) {
	artistProviders := map[domain.ProviderName]ports.ArtistContentProvider{
		domain.ProviderDeezer: panickingArtistContentProvider{},
	}
	router := buildDiscoveryRouter(t, nil, &fakeSearchHistoryRepo{}, nil, artistProviders)

	rec := discServe(t, router, http.MethodGet, "/discovery/artists/deezer/1/content", nil)
	discAssertStatus(t, rec, http.StatusInternalServerError)
}

func TestHandleArtistContent_EachPanickingPartIsLoggedUnderItsOwnEvent(t *testing.T) {
	ring := captureLogs(t)
	artistProviders := map[domain.ProviderName]ports.ArtistContentProvider{
		domain.ProviderDeezer: panickingArtistContentProvider{},
	}
	router := buildDiscoveryRouter(t, nil, &fakeSearchHistoryRepo{}, nil, artistProviders)

	discServe(t, router, http.MethodGet, "/discovery/artists/deezer/1/content", nil)

	for _, event := range []string{"artist_content.top_tracks_panic", "artist_content.albums_panic"} {
		if _, ok := findRecord(ring, event); !ok {
			t.Errorf("no %q record: each part keeps its own panic event", event)
		}
	}
}

func TestArtistContentEndpoints_AskTheProvidersTheSearchCardKnows(t *testing.T) {
	var mu sync.Mutex
	asked := map[string]bool{}
	recording := func(pn domain.ProviderName) *memory.ArtistContentProvider {
		record := func(_ context.Context, _ domain.ProviderName, id string) ([]domain.SearchResult, error) {
			mu.Lock()
			asked[pn.String()+":"+id] = true
			mu.Unlock()
			return seedTracks(1), nil
		}
		return &memory.ArtistContentProvider{GetAlbumsFn: record, GetTopTracksFn: record}
	}
	svc := memory.NewArtistContent(t, map[domain.ProviderName]ports.ArtistContentProvider{
		domain.ProviderDeezer:  recording(domain.ProviderDeezer),
		domain.ProviderSpotify: recording(domain.ProviderSpotify),
	})
	router := chi.NewRouter()
	router.Use(discAsTestUser)
	router.Mount("/discovery", handler.MustNewDiscoveryHandler(memory.CompleteServices(t, handler.DiscoveryServices{Artist: svc}), clock.Now).Routes())

	for _, path := range []string{"content", "albums", "top-tracks"} {
		asked = map[string]bool{}
		rec := discServe(t, router, http.MethodGet, "/discovery/artists/deezer/d1/"+path+"?name=Che&ids=spotify:sp1,notaprovider:x", nil)

		discAssertStatus(t, rec, http.StatusOK)
		if !asked["deezer:d1"] || !asked["spotify:sp1"] {
			t.Errorf("%s asked %v, want deezer:d1 and spotify:sp1", path, asked)
		}
	}
}

func TestArtistContentEndpoints_IgnoreTheArtistName(t *testing.T) {
	svc := memory.NewArtistContent(t, map[domain.ProviderName]ports.ArtistContentProvider{
		domain.ProviderDeezer: &memory.ArtistContentProvider{Albums: seedTracks(1), TopTracks: seedTracks(1)},
	})
	router := chi.NewRouter()
	router.Use(discAsTestUser)
	router.Mount("/discovery", handler.MustNewDiscoveryHandler(memory.CompleteServices(t, handler.DiscoveryServices{Artist: svc}), clock.Now).Routes())

	for _, path := range []string{"content", "albums", "top-tracks"} {
		rec := discServe(t, router, http.MethodGet, "/discovery/artists/deezer/d1/"+path+"?name="+strings.Repeat("a", 5000), nil)

		discAssertStatus(t, rec, http.StatusOK)
	}
}

func TestAlbumTracks_ServesLongAlbumsWholeAndPassesTheCardIDs(t *testing.T) {
	var gotSpotifyID string
	deezer := &memory.AlbumContentProvider{Results: seedTracks(120)}
	spotify := &memory.AlbumContentProvider{GetAlbumTracksFn: func(_ context.Context, _ domain.ProviderName, id string) ([]domain.SearchResult, error) {
		gotSpotifyID = id
		return nil, nil
	}}
	svc := memory.NewAlbumTracks(t, map[domain.ProviderName]ports.AlbumContentProvider{
		domain.ProviderDeezer:  deezer,
		domain.ProviderSpotify: spotify,
	})
	router := chi.NewRouter()
	router.Use(discAsTestUser)
	router.Mount("/discovery", handler.MustNewDiscoveryHandler(memory.CompleteServices(t, handler.DiscoveryServices{Album: svc}), clock.Now).Routes())

	rec := discServe(t, router, http.MethodGet, "/discovery/albums/deezer/d1/tracks?ids=spotify:sp1", nil)

	discAssertStatus(t, rec, http.StatusOK)
	if _, items, _ := decodeContentWire(t, rec.Body.Bytes()); items != 120 {
		t.Errorf("items = %d, want all 120 tracks", items)
	}
	if gotSpotifyID != "sp1" {
		t.Errorf("Spotify asked for %q, want sp1 from ids", gotSpotifyID)
	}
}

func numberedAlbums(n int) []domain.SearchResult {
	out := make([]domain.SearchResult, n)
	for i := range out {
		id := strconv.Itoa(i)
		out[i] = domain.NewProviderResult(domain.ResultKindAlbum, "Album "+id, "Artist", "",
			domain.ProviderLink{Provider: domain.ProviderDeezer, ExternalID: domain.ProviderExternalID(id)}, domain.Extras{})
	}
	return out
}

func TestHandleArtistAlbums_LimitDefaultsAndCap(t *testing.T) {
	cases := []struct {
		name      string
		query     string
		wantItems int
	}{
		{"absent limit uses default 50", "", 50},
		{"limit at the max keeps 100", "?limit=100", 100},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			svc := memory.NewArtistContent(t, map[domain.ProviderName]ports.ArtistContentProvider{
				domain.ProviderDeezer: &memory.ArtistContentProvider{Albums: numberedAlbums(120)},
			})
			router := chi.NewRouter()
			router.Use(discAsTestUser)
			router.Mount("/discovery", handler.MustNewDiscoveryHandler(memory.CompleteServices(t, handler.DiscoveryServices{Artist: svc}), clock.Now).Routes())

			rec := discServe(t, router, http.MethodGet, "/discovery/artists/deezer/1/albums"+c.query, nil)

			discAssertStatus(t, rec, http.StatusOK)
			if _, items, _ := decodeContentWire(t, rec.Body.Bytes()); items != c.wantItems {
				t.Errorf("items = %d, want %d", items, c.wantItems)
			}
		})
	}
}
