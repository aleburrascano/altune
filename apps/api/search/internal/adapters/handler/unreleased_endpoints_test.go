package handler_test

import (
	"altune/api/search/internal/adapters/handler"
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"altune/api/search/internal/service"
	"altune/api/search/searchtest"
	"altune/api/shared/clock"
	"altune/api/shared/music"
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
)

func unreleasedRouter(t *testing.T, genius *memory.GeniusSongCatalog, catalog []string) chi.Router {
	svc := searchtest.MustUnreleased(service.NewUnreleasedService(genius, &memory.ArtistCatalogTitles{Titles: catalog}, service.UnreleasedConfig{MaxPages: 1, MaxDetails: 10}, searchtest.UnreleasedWiring(t, service.NoUnreleasedCache{})))
	h := handler.MustNewDiscoveryHandler(searchtest.CompleteServices(t, handler.DiscoveryServices{Unreleased: svc}), clock.Now)
	r := chi.NewRouter()
	r.Use(discAsTestUser)
	r.Mount("/discovery", h.Routes())
	return r
}

func decodeUnreleased(t *testing.T, body []byte) handler.UnreleasedResponseDTO {
	t.Helper()
	var dto handler.UnreleasedResponseDTO
	if err := json.Unmarshal(body, &dto); err != nil {
		t.Fatalf("decode %s: %v", body, err)
	}
	return dto
}

func TestHandleArtistUnreleased_NoGeniusMatchIsAnEmptyList(t *testing.T) {
	router := unreleasedRouter(t, &memory.GeniusSongCatalog{ArtistFound: false}, nil)

	rec := discServe(t, router, http.MethodGet, "/discovery/artists/deezer/999/unreleased?name=Nobody", nil)

	discAssertStatus(t, rec, http.StatusOK)
	if got := rec.Body.String(); got != "{\"items\":[],\"pending\":false}\n" {
		t.Errorf("body = %q, want an empty items list", got)
	}
}

func TestHandleArtistUnreleased_WithoutAnArtistNameIsAnEmptyList(t *testing.T) {
	router := unreleasedRouter(t, &memory.GeniusSongCatalog{ArtistFound: true}, nil)

	rec := discServe(t, router, http.MethodGet, "/discovery/artists/deezer/1/unreleased", nil)

	discAssertStatus(t, rec, http.StatusOK)
	if items := decodeUnreleased(t, rec.Body.Bytes()).Items; len(items) != 0 {
		t.Errorf("items = %v, want none", items)
	}
}

func TestHandleArtistUnreleased_ReturnsUnreleasedSongsWithTheAppShape(t *testing.T) {
	genius := &memory.GeniusSongCatalog{
		ArtistID: 7, ArtistFound: true,
		Songs: []domain.UnreleasedSong{
			{GeniusID: 1, Title: "Magnolia", GeniusURL: "https://genius.com/m"},
			{GeniusID: 2, Title: "Cancun", GeniusURL: "https://genius.com/c", CoverURL: "https://img/c.jpg", ReleaseDate: "2022-07-24"},
			{GeniusID: 3, Title: "Naruto", GeniusURL: "https://genius.com/n"},
		},
		MediaByID: map[int]bool{2: true},
	}
	router := unreleasedRouter(t, genius, []string{"Magnolia"})

	rec := discServe(t, router, http.MethodGet, "/discovery/artists/deezer/1/unreleased?name=Playboi+Carti", nil)

	discAssertStatus(t, rec, http.StatusOK)
	items := decodeUnreleased(t, rec.Body.Bytes()).Items
	if len(items) != 2 || items[0].Title != "Cancun" || items[1].Title != "Naruto" {
		t.Fatalf("items = %+v, want Cancun then Naruto", items)
	}
	cancun, naruto := items[0], items[1]
	if cancun.CoverURL == nil || *cancun.CoverURL != "https://img/c.jpg" || cancun.ReleaseDate == nil || cancun.HasMedia == nil || !*cancun.HasMedia {
		t.Errorf("cancun = %+v, want cover, release date and has_media", cancun)
	}
	if naruto.CoverURL != nil || naruto.ReleaseDate != nil || (naruto.HasMedia != nil && *naruto.HasMedia) {
		t.Errorf("naruto = %+v, want null cover, null release date and no media", naruto)
	}
}

