package handler_test

import (
	"altune/api/search/internal/adapters/handler"
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/event"
	"altune/api/search/internal/core/favorite"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/core/store"
	shellfind "altune/api/search/internal/shell/find"
	shellstore "altune/api/search/internal/shell/store"
	"altune/api/search/searchtest"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
)

var findNow = func() time.Time { return time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC) }

func findRouter(t *testing.T, catalog *memory.LiveCatalog, limit handler.RequestLimit) chi.Router {
	t.Helper()
	return findRouterRemembering(t, catalog, limit, shellstore.NoMemory{})
}

func findRouterRemembering(t *testing.T, catalog *memory.LiveCatalog, limit handler.RequestLimit, mem shellfind.Memory) chi.Router {
	t.Helper()
	return findRouterOwning(t, catalog, limit, mem, memory.OwnedSongs{})
}

func findRouterOwning(t *testing.T, catalog *memory.LiveCatalog, limit handler.RequestLimit, mem shellfind.Memory, owned memory.OwnedSongs) chi.Router {
	t.Helper()
	d := searchtest.FindDeps(t, memory.NewTracker(t), catalog, mem, &memory.FakeEventStore{})
	d.Owned = owned
	finder, err := shellfind.New(d)
	if err != nil {
		t.Fatalf("shellfind.New: %v", err)
	}
	h, err := handler.NewFindHandler(finder, limit, findNow)
	if err != nil {
		t.Fatalf("NewFindHandler: %v", err)
	}
	r := chi.NewRouter()
	r.Use(discAsTestUser)
	h.Mount(r)
	return r
}

var roomyLimit = handler.RequestLimit{Max: 60, Window: time.Minute}

func ytLink(id string) core.ProviderLink {
	return core.ProviderLink{Provider: core.ProviderYouTube, ExternalID: core.ProviderExternalID(id), URL: "https://music.youtube.com/watch?v=" + id}
}

func findPath(q string) string { return "/search?q=" + url.QueryEscape(q) }

func TestFind_AnswersTheTopResultAndASectionPerKindForATypedQuery(t *testing.T) {
	catalog := &memory.LiveCatalog{Items: []find.Item{
		{Kind: find.KindTrack, Title: "back to friends", Artists: []string{"sombr"}, Length: music.KnownTrackLength(200), Source: ytLink("song")},
		{Kind: find.KindTrack, Title: "back to friends", Artists: []string{"sombr"}, Length: music.KnownTrackLength(203), Image: "https://i.ytimg.com/btf.jpg", Source: ytLink("video")},
		{Kind: find.KindAlbum, Title: "I Barely Know Her", Artists: []string{"sombr"}, Year: 2025, Release: core.RecordTypeAlbum, Source: ytLink("MPREb_Va0lfSWvZTo")},
		{Kind: find.KindArtist, Title: "sombr", Source: ytLink("UCyI0V6RmULLsRxegMTCmkWQ")},
	}}

	rec := discServe(t, findRouter(t, catalog, roomyLimit), http.MethodGet, findPath("sombr"), nil)

	discAssertStatus(t, rec, http.StatusOK)
	var body handler.FindResponse
	discDecodeJSON(t, rec, &body)
	if body.Query != "sombr" {
		t.Errorf("query = %q, want sombr", body.Query)
	}
	if body.TopResult == nil || body.TopResult.Kind != handler.ResultKindNameArtist || body.TopResult.Title != "sombr" {
		t.Fatalf("top_result = %+v, want the artist sombr", body.TopResult)
	}
	if len(body.Sections) != 2 || body.Sections[0].Kind != handler.ResultKindNameTrack || body.Sections[1].Kind != handler.ResultKindNameAlbum {
		t.Fatalf("sections = %+v, want tracks then albums", body.Sections)
	}
	song := body.Sections[0].Items
	if len(song) != 1 || song[0].DurationSeconds != 200 || len(song[0].Sources) != 2 || song[0].ImageURL != "https://i.ytimg.com/btf.jpg" {
		t.Errorf("tracks = %+v, want back to friends once, 200 s long, with both sources and the video's image", song)
	}
	lp := body.Sections[1].Items
	if len(lp) != 1 || lp[0].Year != 2025 || len(lp[0].Artists) != 1 || lp[0].Artists[0] != "sombr" {
		t.Errorf("albums = %+v, want I Barely Know Her of 2025 by sombr", lp)
	}
}

type foundKeys struct {
	Title       string `json:"title"`
	IdentityKey string `json:"identity_key"`
	FavoriteKey string `json:"favorite_key"`
}

