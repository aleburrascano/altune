package handler_test

import (
	"altune/api/search/internal/adapters/handler"
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/album"
	"altune/api/search/internal/core/favorite"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/core/store"
	"altune/api/search/internal/ports"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"testing"
	"time"

	shellalbum "altune/api/search/internal/shell/album"
	shellstore "altune/api/search/internal/shell/store"

	"github.com/go-chi/chi/v5"
)

const (
	lowWaterID    = "MPREb_mapleLow001"
	lowWaterGroup = core.MusicBrainzID("c1d2e3f4-a5b6-4c7d-8e9f-0a1b2c3d4e07")
)

type listenerShelf struct {
	tracks map[ids.UserId][]ports.OwnedTrack
	err    error
}

func (s listenerShelf) ListOwnedTracks(_ context.Context, userId ids.UserId) ([]ports.OwnedTrack, error) {
	return s.tracks[userId], s.err
}

func albumPath(id string) string { return "/search/albums/" + id }

func albumRouter(t *testing.T, catalog *memory.AlbumCatalog, mem shellalbum.Memory, shelf *listenerShelf) chi.Router {
	t.Helper()
	library, err := shellalbum.NewLibrary(slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatalf("NewLibrary: %v", err)
	}
	attachShelf(t, library, shelf)
	viewer, err := shellalbum.New(catalog, mem, library)
	if err != nil {
		t.Fatalf("shellalbum.New: %v", err)
	}
	h, err := handler.NewAlbumHandler(viewer, roomyLimit, findNow)
	if err != nil {
		t.Fatalf("NewAlbumHandler: %v", err)
	}
	r := chi.NewRouter()
	r.Use(discAsTestUser)
	h.Mount(r)
	return r
}

func attachShelf(t *testing.T, library *shellalbum.Library, shelf *listenerShelf) {
	t.Helper()
	if shelf == nil {
		return
	}
	if err := library.Attach(shellalbum.NewOwnershipReader(*shelf)); err != nil {
		t.Fatalf("Attach: %v", err)
	}
}

func watchLink(id string) core.ProviderLink {
	return core.ProviderLink{Provider: core.ProviderYouTube, ExternalID: core.ProviderExternalID(id), URL: "https://music.youtube.com/watch?v=" + id}
}

func lowWaterPage(t *testing.T) album.Page {
	t.Helper()
	id, err := album.NewID(lowWaterID)
	if err != nil {
		t.Fatalf("NewID: %v", err)
	}
	return album.Page{
		ID:     id,
		Source: browseLink(lowWaterID),
		Header: album.Header{
			Title: "Low Water", Artists: []string{"Maple Sails", "Dune Lanterns"}, Year: 2019, Release: core.RecordTypeAlbum, Explicit: true,
			Image: "https://lh3.googleusercontent.com/lowWater=w544-h544-l90-rj",
		},
		Tracks: []album.Track{
			{Title: "Harbour Song 1", Artists: []string{"Maple Sails", "Dune Lanterns"}, Length: music.KnownTrackLength(181), Number: 1, Source: watchLink("mapleSong01")},
			{Title: "Tide Pool (feat. Guest Tide)", Artists: []string{"Maple Sails", "Guest Tide"}, Length: music.KnownTrackLength(255), Number: 2, Explicit: true, Source: watchLink("mapleSong02")},
		},
	}
}

func lowWaterCatalog(t *testing.T) *memory.AlbumCatalog {
	t.Helper()
	page := lowWaterPage(t)
	return &memory.AlbumCatalog{Pages: map[album.ID]album.Page{page.ID: page}}
}

func getAlbum(t *testing.T, router chi.Router) handler.AlbumPageResponse {
	t.Helper()
	rec := discServe(t, router, http.MethodGet, albumPath(lowWaterID), nil)
	discAssertStatus(t, rec, http.StatusOK)
	var body handler.AlbumPageResponse
	discDecodeJSON(t, rec, &body)
	return body
}