func TestHandleArtistUnreleased_ItemsLeaveTheArtistKeyOut(t *testing.T) {
	genius := &memory.GeniusSongCatalog{
		ArtistID: 7, ArtistFound: true,
		Songs: []domain.UnreleasedSong{{GeniusID: 2, Title: "Cancun", GeniusURL: "https://genius.com/c"}},
	}
	router := unreleasedRouter(t, genius, nil)

	rec := discServe(t, router, http.MethodGet, "/discovery/artists/deezer/1/unreleased?name=Playboi+Carti", nil)

	discAssertStatus(t, rec, http.StatusOK)
	var body struct {
		Items []map[string]json.RawMessage `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode %s: %v", rec.Body.Bytes(), err)
	}
	if len(body.Items) == 0 {
		t.Fatalf("body = %s, want at least one item to check", rec.Body.Bytes())
	}
	for _, item := range body.Items {
		if _, present := item["artist"]; present {
			t.Errorf("item = %v, want no artist key: the artist is the one the request names", item)
		}
	}
}

func TestHandleUnreleasedSearch_EveryItemCarriesItsArtistKey(t *testing.T) {
	store := &memory.UnreleasedStore{Hits: []ports.UnreleasedHit{
		{Artist: ports.UnreleasedArtistKey{Provider: domain.ProviderDeezer, ExternalID: "42"}, ArtistName: "Playboi Carti", Song: domain.UnreleasedSong{GeniusID: 1, Title: "Cancun"}},
	}}

	rec := discServe(t, unreleasedSearchRouter(t, store), http.MethodGet, "/discovery/unreleased/search?q=cancun", nil)

	discAssertStatus(t, rec, http.StatusOK)
	if !strings.Contains(rec.Body.String(), `"artist":{"provider":"deezer","external_id":"42","name":"Playboi Carti"}`) {
		t.Errorf("body = %s, want the item to carry its artist", rec.Body.String())
	}
}

func TestHandleArtistUnreleased_UpstreamFailureIsAnError(t *testing.T) {
	router := unreleasedRouter(t, &memory.GeniusSongCatalog{ArtistFound: true, Err: errors.New("genius unavailable")}, nil)

	rec := discServe(t, router, http.MethodGet, "/discovery/artists/deezer/1/unreleased?name=Don", nil)

	if rec.Code < 500 {
		t.Errorf("status = %d, want a 5xx", rec.Code)
	}
}

func TestHandleArtistUnreleased_SlowJobAnswersPendingWithNoItems(t *testing.T) {
	genius := &memory.GeniusSongCatalog{ArtistFound: true, Songs: []domain.UnreleasedSong{{GeniusID: 1, Title: "Leak"}}, Gate: make(chan struct{})}
	svc := searchtest.MustUnreleased(service.NewUnreleasedService(genius, &memory.ArtistCatalogTitles{}, service.UnreleasedConfig{MaxPages: 1, MaxDetails: 10, Wait: 10 * time.Millisecond}, searchtest.UnreleasedWiring(t, service.NoUnreleasedCache{})))
	h := handler.MustNewDiscoveryHandler(searchtest.CompleteServices(t, handler.DiscoveryServices{Unreleased: svc}), clock.Now)
	r := chi.NewRouter()
	r.Use(discAsTestUser)
	r.Mount("/discovery", h.Routes())

	rec := discServe(t, r, http.MethodGet, "/discovery/artists/deezer/1/unreleased?name=Artist", nil)

	discAssertStatus(t, rec, http.StatusOK)
	if got := rec.Body.String(); got != "{\"items\":[],\"pending\":true}\n" {
		t.Errorf("body = %q, want pending with no items", got)
	}
}

func TestHandleArtistUnreleased_NoJobOutlivesItsTest(t *testing.T) {
	ring := captureLogs(t)
	t.Run("leaves a gated job running", func(t *testing.T) {
		genius := &memory.GeniusSongCatalog{ArtistFound: true, Gate: make(chan struct{})}
		svc := searchtest.MustUnreleased(service.NewUnreleasedService(genius, &memory.ArtistCatalogTitles{}, service.UnreleasedConfig{MaxPages: 1, MaxDetails: 10, Wait: 10 * time.Millisecond}, searchtest.UnreleasedWiring(t, service.NoUnreleasedCache{})))
		h := handler.MustNewDiscoveryHandler(searchtest.CompleteServices(t, handler.DiscoveryServices{Unreleased: svc}), clock.Now)
		r := chi.NewRouter()
		r.Use(discAsTestUser)
		r.Mount("/discovery", h.Routes())

		discAssertStatus(t, discServe(t, r, http.MethodGet, "/discovery/artists/deezer/1/unreleased?name=Artist", nil), http.StatusOK)
	})
	if _, ok := findRecord(ring, "unreleased.job_failed"); !ok {
		t.Error("the job was still running after its test ended, so its log would land in the next test's capture")
	}
}

func TestHandleArtistUnreleased_ReturnsOpenURLAndOpenHost(t *testing.T) {
	genius := &memory.GeniusSongCatalog{
		ArtistID: 7, ArtistFound: true,
		Songs: []domain.UnreleasedSong{{GeniusID: 1, Title: "Cancun", OpenURL: "https://mega.nz/file/abc", OpenHost: "mega.nz"}},
	}
	rec := discServe(t, unreleasedRouter(t, genius, nil), http.MethodGet, "/discovery/artists/deezer/1/unreleased?name=Artist", nil)

	discAssertStatus(t, rec, http.StatusOK)
	if body := rec.Body.String(); !strings.Contains(body, `"open_url":"https://mega.nz/file/abc"`) || !strings.Contains(body, `"open_host":"mega.nz"`) {
		t.Errorf("body = %s, want open_url and open_host", body)
	}
}

func TestHandleArtistUnreleased_ReturnsAudioLinksAsAlwaysAnArray(t *testing.T) {
	genius := &memory.GeniusSongCatalog{
		ArtistID: 7, ArtistFound: true,
		Songs: []domain.UnreleasedSong{
			{GeniusID: 1, Title: "Cancun", GeniusURL: "https://genius.com/c"},
			{GeniusID: 2, Title: "Naruto", GeniusURL: "https://genius.com/n"},
		},
		DetailByID: map[int]domain.GeniusSongDetail{
			1: {HasMedia: true, AudioLinks: []domain.AudioLink{{Provider: "soundcloud", URL: "https://soundcloud.com/a/b"}}},
		},
	}
	router := unreleasedRouter(t, genius, nil)

	rec := discServe(t, router, http.MethodGet, "/discovery/artists/deezer/1/unreleased?name=Artist", nil)

	discAssertStatus(t, rec, http.StatusOK)
	items := decodeUnreleased(t, rec.Body.Bytes()).Items
	want := handler.AudioLinkDTO{Provider: "soundcloud", URL: "https://soundcloud.com/a/b"}
	if len(items) != 2 || len(items[0].AudioLinks) != 1 || items[0].AudioLinks[0] != want {
		t.Fatalf("items = %+v, want the soundcloud link on Cancun", items)
	}
	if !strings.Contains(rec.Body.String(), `"audio_links":[]`) {
		t.Errorf("body = %s, want an empty audio_links array for Naruto", rec.Body.String())
	}
}

func ownedUnreleasedRouter(t *testing.T, reader goldenOwnershipReader) chi.Router {
	genius := &memory.GeniusSongCatalog{
		ArtistID: 7, ArtistFound: true,
		Songs: []domain.UnreleasedSong{
			{GeniusID: 1, Title: "Dream", GeniusURL: "https://genius.com/d"},
			{GeniusID: 2, Title: "Loot", GeniusURL: "https://genius.com/l"},
		},
	}
	svc := searchtest.MustUnreleased(service.NewUnreleasedService(genius, &memory.ArtistCatalogTitles{}, service.UnreleasedConfig{MaxPages: 1, MaxDetails: 10}, searchtest.UnreleasedWiring(t, service.NoUnreleasedCache{})))
	h := wireGoldenOwnership(t, memory.NewTracker(t), handler.MustNewDiscoveryHandler(searchtest.CompleteServices(t, handler.DiscoveryServices{Unreleased: svc}), clock.Now), reader, service.AbsentTrackNumberFiller{})
	r := chi.NewRouter()
	r.Use(discAsTestUser)
	r.Mount("/discovery", h.Routes())
	return r
}

func TestHandleArtistUnreleased_StampsTheSongsTheUserOwns(t *testing.T) {
	reader := goldenOwnershipReader{owned: map[string]ports.OwnedTrack{
		music.TrackIdentityKey("Dream", "Ken Carson"): {TrackID: "track-9", AcquisitionStatus: "ready"},
	}}

	rec := discServe(t, ownedUnreleasedRouter(t, reader), http.MethodGet, "/discovery/artists/deezer/1/unreleased?name=Ken+Carson", nil)

	discAssertStatus(t, rec, http.StatusOK)
	items := decodeUnreleased(t, rec.Body.Bytes()).Items
	if len(items) != 2 || items[0].Extras.OwnedTrackID != "track-9" || items[0].Extras.OwnedAcquisitionStatus != "ready" {
		t.Fatalf("items = %+v, want Dream stamped as owned track-9, ready", items)
	}
	if items[1].Extras.OwnedTrackID != "" {
		t.Errorf("Loot extras = %v, want no ownership", items[1].Extras)
	}
}

func TestHandleArtistUnreleased_LeavesSongsUnstampedForAUserWhoOwnsNone(t *testing.T) {
	rec := discServe(t, ownedUnreleasedRouter(t, goldenOwnershipReader{}), http.MethodGet, "/discovery/artists/deezer/1/unreleased?name=Ken+Carson", nil)

	discAssertStatus(t, rec, http.StatusOK)
	for _, item := range decodeUnreleased(t, rec.Body.Bytes()).Items {
		if !reflect.ValueOf(item.Extras).IsZero() {
			t.Errorf("%s extras = %v, want none", item.Title, item.Extras)
		}
	}
}

func TestHandleArtistUnreleased_TrackerOnlyItemLeavesOutTheRetiredFieldsOnTheWire(t *testing.T) {
	trackers := &memory.TrackerSongs{Songs: []domain.UnreleasedSong{{
		Title: "Dream [V2]", Quality: "High Quality", TrackerKey: "ken-carson:dream-v2", HasMedia: new(true), OffStreaming: true,
		AudioLinks: []domain.AudioLink{{Provider: "pixeldrain", ExternalID: "ozSpSjn7", URL: "https://pixeldrain.com/u/ozSpSjn7"}},
	}}}
	svc := searchtest.MustUnreleased(service.NewUnreleasedService(service.NoGenius{}, &memory.ArtistCatalogTitles{}, service.UnreleasedConfig{MaxPages: 1, MaxDetails: 10}, searchtest.UnreleasedWiring(t, service.NoUnreleasedCache{}, searchtest.UnreleasedTrackers(trackers))))
	h := handler.MustNewDiscoveryHandler(searchtest.CompleteServices(t, handler.DiscoveryServices{Unreleased: svc}), clock.Now)
	r := chi.NewRouter()
	r.Use(discAsTestUser)
	r.Mount("/discovery", h.Routes())

	rec := discServe(t, r, http.MethodGet, "/discovery/artists/deezer/1/unreleased?name=Ken+Carson", nil)

	discAssertStatus(t, rec, http.StatusOK)
	want := `{"items":[{"title":"Dream [V2]","cover_url":null,"genius_url":null,"release_date":null,"has_media":true,"quality":"High Quality","off_streaming":true,"audio_links":[{"provider":"pixeldrain","external_id":"ozSpSjn7","url":"https://pixeldrain.com/u/ozSpSjn7"}],"extras":{},"best_version_title":"Dream [V2]","identity_key":"dream v2|ken carson"}],"pending":false}` + "\n"
	if got := rec.Body.String(); got != want {
		t.Errorf("body = %s, want %s", got, want)
	}
}

func TestHandleArtistUnreleased_LeavesOutTheQualityRankAndTheGeniusId(t *testing.T) {
	genius := &memory.GeniusSongCatalog{ArtistFound: true, Songs: []domain.UnreleasedSong{
		{GeniusID: 1, Title: "Ranked", Quality: "Lossless"},
		{GeniusID: 2, Title: "Unranked"},
	}}
	rec := discServe(t, unreleasedRouter(t, genius, nil), http.MethodGet, "/discovery/artists/deezer/1/unreleased?name=Artist", nil)

	discAssertStatus(t, rec, http.StatusOK)
	var wire struct {
		Items []map[string]json.RawMessage `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &wire); err != nil {
		t.Fatal(err)
	}
	if len(wire.Items) != 2 {
		t.Fatalf("items = %s, want 2", rec.Body.String())
	}
	for _, item := range wire.Items {
		for _, key := range []string{"quality_rank", "genius_id", "tracker_key"} {
			if _, present := item[key]; present {
				t.Errorf("item carries the retired %q: %s", key, rec.Body.String())
			}
		}
	}
}

