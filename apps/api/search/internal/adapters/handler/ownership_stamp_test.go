package handler_test

import (
	"altune/api/search/internal/adapters/handler"
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"altune/api/search/internal/service"
	"altune/api/search/searchtest"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"altune/api/shared/timingtest"
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"regexp"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
)

type goldenOwnershipReader struct {
	owned  map[string]ports.OwnedTrack
	counts domain.OwnedCounts
}

func (r goldenOwnershipReader) OwnedByTitleArtist(context.Context, ids.UserId) (map[string]ports.OwnedTrack, error) {
	return r.owned, nil
}

func (r goldenOwnershipReader) OwnedCounts(context.Context, ids.UserId) (domain.OwnedCounts, error) {
	return r.counts, nil
}

type fillCall struct {
	trackID  string
	position int
}

type recordingTrackNumberFiller struct {
	mu    sync.Mutex
	calls []fillCall
	done  chan struct{}
	want  int
}

func (f *recordingTrackNumberFiller) FillTrackNumber(_ context.Context, _ ids.UserId, trackID ids.TrackId, position int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, fillCall{trackID.String(), position})
	if len(f.calls) == f.want {
		close(f.done)
	}
	return nil
}

func goldenOwned() goldenOwnershipReader {
	return goldenOwnershipReader{owned: map[string]ports.OwnedTrack{
		music.TrackIdentityKey("Owned Song", "Artist"):  {TrackID: "0b1f4c0e-6f3a-4a52-9a53-5f0c7a1d0001", AcquisitionStatus: "ready", ISRC: "USRC17607839", Album: "Deluxe"},
		music.TrackIdentityKey("Placed Song", "Artist"): {TrackID: "track-2", AcquisitionStatus: "pending"},
	}}
}

func goldenTrack(title, id string, extras domain.Extras) domain.SearchResult {
	return memory.NewResult(
		domain.ResultKindTrack,
		title,
		memory.WithSubtitle("Artist"),
		memory.WithConfidence(domain.ConfidenceHigh),
		memory.WithSources([]domain.ProviderLink{{Provider: domain.ProviderDeezer, ExternalID: domain.ProviderExternalID(id)}}),
		memory.WithExtras(extras),
	)
}

func goldenPlaced(title, id string, track int) domain.SearchResult {
	r := goldenTrack(title, id, domain.Extras{})
	r.TrackPosition = domain.TrackPosition{Track: track}
	return r
}

func goldenAlbum(title, id string) domain.SearchResult {
	return memory.NewResult(
		domain.ResultKindAlbum,
		title,
		memory.WithSubtitle("Artist"),
		memory.WithConfidence(domain.ConfidenceHigh),
		memory.WithSources([]domain.ProviderLink{{Provider: domain.ProviderDeezer, ExternalID: domain.ProviderExternalID(id)}}),
	)
}

func goldenTracks() []domain.SearchResult {
	return []domain.SearchResult{
		goldenTrack("Owned Song", "1", domain.Extras{}),
		goldenTrack("Stranger Song", "2", domain.Extras{}),
		goldenPlaced("Placed Song", "3", 7),
		goldenAlbum("Owned Song", "4"),
	}
}

func goldenAlbumPageTracks() []domain.SearchResult {
	tracks := goldenTracks()
	tracks[0] = goldenTrack("Owned Song", "1", domain.Extras{})
	tracks[0].ISRC = "USRC17607839"
	tracks[0].TrackPosition = domain.TrackPosition{Track: 1}
	return tracks
}

func goldenRouter(t *testing.T, svcs handler.DiscoveryServices, filler ports.TrackNumberFiller) chi.Router {
	r, _ := goldenRouterTracked(t, svcs, filler)
	return r
}

func goldenRouterTracked(t *testing.T, svcs handler.DiscoveryServices, filler ports.TrackNumberFiller) (chi.Router, *background.Tracker) {
	bg := memory.NewTracker(t)
	h := wireGoldenOwnership(t, bg, handler.MustNewDiscoveryHandler(svcs, clock.Now), goldenOwned(), filler)
	r := chi.NewRouter()
	r.Use(discAsTestUser)
	r.Mount("/discovery", h.Routes())
	return r, bg
}

func wireGoldenOwnership(t *testing.T, bg *background.Tracker, h *handler.DiscoveryHandler, reader ports.OwnershipReader, filler ports.TrackNumberFiller) *handler.DiscoveryHandler {
	if err := h.AttachOwnership(memory.NewOwnership(t, bg, reader, filler)); err != nil {
		t.Fatal(err)
	}
	return h
}