func storedLowWater(t *testing.T) *memory.StoreFacts {
	t.Helper()
	facts := memory.NewStoreFacts()
	link, err := store.NewLink(store.OutcomeLinked, []core.MusicBrainzID{lowWaterGroup})
	if err != nil {
		t.Fatal(err)
	}
	ctx, now := t.Context(), findNow()
	barcode := store.Barcode("602475470012")
	if err := errors.Join(
		facts.SaveLink(ctx, store.Key{Kind: find.KindAlbum, YouTube: lowWaterID}, link, now),
		facts.SaveReleaseGroup(ctx, store.ReleaseGroup{
			MusicBrainz: lowWaterGroup, Title: "Low Water", Release: core.RecordTypeAlbum, Live: true, Year: 2019,
			Rating: store.Rating{Value: 4.5, Votes: 3, Known: true}, Tags: []store.Tag{{Name: "surf rock", Votes: 4, Genre: true}, {Name: "seen live", Votes: 9}},
		}, now),
		facts.SaveReleases(ctx, lowWaterGroup, store.Releases{Label: "Harbour Records", Barcode: barcode}, now),
		facts.SaveCopyright(ctx, barcode, store.Copyright{Text: "℗ 2019 Harbour Records", Found: true}, now),
	); err != nil {
		t.Fatal(err)
	}
	return facts
}

func TestAlbum_AnswersTheAlbumAndItsTracksFromYouTube(t *testing.T) {
	body := getAlbum(t, albumRouter(t, lowWaterCatalog(t), shellstore.NoMemory{}, &listenerShelf{}))

	a := body.Album
	if a.Title != "Low Water" || !slices.Equal(a.Artists, []string{"Maple Sails", "Dune Lanterns"}) || a.Year != 2019 || a.ReleaseType != handler.AlbumReleaseTypeAlbum ||
		!a.Explicit || a.ImageURL != "https://lh3.googleusercontent.com/lowWater=w544-h544-l90-rj" {
		t.Errorf("album = %+v, want Low Water by Maple Sails and Dune Lanterns, an explicit album of 2019 with its cover", a)
	}
	if len(a.Sources) != 1 || a.Sources[0] != (handler.ProviderLink{Provider: core.ProviderYouTube, ExternalID: lowWaterID, URL: "https://music.youtube.com/browse/" + lowWaterID}) {
		t.Errorf("sources = %+v, want the album link", a.Sources)
	}
	if want := music.AlbumIdentityKey("Low Water", "Maple Sails, Dune Lanterns"); a.IdentityKey != want {
		t.Errorf("identity key = %q, want %q: the key /search sends for Low Water by all its artists, as saved tracks name them", a.IdentityKey, want)
	}
	if len(body.Tracks) != 2 {
		t.Fatalf("tracks = %+v, want two", body.Tracks)
	}
	second := body.Tracks[1]
	if second.Title != "Tide Pool (feat. Guest Tide)" || !slices.Equal(second.Artists, []string{"Maple Sails", "Guest Tide"}) || second.DurationSeconds != 255 ||
		second.TrackNumber != 2 || !second.Explicit || len(second.Sources) != 1 || second.Sources[0].ExternalID != "mapleSong02" || second.Owned != nil {
		t.Errorf("second track = %+v, want Tide Pool by Maple Sails and Guest Tide, 255 s, number 2, explicit, with its watch link, not owned", second)
	}
}

func TestAlbum_TheAlbumCarriesTheKeyItsFavouriteIsStoredUnder(t *testing.T) {
	body := getAlbum(t, albumRouter(t, lowWaterCatalog(t), shellstore.NoMemory{}, &listenerShelf{}))

	if want := favorite.FavoriteKey(core.ResultKindAlbum, "Low Water", "Maple Sails, Dune Lanterns"); body.Album.FavoriteKey != want {
		t.Errorf("favorite key = %q, want %q: the key /search sends for Low Water by all its artists, so the heart reads and toggles one favourite", body.Album.FavoriteKey, want)
	}
}

func TestAlbum_AnIDThatIsNotMPREbAndElevenCharactersIsAnInvalidParameter(t *testing.T) {
	rec := discServe(t, albumRouter(t, lowWaterCatalog(t), shellstore.NoMemory{}, &listenerShelf{}), http.MethodGet, albumPath("MPREb_short"), nil)

	assertErrorCode(t, rec, http.StatusBadRequest, "discovery.invalid_param")
}