func TestHandleArtistUnreleased_GeniusItemKeepsItsURLAndLeavesOutTheIDs(t *testing.T) {
	genius := &memory.GeniusSongCatalog{ArtistFound: true, Songs: []domain.UnreleasedSong{{GeniusID: 9, Title: "Leak", GeniusURL: "https://genius.com/l"}}}
	rec := discServe(t, unreleasedRouter(t, genius, nil), http.MethodGet, "/discovery/artists/deezer/1/unreleased?name=Artist", nil)

	discAssertStatus(t, rec, http.StatusOK)
	item := decodeUnreleased(t, rec.Body.Bytes()).Items[0]
	if item.GeniusID != nil || item.GeniusURL == nil || item.Quality != nil || item.TrackerKey != nil {
		t.Errorf("item = %+v", item)
	}
}

func TestUnreleasedItemDTO_CarriesEveryDomainField(t *testing.T) {
	wire := map[string]bool{}
	dto := reflect.TypeFor[handler.UnreleasedItemDTO]()
	for i := range dto.NumField() {
		name, _, _ := strings.Cut(dto.Field(i).Tag.Get("json"), ",")
		wire[name] = true
	}
	wireNames := map[string]string{
		"GeniusID": "genius_id", "Title": "title", "CoverURL": "cover_url", "GeniusURL": "genius_url", "ReleaseDate": "release_date",
		"HasMedia": "has_media", "Quality": "quality", "TrackerKey": "tracker_key", "AudioLinks": "audio_links",
		"OffStreaming": "off_streaming", "OpenURL": "open_url", "OpenHost": "open_host", "Versions": "versions",
	}
	song := reflect.TypeFor[domain.UnreleasedSong]()
	for i := range song.NumField() {
		name := wireNames[song.Field(i).Name]
		if !wire[name] {
			t.Errorf("domain field %s (wire %q) never reaches the response", song.Field(i).Name, name)
		}
	}
}