func TestFind_EachFoundItemCarriesTheKeysTheLibraryAndFavouritesMatch(t *testing.T) {
	catalog := &memory.LiveCatalog{Items: []find.Item{
		{Kind: find.KindArtist, Title: "Sombr", Source: ytLink("UCyI0V6RmULLsRxegMTCmkWQ")},
		{Kind: find.KindTrack, Title: "Back To Friends", Artists: []string{"sombr", "Ada"}, Length: music.KnownTrackLength(200), Source: ytLink("song")},
		{Kind: find.KindAlbum, Title: "I Barely Know Her (Deluxe)", Artists: []string{"sombr"}, Year: 2025, Release: core.RecordTypeAlbum, Source: ytLink("MPREb_Va0lfSWvZTo")},
	}}

	rec := discServe(t, findRouter(t, catalog, roomyLimit), http.MethodGet, findPath("sombr"), nil)

	discAssertStatus(t, rec, http.StatusOK)
	var body struct {
		TopResult foundKeys `json:"top_result"`
		Sections  []struct {
			Items []foundKeys `json:"items"`
		} `json:"sections"`
	}
	discDecodeJSON(t, rec, &body)
	if len(body.Sections) != 2 || len(body.Sections[0].Items) != 1 || len(body.Sections[1].Items) != 1 {
		t.Fatalf("sections = %+v, want one track and one album", body.Sections)
	}
	artist, track, album := body.TopResult, body.Sections[0].Items[0], body.Sections[1].Items[0]
	if artist.IdentityKey != music.ArtistIdentityKey("sombr") {
		t.Errorf("artist identity_key = %q, want the library's key for sombr %q", artist.IdentityKey, music.ArtistIdentityKey("sombr"))
	}
	if album.IdentityKey != music.AlbumIdentityKey("I Barely Know Her (Deluxe)", "sombr") || !music.AlbumKeyMatches(album.IdentityKey, "I Barely Know Her (Deluxe)", "", "sombr") {
		t.Errorf("album identity_key = %q, want the album key the library matches to I Barely Know Her (Deluxe) by sombr", album.IdentityKey)
	}
	if track.IdentityKey != music.TrackIdentityKey("Back To Friends", "sombr, Ada") {
		t.Errorf("track identity_key = %q, want the library's key for Back To Friends by sombr, Ada", track.IdentityKey)
	}
	wantFavorites := map[string]string{
		artist.Title: favorite.FavoriteKey(core.ResultKindArtist, "Sombr", ""),
		track.Title:  favorite.FavoriteKey(core.ResultKindTrack, "Back To Friends", "sombr, Ada"),
		album.Title:  favorite.FavoriteKey(core.ResultKindAlbum, "I Barely Know Her", "sombr"),
	}
	for _, item := range []foundKeys{artist, track, album} {
		if item.FavoriteKey != wantFavorites[item.Title] {
			t.Errorf("%s favorite_key = %q, want the key a favourite of its title and artists is stored under %q", item.Title, item.FavoriteKey, wantFavorites[item.Title])
		}
	}
}

func TestFind_ASavedSongCarriesItsOwnedTrack(t *testing.T) {
	saved := find.Owned{Track: ids.NewTrackId(), Status: music.AcquisitionPending}
	catalog := &memory.LiveCatalog{Items: []find.Item{
		{Kind: find.KindTrack, Title: "Back To Friends", Artists: []string{"sombr"}, Source: ytLink("backFriend1")},
		{Kind: find.KindTrack, Title: "Undressed", Artists: []string{"sombr"}, Source: ytLink("undressed01")},
	}}
	owned := memory.OwnedSongs{Songs: map[ids.UserId]map[string]find.Owned{discTestUserId: {music.TrackIdentityKey("Back To Friends", "sombr"): saved}}}

	rec := discServe(t, findRouterOwning(t, catalog, roomyLimit, shellstore.NoMemory{}, owned), http.MethodGet, findPath("sombr"), nil)

	discAssertStatus(t, rec, http.StatusOK)
	var body handler.FindResponse
	discDecodeJSON(t, rec, &body)
	items := []handler.FoundItemDTO{}
	if body.TopResult != nil {
		items = append(items, *body.TopResult)
	}
	for _, section := range body.Sections {
		items = append(items, section.Items...)
	}
	if len(items) != 2 {
		t.Fatalf("found %+v, want the two songs", items)
	}
	for _, item := range items {
		switch item.Title {
		case "Back To Friends":
			if item.Owned == nil || item.Owned.TrackID != handler.OwnedTrackID(saved.Track.String()) || item.Owned.Status != music.AcquisitionStatusPending {
				t.Errorf("Back To Friends owned = %+v, want the saved track, pending", item.Owned)
			}
		default:
			if item.Owned != nil {
				t.Errorf("%s owned = %+v, want none: the listener did not save it", item.Title, item.Owned)
			}
		}
	}
}