func TestAlbum_AnAlbumYouTubeDoesNotKnowIsContentUnserved(t *testing.T) {
	rec := discServe(t, albumRouter(t, &memory.AlbumCatalog{}, shellstore.NoMemory{}, &listenerShelf{}), http.MethodGet, albumPath(lowWaterID), nil)

	assertErrorCode(t, rec, http.StatusNotFound, "discovery.content_unserved")
}

func TestAlbum_YouTubeRefusingTimingOutOrFailingGivesTheErrorsSearchGives(t *testing.T) {
	for _, c := range []struct {
		reason find.SourceErrorReason
		status int
		code   string
	}{
		{find.SourceRefused, http.StatusServiceUnavailable, "discovery.provider_rate_limited"},
		{find.SourceTimedOut, http.StatusGatewayTimeout, "discovery.provider_timeout"},
		{find.SourceFailed, http.StatusBadGateway, "discovery.provider_error"},
	} {
		t.Run(c.code, func(t *testing.T) {
			catalog := &memory.AlbumCatalog{Err: &find.SourceError{Reason: c.reason, Err: errors.New("youtube")}}

			rec := discServe(t, albumRouter(t, catalog, shellstore.NoMemory{}, &listenerShelf{}), http.MethodGet, albumPath(lowWaterID), nil)

			assertErrorCode(t, rec, c.status, c.code)
		})
	}
}

func TestAlbum_AStoredAlbumAnswersItsTypeLabelGenresRatingAndCopyright(t *testing.T) {
	body := getAlbum(t, albumRouter(t, lowWaterCatalog(t), storeMemory(t, storedLowWater(t)), &listenerShelf{}))

	a := body.Album
	if a.ReleaseType != handler.AlbumReleaseTypeLive || a.Label != "Harbour Records" || !slices.Equal(a.Genres, []string{"surf rock"}) ||
		a.Rating == nil || *a.Rating != (handler.AlbumRatingDTO{Value: 4.5, Votes: 3}) || a.Copyright != "℗ 2019 Harbour Records" {
		t.Errorf("album = %+v, want a live album on Harbour Records, surf rock, rated 4.5 by 3, with its copyright", a)
	}
}

func TestAlbum_AFailingStoreStillAnswersWhatYouTubeFound(t *testing.T) {
	facts := storedLowWater(t)
	facts.Err = errors.New("connection refused")

	body := getAlbum(t, albumRouter(t, lowWaterCatalog(t), storeMemory(t, facts), &listenerShelf{}))

	if body.Album.Title != "Low Water" || body.Album.ReleaseType != handler.AlbumReleaseTypeAlbum || body.Album.Label != "" || body.Album.Rating != nil || len(body.Tracks) != 2 {
		t.Errorf("body = %+v, want YouTube's album and tracks with no store facts", body)
	}
}

func TestAlbum_ATrackTheListenerOwnsAnswersItsLibraryIDAndStatus(t *testing.T) {
	song := ids.NewTrackId()
	shelf := &listenerShelf{tracks: map[ids.UserId][]ports.OwnedTrack{
		discTestUserId: {{TrackID: song.String(), Title: "Tide Pool (feat. Guest Tide)", Artist: "Maple Sails, Guest Tide", AcquisitionStatus: "pending"}},
	}}

	body := getAlbum(t, albumRouter(t, lowWaterCatalog(t), shellstore.NoMemory{}, shelf))

	if len(body.Tracks) != 2 || body.Tracks[0].Owned != nil {
		t.Fatalf("tracks = %+v, want the first not owned", body.Tracks)
	}
	if o := body.Tracks[1].Owned; o == nil || *o != (handler.OwnedTrackDTO{TrackID: handler.OwnedTrackID(song.String()), Status: music.AcquisitionStatusPending}) {
		t.Errorf("owned = %+v, want %s pending", o, song)
	}
}