func TestHandleArtistUnreleased_StoreBuiltArtistAnswersFromTheStoreWithNoGeniusCalls(t *testing.T) {
	key := ports.UnreleasedArtistKey{Provider: domain.ProviderDeezer, ExternalID: "27"}
	store := &memory.UnreleasedStore{Artists: map[ports.UnreleasedArtistKey]memory.StoredArtist{key: {
		Complete: true, Built: true, BuildVersion: service.CurrentBuildVersion,
		Songs: []domain.UnreleasedSong{{GeniusID: 1, Title: "A"}, {GeniusID: 2, Title: "B"}, {GeniusID: 3, Title: "C"}},
	}}}
	genius := &memory.GeniusSongCatalog{ArtistFound: true, Songs: []domain.UnreleasedSong{{GeniusID: 9, Title: "Other"}}}
	svc := searchtest.MustUnreleased(service.NewUnreleasedService(genius, &memory.ArtistCatalogTitles{}, service.UnreleasedConfig{MaxPages: 1, MaxDetails: 10}, searchtest.UnreleasedWiring(t, service.NoUnreleasedCache{}, searchtest.UnreleasedStored(store))))
	h := handler.MustNewDiscoveryHandler(searchtest.CompleteServices(t, handler.DiscoveryServices{Unreleased: svc}), clock.Now)
	r := chi.NewRouter()
	r.Use(discAsTestUser)
	r.Mount("/discovery", h.Routes())

	rec := discServe(t, r, http.MethodGet, "/discovery/artists/deezer/27/unreleased?name=Drake", nil)

	discAssertStatus(t, rec, http.StatusOK)
	dto := decodeUnreleased(t, rec.Body.Bytes())
	if len(dto.Items) != 3 || dto.Pending {
		t.Errorf("response = %+v, want 3 items and pending false", dto)
	}
	if len(genius.SearchedFor) != 0 {
		t.Errorf("genius searched %v, want 0 calls", genius.SearchedFor)
	}
}