var searchIDPattern = regexp.MustCompile(`"search_id":"[^"]*"`)

func assertGoldenBody(t *testing.T, got, want string) {
	t.Helper()
	got = searchIDPattern.ReplaceAllString(got, `"search_id":"<id>"`)
	if got != want+"\n" {
		t.Errorf("response JSON drifted.\n got: %s\nwant: %s", got, want)
	}
}

const (
	ownershipSearchGolden        = `{"query":"song","query_norm":"song","search_id":"<id>","results":[{"kind":"track","title":"Owned Song","subtitle":"Artist","confidence":"high","result_signature":"track|owned song|artist","favorite_key":"artist|owned song","identity_key":"owned song|artist","sources":[{"provider":"deezer","external_id":"1","url":""}],"extras":{"owned_acquisition_status":"ready","owned_track_id":"0b1f4c0e-6f3a-4a52-9a53-5f0c7a1d0001"}},{"kind":"album","title":"Owned Song","subtitle":"Artist","confidence":"high","result_signature":"album|owned song|artist","favorite_key":"artist|owned song","identity_key":"owned song|artist","sources":[{"provider":"deezer","external_id":"4","url":""}],"extras":{}},{"kind":"track","title":"Placed Song","subtitle":"Artist","confidence":"high","result_signature":"track|placed song|artist","favorite_key":"artist|placed song","identity_key":"placed song|artist","sources":[{"provider":"deezer","external_id":"3","url":""}],"extras":{"owned_acquisition_status":"pending","owned_track_id":"track-2","track_number":7}},{"kind":"track","title":"Stranger Song","subtitle":"Artist","confidence":"high","result_signature":"track|stranger song|artist","favorite_key":"artist|stranger song","identity_key":"stranger song|artist","sources":[{"provider":"deezer","external_id":"2","url":""}],"extras":{}}],"top_result":{"kind":"track","title":"Owned Song","subtitle":"Artist","confidence":"high","result_signature":"track|owned song|artist","favorite_key":"artist|owned song","identity_key":"owned song|artist","sources":[{"provider":"deezer","external_id":"1","url":""}],"extras":{"owned_acquisition_status":"ready","owned_track_id":"0b1f4c0e-6f3a-4a52-9a53-5f0c7a1d0001"}},"sections":[{"kind":"track","items":[{"kind":"track","title":"Placed Song","subtitle":"Artist","confidence":"high","result_signature":"track|placed song|artist","favorite_key":"artist|placed song","identity_key":"placed song|artist","sources":[{"provider":"deezer","external_id":"3","url":""}],"extras":{"owned_acquisition_status":"pending","owned_track_id":"track-2","track_number":7}},{"kind":"track","title":"Stranger Song","subtitle":"Artist","confidence":"high","result_signature":"track|stranger song|artist","favorite_key":"artist|stranger song","identity_key":"stranger song|artist","sources":[{"provider":"deezer","external_id":"2","url":""}],"extras":{}}],"has_more":false},{"kind":"album","items":[{"kind":"album","title":"Owned Song","subtitle":"Artist","confidence":"high","result_signature":"album|owned song|artist","favorite_key":"artist|owned song","identity_key":"owned song|artist","sources":[{"provider":"deezer","external_id":"4","url":""}],"extras":{}}],"has_more":false}],"providers":[{"provider":"deezer","status":"ok","latency_ms":0,"result_count":4}],"partial":false,"cache":{"hit":false,"fetched_at":null},"total":4,"offset":0,"has_more":false}`
	ownershipAlbumTracksGolden   = `{"provider_name":"deezer","status":"ok","items":[{"kind":"track","title":"Owned Song","subtitle":"Artist","confidence":"high","result_signature":"track|owned song|artist","favorite_key":"artist|owned song","identity_key":"owned song|artist","sources":[{"provider":"deezer","external_id":"1","url":""}],"extras":{"isrc":"USRC17607839","owned_acquisition_status":"ready","owned_track_id":"0b1f4c0e-6f3a-4a52-9a53-5f0c7a1d0001","track_number":1}},{"kind":"track","title":"Stranger Song","subtitle":"Artist","confidence":"high","result_signature":"track|stranger song|artist","favorite_key":"artist|stranger song","identity_key":"stranger song|artist","sources":[{"provider":"deezer","external_id":"2","url":""}],"extras":{}},{"kind":"track","title":"Placed Song","subtitle":"Artist","confidence":"high","result_signature":"track|placed song|artist","favorite_key":"artist|placed song","identity_key":"placed song|artist","sources":[{"provider":"deezer","external_id":"3","url":""}],"extras":{"owned_acquisition_status":"pending","owned_track_id":"track-2","track_number":7}},{"kind":"album","title":"Owned Song","subtitle":"Artist","confidence":"high","result_signature":"album|owned song|artist","favorite_key":"artist|owned song","identity_key":"owned song|artist","sources":[{"provider":"deezer","external_id":"4","url":""}],"extras":{}}],"partial":false}`
	ownershipTopTracksGolden     = `{"provider_name":"deezer","status":"ok","items":[{"kind":"track","title":"Owned Song","subtitle":"Artist","confidence":"high","result_signature":"track|owned song|artist","favorite_key":"artist|owned song","identity_key":"owned song|artist","sources":[{"provider":"deezer","external_id":"1","url":""}],"extras":{"owned_acquisition_status":"ready","owned_track_id":"0b1f4c0e-6f3a-4a52-9a53-5f0c7a1d0001"}},{"kind":"track","title":"Stranger Song","subtitle":"Artist","confidence":"high","result_signature":"track|stranger song|artist","favorite_key":"artist|stranger song","identity_key":"stranger song|artist","sources":[{"provider":"deezer","external_id":"2","url":""}],"extras":{}},{"kind":"track","title":"Placed Song","subtitle":"Artist","confidence":"high","result_signature":"track|placed song|artist","favorite_key":"artist|placed song","identity_key":"placed song|artist","sources":[{"provider":"deezer","external_id":"3","url":""}],"extras":{"owned_acquisition_status":"pending","owned_track_id":"track-2","track_number":7}},{"kind":"album","title":"Owned Song","subtitle":"Artist","confidence":"high","result_signature":"album|owned song|artist","favorite_key":"artist|owned song","identity_key":"owned song|artist","sources":[{"provider":"deezer","external_id":"4","url":""}],"extras":{}}],"partial":false}`
	ownershipArtistAlbumsGolden  = `{"provider_name":"deezer","status":"ok","items":[{"kind":"track","title":"Owned Song","subtitle":"Artist","confidence":"high","result_signature":"track|owned song|artist","favorite_key":"artist|owned song","identity_key":"owned song|artist","sources":[{"provider":"deezer","external_id":"1","url":""}],"extras":{"owned_acquisition_status":"ready","owned_track_id":"0b1f4c0e-6f3a-4a52-9a53-5f0c7a1d0001"}},{"kind":"track","title":"Stranger Song","subtitle":"Artist","confidence":"high","result_signature":"track|stranger song|artist","favorite_key":"artist|stranger song","identity_key":"stranger song|artist","sources":[{"provider":"deezer","external_id":"2","url":""}],"extras":{}},{"kind":"track","title":"Placed Song","subtitle":"Artist","confidence":"high","result_signature":"track|placed song|artist","favorite_key":"artist|placed song","identity_key":"placed song|artist","sources":[{"provider":"deezer","external_id":"3","url":""}],"extras":{"owned_acquisition_status":"pending","owned_track_id":"track-2","track_number":7}}],"partial":false}`
	ownershipArtistContentGolden = `{"top_tracks":{"provider_name":"deezer","status":"ok","items":[{"kind":"track","title":"Owned Song","subtitle":"Artist","confidence":"high","result_signature":"track|owned song|artist","favorite_key":"artist|owned song","identity_key":"owned song|artist","sources":[{"provider":"deezer","external_id":"1","url":""}],"extras":{"owned_acquisition_status":"ready","owned_track_id":"0b1f4c0e-6f3a-4a52-9a53-5f0c7a1d0001"}},{"kind":"track","title":"Stranger Song","subtitle":"Artist","confidence":"high","result_signature":"track|stranger song|artist","favorite_key":"artist|stranger song","identity_key":"stranger song|artist","sources":[{"provider":"deezer","external_id":"2","url":""}],"extras":{}},{"kind":"track","title":"Placed Song","subtitle":"Artist","confidence":"high","result_signature":"track|placed song|artist","favorite_key":"artist|placed song","identity_key":"placed song|artist","sources":[{"provider":"deezer","external_id":"3","url":""}],"extras":{"owned_acquisition_status":"pending","owned_track_id":"track-2","track_number":7}},{"kind":"album","title":"Owned Song","subtitle":"Artist","confidence":"high","result_signature":"album|owned song|artist","favorite_key":"artist|owned song","identity_key":"owned song|artist","sources":[{"provider":"deezer","external_id":"4","url":""}],"extras":{}}],"partial":false},"albums":{"provider_name":"deezer","status":"ok","items":[{"kind":"track","title":"Owned Song","subtitle":"Artist","confidence":"high","result_signature":"track|owned song|artist","favorite_key":"artist|owned song","identity_key":"owned song|artist","sources":[{"provider":"deezer","external_id":"1","url":""}],"extras":{}},{"kind":"track","title":"Stranger Song","subtitle":"Artist","confidence":"high","result_signature":"track|stranger song|artist","favorite_key":"artist|stranger song","identity_key":"stranger song|artist","sources":[{"provider":"deezer","external_id":"2","url":""}],"extras":{}},{"kind":"track","title":"Placed Song","subtitle":"Artist","confidence":"high","result_signature":"track|placed song|artist","favorite_key":"artist|placed song","identity_key":"placed song|artist","sources":[{"provider":"deezer","external_id":"3","url":""}],"extras":{"track_number":7}}],"partial":false}}`
	ownershipRelatedGolden       = `{"provider_name":"soundcloud","status":"ok","items":[{"kind":"track","title":"Owned Song","subtitle":"Artist","confidence":"high","result_signature":"track|owned song|artist","favorite_key":"artist|owned song","identity_key":"owned song|artist","sources":[{"provider":"deezer","external_id":"1","url":""}],"extras":{"owned_acquisition_status":"ready","owned_track_id":"0b1f4c0e-6f3a-4a52-9a53-5f0c7a1d0001"}},{"kind":"track","title":"Stranger Song","subtitle":"Artist","confidence":"high","result_signature":"track|stranger song|artist","favorite_key":"artist|stranger song","identity_key":"stranger song|artist","sources":[{"provider":"deezer","external_id":"2","url":""}],"extras":{}},{"kind":"track","title":"Placed Song","subtitle":"Artist","confidence":"high","result_signature":"track|placed song|artist","favorite_key":"artist|placed song","identity_key":"placed song|artist","sources":[{"provider":"deezer","external_id":"3","url":""}],"extras":{"owned_acquisition_status":"pending","owned_track_id":"track-2","track_number":7}},{"kind":"album","title":"Owned Song","subtitle":"Artist","confidence":"high","result_signature":"album|owned song|artist","favorite_key":"artist|owned song","identity_key":"owned song|artist","sources":[{"provider":"deezer","external_id":"4","url":""}],"extras":{}}],"partial":false}`
)