func TestAlbum_AnotherListenersLibraryOwnsNothingHere(t *testing.T) {
	shelf := &listenerShelf{tracks: map[ids.UserId][]ports.OwnedTrack{
		ids.NewUserId(ids.Real()): {{TrackID: ids.NewTrackId().String(), Title: "Harbour Song 1", Artist: "Maple Sails, Dune Lanterns", AcquisitionStatus: "ready"}},
	}}

	body := getAlbum(t, albumRouter(t, lowWaterCatalog(t), shellstore.NoMemory{}, shelf))

	if len(body.Tracks) != 2 || body.Tracks[0].Owned != nil || body.Tracks[1].Owned != nil || body.Tracks[0].Title != "Harbour Song 1" {
		t.Errorf("tracks = %+v, want both tracks and neither owned", body.Tracks)
	}
}

func TestAlbum_AFailingLibraryStillAnswersTheTracksWithoutOwnership(t *testing.T) {
	shelf := &listenerShelf{err: errors.New("connection refused")}

	body := getAlbum(t, albumRouter(t, lowWaterCatalog(t), shellstore.NoMemory{}, shelf))

	if len(body.Tracks) != 2 || body.Tracks[0].Owned != nil || body.Tracks[1].Owned != nil || body.Album.Title != "Low Water" {
		t.Errorf("body = %+v, want the album and both tracks, none owned", body)
	}
}

func TestAlbum_ThePageQueuesTheAlbumAndNoTrack(t *testing.T) {
	queue := memory.NewStoreQueue(store.QueueCap)
	mem, err := shellstore.NewMemory(shellstore.MemoryDeps{
		Facts: memory.NewStoreFacts(), Queue: queue, Launcher: inlineLauncher{}, Now: findNow,
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)), ReadTimeout: 50 * time.Millisecond, WriteTimeout: 250 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}

	getAlbum(t, albumRouter(t, lowWaterCatalog(t), mem, &listenerShelf{}))

	due, err := queue.Due(t.Context(), findNow(), 20)
	if err != nil {
		t.Fatal(err)
	}
	want := []store.Wanted{{Key: store.Key{Kind: find.KindAlbum, YouTube: lowWaterID}, Title: "Low Water", Artist: "Maple Sails", Release: core.RecordTypeAlbum}}
	got := make([]store.Wanted, len(due))
	for i, d := range due {
		got[i] = d.Wanted
	}
	if !slices.Equal(got, want) {
		t.Errorf("queued = %+v, want the album only", got)
	}
}

func TestAlbum_AValueNotKnownIsLeftOutAndTheListsAreNeverNull(t *testing.T) {
	page := lowWaterPage(t)
	page.Header = album.Header{Title: "Low Water", Artists: []string{"Maple Sails"}}
	page.Tracks = []album.Track{{Title: "Harbour Song 1", Artists: []string{"Maple Sails"}, Number: 1, Source: watchLink("mapleSong01")}}
	catalog := &memory.AlbumCatalog{Pages: map[album.ID]album.Page{page.ID: page}}

	rec := discServe(t, albumRouter(t, catalog, shellstore.NoMemory{}, &listenerShelf{}), http.MethodGet, albumPath(lowWaterID), nil)

	discAssertStatus(t, rec, http.StatusOK)
	var body struct {
		Album  map[string]json.RawMessage   `json:"album"`
		Tracks []map[string]json.RawMessage `json:"tracks"`
	}
	discDecodeJSON(t, rec, &body)
	for _, field := range []string{"year", "release_type", "image_url", "label", "rating", "copyright"} {
		if _, sent := body.Album[field]; sent {
			t.Errorf("album sends %s = %s, want it left out when not known", field, body.Album[field])
		}
	}
	if string(body.Album["genres"]) != "[]" {
		t.Errorf("genres = %s, want an empty list", body.Album["genres"])
	}
	if len(body.Tracks) != 1 {
		t.Fatalf("tracks = %+v, want one", body.Tracks)
	}
	for _, field := range []string{"duration_seconds", "owned"} {
		if _, sent := body.Tracks[0][field]; sent {
			t.Errorf("track sends %s = %s, want it left out when not known", field, body.Tracks[0][field])
		}
	}
}