func TestHandleArtistUnreleased_OwnedVersionIsStampedByItsFullTitleNotTheBaseTitle(t *testing.T) {
	link := []domain.AudioLink{{Provider: domain.AudioProviderYouTube, ExternalID: "v3", URL: "https://youtu.be/v3"}}
	genius := &memory.GeniusSongCatalog{
		ArtistFound: true,
		Songs: []domain.UnreleasedSong{
			{GeniusID: 1, Title: "Sports Car", Versions: []domain.UnreleasedVersion{
				{Title: "Sports Car [V1]", Label: "V1"},
				{Title: "Sports Car [V3]", Label: "V3", AudioLinks: link},
			}},
			{GeniusID: 2, Title: "Other", Versions: []domain.UnreleasedVersion{{Title: "Other [V1]"}}},
		},
		DetailByID: map[int]domain.GeniusSongDetail{1: {AudioLinks: link}},
	}
	svc := searchtest.MustUnreleased(service.NewUnreleasedService(genius, &memory.ArtistCatalogTitles{}, service.UnreleasedConfig{MaxPages: 1, MaxDetails: 10}, searchtest.UnreleasedWiring(t, service.NoUnreleasedCache{})))
	owned := goldenOwnershipReader{owned: map[string]ports.OwnedTrack{
		music.TrackIdentityKey("Sports Car [V3]", "Carti"): {TrackID: "saved-v3", AcquisitionStatus: "ready"},
		music.TrackIdentityKey("Other", "Carti"):           {TrackID: "streaming-other", AcquisitionStatus: "ready"},
	}}
	h := wireGoldenOwnership(t, memory.NewTracker(t), handler.MustNewDiscoveryHandler(searchtest.CompleteServices(t, handler.DiscoveryServices{Unreleased: svc}), clock.Now), owned, service.AbsentTrackNumberFiller{})
	router := chi.NewRouter()
	router.Use(discAsTestUser)
	router.Mount("/discovery", h.Routes())

	rec := discServe(t, router, http.MethodGet, "/discovery/artists/deezer/1/unreleased?name=Carti", nil)

	discAssertStatus(t, rec, http.StatusOK)
	items := decodeUnreleased(t, rec.Body.Bytes()).Items
	if len(items) != 2 {
		t.Fatalf("items = %+v, want 2", items)
	}
	sportsCar, other := items[0], items[1]
	if got := sportsCar.Versions[1].Extras.OwnedTrackID; got != "saved-v3" {
		t.Errorf("V3 owned_track_id = %v, want saved-v3", got)
	}
	if sportsCar.Versions[0].Extras.OwnedTrackID != "" {
		t.Errorf("V1 extras = %v, want not owned", sportsCar.Versions[0].Extras)
	}
	if got := sportsCar.Extras.OwnedTrackID; got != "saved-v3" {
		t.Errorf("song owned_track_id = %v, want its best version's saved-v3", got)
	}
	if other.Extras.OwnedTrackID != "" {
		t.Errorf("other song extras = %v, base title must not mark a grouped song owned", other.Extras)
	}
}