func TestFind_AMissingQueryIsQRequired(t *testing.T) {
	rec := discServe(t, findRouter(t, &memory.LiveCatalog{}, roomyLimit), http.MethodGet, "/search", nil)

	assertErrorCode(t, rec, http.StatusBadRequest, "discovery.q_required")
}

func TestFind_AQueryOfOnlySpacesIsQRequired(t *testing.T) {
	rec := discServe(t, findRouter(t, &memory.LiveCatalog{}, roomyLimit), http.MethodGet, findPath("   "), nil)

	assertErrorCode(t, rec, http.StatusBadRequest, "discovery.q_required")
}

func TestFind_AQueryOfTwoHundredAndOneCharactersIsAnInvalidParam(t *testing.T) {
	rec := discServe(t, findRouter(t, &memory.LiveCatalog{}, roomyLimit), http.MethodGet, findPath(strings.Repeat("a", 201)), nil)

	assertErrorCode(t, rec, http.StatusBadRequest, "discovery.invalid_param")
}

func TestFind_NothingFoundIsAnEmptyAnswerNotAnError(t *testing.T) {
	rec := discServe(t, findRouter(t, &memory.LiveCatalog{}, roomyLimit), http.MethodGet, findPath("zzqx"), nil)

	discAssertStatus(t, rec, http.StatusOK)
	var body handler.FindResponse
	discDecodeJSON(t, rec, &body)
	if body.TopResult != nil || body.Sections == nil || len(body.Sections) != 0 {
		t.Errorf("answer = top %+v, sections %+v; want no top and an empty section list", body.TopResult, body.Sections)
	}
}

func TestFind_ATimedOutSourceIsAProviderTimeoutNotAnEmptyAnswer(t *testing.T) {
	catalog := &memory.LiveCatalog{Err: &find.SourceError{Reason: find.SourceTimedOut, Err: errors.New("deadline")}}

	rec := discServe(t, findRouter(t, catalog, roomyLimit), http.MethodGet, findPath("sombr"), nil)

	assertErrorCode(t, rec, http.StatusGatewayTimeout, "discovery.provider_timeout")
}

func TestFind_ARefusedSourceIsAProviderRateLimit(t *testing.T) {
	catalog := &memory.LiveCatalog{Err: &find.SourceError{Reason: find.SourceRefused, Err: errors.New("429")}}

	rec := discServe(t, findRouter(t, catalog, roomyLimit), http.MethodGet, findPath("sombr"), nil)

	assertErrorCode(t, rec, http.StatusServiceUnavailable, "discovery.provider_rate_limited")
}

func TestFind_AFailedSourceIsAProviderError(t *testing.T) {
	catalog := &memory.LiveCatalog{Err: &find.SourceError{Reason: find.SourceFailed, Err: errors.New("500")}}

	rec := discServe(t, findRouter(t, catalog, roomyLimit), http.MethodGet, findPath("sombr"), nil)

	assertErrorCode(t, rec, http.StatusBadGateway, "discovery.provider_error")
}

func TestFind_ASearchOverTheUsersLimitIsRateLimited(t *testing.T) {
	router := findRouter(t, &memory.LiveCatalog{}, handler.RequestLimit{Max: 2, Window: time.Minute})
	discServe(t, router, http.MethodGet, findPath("one"), nil)
	discServe(t, router, http.MethodGet, findPath("two"), nil)

	rec := discServe(t, router, http.MethodGet, findPath("three"), nil)

	assertErrorCode(t, rec, http.StatusTooManyRequests, "discovery.rate_limited")
}

type inlineLauncher struct{}

func (inlineLauncher) LaunchWithin(parent context.Context, _ string, _ time.Duration, fn func(ctx context.Context)) bool {
	fn(parent)
	return true
}

func storeMemory(t *testing.T, facts *memory.StoreFacts) *shellstore.Memory {
	t.Helper()
	m, err := shellstore.NewMemory(shellstore.MemoryDeps{
		Facts: facts, Queue: memory.NewStoreQueue(store.QueueCap), Launcher: inlineLauncher{}, Now: findNow,
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)), ReadTimeout: 50 * time.Millisecond, WriteTimeout: 250 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("NewMemory: %v", err)
	}
	return m
}