func TestOwnership_SearchServesTheOwnedCountOfAnAlbumAndOmitsItWhenNothingMatches(t *testing.T) {
	reader := goldenOwned()
	reader.counts = domain.NewOwnedCounts([]domain.OwnedEntry{
		{Album: "Owned Song", Artist: "Artist"},
		{Album: "Owned Song", Artist: "Artist"},
	})
	bg := memory.NewTracker(t)
	provider := &fakeSearchProvider{name: domain.ProviderDeezer, results: []domain.SearchResult{
		goldenAlbum("Owned Song", "4"),
		goldenAlbum("Stranger Song", "5"),
	}}
	svcs := searchtest.CompleteServices(t, handler.DiscoveryServices{
		Search: searchtest.NewSearchService(t, bg, []ports.SearchProvider{provider}, service.NewCircuitBreaker(clock.Now)),
	})
	h := wireGoldenOwnership(t, bg, handler.MustNewDiscoveryHandler(svcs, clock.Now), reader, &recordingTrackNumberFiller{done: make(chan struct{})})
	router := chi.NewRouter()
	router.Use(discAsTestUser)
	router.Mount("/discovery", h.Routes())

	rec := discServe(t, router, http.MethodGet, "/discovery/search?q=song&save_history=false", nil)

	discAssertStatus(t, rec, http.StatusOK)
	var body struct {
		Results []struct {
			Title  string         `json:"title"`
			Extras map[string]any `json:"extras"`
		} `json:"results"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode the search response: %v", err)
	}
	got := map[string]any{}
	for _, result := range body.Results {
		got[result.Title] = result.Extras["owned_count"]
	}
	want := map[string]any{"Owned Song": float64(2), "Stranger Song": nil}
	if !maps.Equal(got, want) {
		t.Errorf("owned_count by title = %v, want %v", got, want)
	}
}

func TestOwnershipGolden_Search(t *testing.T) {
	bg := memory.NewTracker(t)
	provider := &fakeSearchProvider{name: domain.ProviderDeezer, results: goldenTracks()}
	router := goldenRouter(t, searchtest.CompleteServices(t, handler.DiscoveryServices{
		Search: searchtest.NewSearchService(t, bg, []ports.SearchProvider{provider}, service.NewCircuitBreaker(clock.Now)),
	}), &recordingTrackNumberFiller{done: make(chan struct{})})

	rec := discServe(t, router, http.MethodGet, "/discovery/search?q=song&save_history=false", nil)
	discAssertStatus(t, rec, http.StatusOK)
	assertGoldenBody(t, rec.Body.String(), ownershipSearchGolden)
}

func TestOwnershipGolden_AlbumTracksStampsAndFills(t *testing.T) {
	albumSvc := searchtest.NewAlbumTracks(t, map[domain.Provider]ports.AlbumContentProvider{
		domain.ProviderDeezer: &memory.AlbumContentProvider{Results: goldenAlbumPageTracks()},
	})
	filler := &recordingTrackNumberFiller{done: make(chan struct{}), want: 1}
	router, bg := goldenRouterTracked(t, searchtest.CompleteServices(t, handler.DiscoveryServices{Album: albumSvc}), filler)

	rec := discServe(t, router, http.MethodGet, "/discovery/albums/deezer/9/tracks?title=Deluxe", nil)
	discAssertStatus(t, rec, http.StatusOK)
	assertGoldenBody(t, rec.Body.String(), ownershipAlbumTracksGolden)

	select {
	case <-filler.done:
	case <-timingtest.After(2 * time.Second):
		t.Fatal("track number fill never ran")
	}
	bg.Wait()
	filler.mu.Lock()
	defer filler.mu.Unlock()
	sort.Slice(filler.calls, func(i, j int) bool { return filler.calls[i].trackID < filler.calls[j].trackID })
	if len(filler.calls) != 1 || filler.calls[0] != (fillCall{"0b1f4c0e-6f3a-4a52-9a53-5f0c7a1d0001", 1}) {
		t.Errorf("fill calls = %+v, want only the owned track at position 1", filler.calls)
	}
}

func goldenArtistSvc(t testing.TB) *service.GetArtistContentService {
	return searchtest.NewArtistContent(t, map[domain.Provider]ports.ArtistContentProvider{
		domain.ProviderDeezer: &memory.ArtistContentProvider{TopTracks: goldenTracks(), Albums: goldenTracks()},
	})
}

func TestOwnershipGolden_ArtistEndpoints(t *testing.T) {
	cases := []struct {
		name, path, want string
	}{
		{"top tracks", "/discovery/artists/deezer/9/top-tracks?limit=10", ownershipTopTracksGolden},
		{"albums", "/discovery/artists/deezer/9/albums", ownershipArtistAlbumsGolden},
		{"content", "/discovery/artists/deezer/9/content?tracks_limit=10", ownershipArtistContentGolden},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			filler := &recordingTrackNumberFiller{done: make(chan struct{})}
			router, bg := goldenRouterTracked(t, searchtest.CompleteServices(t, handler.DiscoveryServices{Artist: goldenArtistSvc(t)}), filler)

			rec := discServe(t, router, http.MethodGet, tc.path, nil)
			discAssertStatus(t, rec, http.StatusOK)
			assertGoldenBody(t, rec.Body.String(), tc.want)

			bg.Wait()
			filler.mu.Lock()
			defer filler.mu.Unlock()
			if len(filler.calls) != 0 {
				t.Errorf("fill calls = %+v, want none outside album tracks", filler.calls)
			}
		})
	}
}

func TestOwnershipGolden_Related(t *testing.T) {
	relatedSvc := memory.NewRelatedTracks(t, map[string]ports.RelatedTracksProvider{
		"soundcloud": &fakeRelatedTracksProvider{results: goldenTracks()},
	})
	router := goldenRouter(t, searchtest.CompleteServices(t, handler.DiscoveryServices{Related: relatedSvc}), &recordingTrackNumberFiller{done: make(chan struct{})})

	rec := discServe(t, router, http.MethodGet, "/discovery/tracks/soundcloud/9/related", nil)
	discAssertStatus(t, rec, http.StatusOK)
	assertGoldenBody(t, rec.Body.String(), ownershipRelatedGolden)
}