func TestHandleArtistUnreleased_BestVersionTitleIsTheServersPickedVersion(t *testing.T) {
	link := []domain.AudioLink{{Provider: domain.AudioProviderYouTube, ExternalID: "v3", URL: "https://youtu.be/v3"}}
	versions := []domain.UnreleasedVersion{
		{Title: "Sports Car [V1]", Label: "V1", AudioLinks: link},
		{Title: "Sports Car [V3]", Label: "V3", AudioLinks: link},
	}
	genius := &memory.GeniusSongCatalog{
		ArtistFound: true,
		Songs: []domain.UnreleasedSong{
			{GeniusID: 1, Title: "Sports Car", Versions: versions},
			{GeniusID: 2, Title: "Other"},
		},
		DetailByID: map[int]domain.GeniusSongDetail{1: {AudioLinks: link}},
	}
	router := unreleasedRouter(t, genius, nil)

	rec := discServe(t, router, http.MethodGet, "/discovery/artists/deezer/1/unreleased?name=Carti", nil)

	discAssertStatus(t, rec, http.StatusOK)
	items := decodeUnreleased(t, rec.Body.Bytes()).Items
	if len(items) != 2 {
		t.Fatalf("items = %+v, want 2", items)
	}
	best := domain.UnreleasedSong{Versions: versions}.BestVersion().Title
	if items[0].BestVersionTitle != best {
		t.Errorf("grouped best_version_title = %q, want %q", items[0].BestVersionTitle, best)
	}
	if items[1].BestVersionTitle != "Other" {
		t.Errorf("single best_version_title = %q, want its own title", items[1].BestVersionTitle)
	}
	if want := "other|carti"; items[1].IdentityKey != want {
		t.Errorf("single identity_key = %q, want %q", items[1].IdentityKey, want)
	}
	if want := music.TrackIdentityKey(best, "Carti"); items[0].IdentityKey != want {
		t.Errorf("grouped identity_key = %q, want the key of its best version %q", items[0].IdentityKey, want)
	}
}