const storedGroup core.MusicBrainzID = "c1d2e3f4-a5b6-4c7d-8e9f-0a1b2c3d4e5f"

func lpCatalog() *memory.LiveCatalog {
	return &memory.LiveCatalog{Items: []find.Item{
		{Kind: find.KindAlbum, Title: "I Barely Know Her", Artists: []string{"sombr"}, Release: core.RecordTypeAlbum, Source: ytLink("MPREb_Va0lfSWvZTo")},
	}}
}

func TestFind_AStoredAlbumAnswersWithItsMusicBrainzYearAndCover(t *testing.T) {
	facts := memory.NewStoreFacts()
	link, err := store.NewLink(store.OutcomeLinked, []core.MusicBrainzID{storedGroup})
	if err != nil {
		t.Fatal(err)
	}
	key := store.Key{Kind: find.KindAlbum, YouTube: "MPREb_Va0lfSWvZTo"}
	cover := "https://coverartarchive.org/release-group/c1d2e3f4-a5b6-4c7d-8e9f-0a1b2c3d4e5f/front-500"
	if err := errors.Join(
		facts.SaveLink(t.Context(), key, link, findNow()),
		facts.SaveReleaseGroup(t.Context(), store.ReleaseGroup{MusicBrainz: storedGroup, Title: "I Barely Know Her", Release: core.RecordTypeEP, Year: 2025}, findNow()),
		facts.SaveCover(t.Context(), storedGroup, store.Cover{URL: cover, Found: true}, findNow()),
	); err != nil {
		t.Fatal(err)
	}

	rec := discServe(t, findRouterRemembering(t, lpCatalog(), roomyLimit, storeMemory(t, facts)), http.MethodGet, findPath("i barely know her"), nil)

	discAssertStatus(t, rec, http.StatusOK)
	var body handler.FindResponse
	discDecodeJSON(t, rec, &body)
	if body.TopResult == nil || body.TopResult.Year != 2025 || body.TopResult.ImageURL != cover {
		t.Errorf("top_result = %+v, want the year 2025 and the cover from MusicBrainz", body.TopResult)
	}
}

func TestFind_AFailingStoreStillAnswersWhatYouTubeFound(t *testing.T) {
	facts := memory.NewStoreFacts()
	facts.Err = errors.New("connection refused")

	rec := discServe(t, findRouterRemembering(t, lpCatalog(), roomyLimit, storeMemory(t, facts)), http.MethodGet, findPath("i barely know her"), nil)

	discAssertStatus(t, rec, http.StatusOK)
	var body handler.FindResponse
	discDecodeJSON(t, rec, &body)
	if body.TopResult == nil || body.TopResult.Title != "I Barely Know Her" || body.TopResult.Year != 0 {
		t.Errorf("top_result = %+v, want the YouTube album without a year from MusicBrainz", body.TopResult)
	}
}

func TestFind_TheAnswerCarriesTheSearchIDOfTheRecordedSearch(t *testing.T) {
	catalog := &memory.LiveCatalog{Items: []find.Item{
		{Kind: find.KindTrack, Title: "Bohemian Rhapsody", Artists: []string{"Queen"}, Source: ytLink("fJ9rUzIMcZQ")},
	}}
	events := &memory.FakeEventStore{}
	bg := memory.NewTracker(t)
	finder, err := shellfind.New(searchtest.FindDeps(t, bg, catalog, shellstore.NoMemory{}, events))
	if err != nil {
		t.Fatal(err)
	}
	h, err := handler.NewFindHandler(finder, roomyLimit, findNow)
	if err != nil {
		t.Fatal(err)
	}
	r := chi.NewRouter()
	r.Use(discAsTestUser)
	h.Mount(r)

	rec := discServe(t, r, http.MethodGet, findPath("bohemian rhapsody"), nil)
	bg.Wait()

	discAssertStatus(t, rec, http.StatusOK)
	var body struct {
		SearchID string `json:"search_id"`
	}
	discDecodeJSON(t, rec, &body)
	stored := events.Snapshot()
	if body.SearchID != searchtest.FindSearchID.String() {
		t.Errorf("search_id = %q, want %s", body.SearchID, searchtest.FindSearchID)
	}
	if len(stored) != 1 || stored[0].Type != event.InteractionTypeSearchPerformed || string(stored[0].SearchId) != body.SearchID || stored[0].UserId != discTestUserId {
		t.Errorf("stored %+v, want one search_performed of the signed-in user under the answered id", stored)
	}
}