func unreleasedSearchRouter(t *testing.T, store *memory.UnreleasedStore) chi.Router {
	svc := searchtest.MustUnreleased(service.NewUnreleasedService(&memory.GeniusSongCatalog{}, &memory.ArtistCatalogTitles{}, service.UnreleasedConfig{MaxPages: 1, MaxDetails: 10}, searchtest.UnreleasedWiring(t, service.NoUnreleasedCache{}, searchtest.UnreleasedStored(store))))
	h := handler.MustNewDiscoveryHandler(searchtest.CompleteServices(t, handler.DiscoveryServices{Unreleased: svc}), clock.Now)
	r := chi.NewRouter()
	r.Use(discAsTestUser)
	r.Mount("/discovery", h.Routes())
	return r
}

func noUnreleasedRouter(t *testing.T) chi.Router {
	h := handler.MustNewDiscoveryHandler(searchtest.CompleteServices(t, handler.DiscoveryServices{Unreleased: handler.NoUnreleased{}}), clock.Now)
	r := chi.NewRouter()
	r.Use(discAsTestUser)
	r.Mount("/discovery", h.Routes())
	return r
}

func TestHandleArtistUnreleased_WithNoUnreleasedSourceIsAnEmptyList(t *testing.T) {
	rec := discServe(t, noUnreleasedRouter(t), http.MethodGet, "/discovery/artists/deezer/1/unreleased?name=Don", nil)

	discAssertStatus(t, rec, http.StatusOK)
	got := decodeUnreleased(t, rec.Body.Bytes())
	if len(got.Items) != 0 || got.Pending {
		t.Errorf("body = %+v, want no items and not pending", got)
	}
}

func TestHandleUnreleasedSearch_WithNoUnreleasedSourceIsAnEmptyList(t *testing.T) {
	rec := discServe(t, noUnreleasedRouter(t), http.MethodGet, "/discovery/unreleased/search?q=cancun", nil)

	discAssertStatus(t, rec, http.StatusOK)
	var body handler.UnreleasedSearchResponseDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode %s: %v", rec.Body.Bytes(), err)
	}
	if len(body.Items) != 0 || !strings.Contains(rec.Body.String(), `"items":[]`) {
		t.Errorf("body = %s, want an empty items list", rec.Body.String())
	}
}

func TestHandleUnreleasedSearch_ReturnsHitsInStoreOrderWithTheirArtist(t *testing.T) {
	carti := ports.UnreleasedArtistKey{Provider: domain.ProviderDeezer, ExternalID: "42"}
	store := &memory.UnreleasedStore{Hits: []ports.UnreleasedHit{
		{Artist: carti, ArtistName: "Playboi Carti", Song: domain.UnreleasedSong{GeniusID: 1, Title: "Cancún?", Quality: "lossless"}},
		{Artist: ports.UnreleasedArtistKey{Provider: domain.ProviderDeezer, ExternalID: "7"}, ArtistName: "Don Toliver", Song: domain.UnreleasedSong{GeniusID: 2, Title: "Cancun Remix"}},
	}}

	rec := discServe(t, unreleasedSearchRouter(t, store), http.MethodGet, "/discovery/unreleased/search?q=cancun", nil)

	discAssertStatus(t, rec, http.StatusOK)
	var body handler.UnreleasedSearchResponseDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode %s: %v", rec.Body.Bytes(), err)
	}
	if len(body.Items) != 2 || body.Items[0].Title != "Cancún?" || body.Items[1].Title != "Cancun Remix" {
		t.Fatalf("items = %+v, want the store order", body.Items)
	}
	if got, want := body.Items[0].Artist, (handler.UnreleasedArtistDTO{Provider: "deezer", ExternalID: "42", Name: "Playboi Carti"}); got != want {
		t.Errorf("artist = %+v, want %+v", got, want)
	}
	if body.Items[0].QualityRank != 0 || body.Items[0].GeniusID != nil || body.Items[0].AudioLinks == nil {
		t.Errorf("item = %+v, want the artist endpoint's item shape without the retired fields", body.Items[0])
	}
	if strings.Contains(rec.Body.String(), "quality_rank") || strings.Contains(rec.Body.String(), "genius_id") {
		t.Errorf("the search response carries a retired field: %s", rec.Body.String())
	}
	if got := store.Queries(); !reflect.DeepEqual(got, []string{"cancun"}) {
		t.Errorf("store queries = %v, want [cancun]", got)
	}
}

func TestHandleUnreleasedSearch_AOneCharacterQueryIsAnEmptyListAndSkipsTheStore(t *testing.T) {
	store := &memory.UnreleasedStore{Hits: []ports.UnreleasedHit{{ArtistName: "A", Song: domain.UnreleasedSong{Title: "x"}}}}

	rec := discServe(t, unreleasedSearchRouter(t, store), http.MethodGet, "/discovery/unreleased/search?q=x", nil)

	discAssertStatus(t, rec, http.StatusOK)
	if got := rec.Body.String(); got != "{\"items\":[]}\n" {
		t.Errorf("body = %q, want an empty items list", got)
	}
	if got := store.Queries(); len(got) != 0 {
		t.Errorf("store queries = %v, want none", got)
	}
}

func TestHandleUnreleasedSearch_StoreFailureIsAnError(t *testing.T) {
	store := &memory.UnreleasedStore{SearchErr: errors.New("db down")}

	rec := discServe(t, unreleasedSearchRouter(t, store), http.MethodGet, "/discovery/unreleased/search?q=cancun", nil)

	if rec.Code < 500 {
		t.Errorf("status = %d, want a 5xx", rec.Code)
	}
}

func TestArtistUnreleased_KnownIDsKeepValidEntriesAndSkipTheRest(t *testing.T) {
	const maxKnownIDs = 16
	tooMany := strings.Repeat("deezer:1,", maxKnownIDs) + "spotify:late"
	cases := []struct {
		ids  string
		want map[domain.Provider]string
	}{
		{ids: "", want: nil},
		{ids: "spotify:sp1, applemusic:123", want: map[domain.Provider]string{domain.ProviderSpotify: "sp1", domain.ProviderAppleMusic: "123"}},
		{ids: "spotify:..,spotify,notaprovider:x,applemusic:a/b,deezer:9", want: map[domain.Provider]string{domain.ProviderDeezer: "9"}},
		{ids: tooMany, want: map[domain.Provider]string{domain.ProviderDeezer: "1"}},
	}
	key := ports.UnreleasedArtistKey{Provider: domain.ProviderDeezer, ExternalID: "27"}
	for _, tc := range cases {
		store := &recordingUnreleasedStore{UnreleasedStore: &memory.UnreleasedStore{
			Artists: map[ports.UnreleasedArtistKey]memory.StoredArtist{
				key: {Built: true, BuildVersion: service.CurrentBuildVersion},
			},
		}}
		svc := searchtest.MustUnreleased(service.NewUnreleasedService(service.NoGenius{}, &memory.ArtistCatalogTitles{}, service.UnreleasedConfig{}, searchtest.UnreleasedWiring(t, service.NoUnreleasedCache{}, searchtest.UnreleasedStored(store))))
		r := chi.NewRouter()
		r.Use(discAsTestUser)
		r.Mount("/discovery", handler.MustNewDiscoveryHandler(searchtest.CompleteServices(t, handler.DiscoveryServices{Unreleased: svc}), clock.Now).Routes())

		rec := discServe(t, r, http.MethodGet, "/discovery/artists/deezer/27/unreleased?name=Nas&ids="+url.QueryEscape(tc.ids), nil)

		discAssertStatus(t, rec, http.StatusOK)
		if len(store.artists) != 1 || !maps.Equal(store.artists[0].known, tc.want) {
			t.Errorf("ids %q: recorded %+v, want known %v", tc.ids, store.artists, tc.want)
		}
	}
}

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
