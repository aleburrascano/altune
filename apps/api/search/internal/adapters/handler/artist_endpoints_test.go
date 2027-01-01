package handler_test

import (
	"altune/api/search/internal/adapters/handler"
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/album"
	"altune/api/search/internal/core/artist"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/core/store"
	shellartist "altune/api/search/internal/shell/artist"
	shellstore "altune/api/search/internal/shell/store"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
)

const (
	mapleChannel = "UCmapleSailsChannel00001"
	pierGroup    = core.MusicBrainzID("c1d2e3f4-a5b6-4c7d-8e9f-0a1b2c3d4e01")
	bestOfGroup  = core.MusicBrainzID("c1d2e3f4-a5b6-4c7d-8e9f-0a1b2c3d4e02")
	mapleArtist  = core.MusicBrainzID("a74b1b7f-71a5-4011-9441-d0b5e4122799")
)

func artistPath(channel string) string { return "/search/artists/" + channel }

func artistRouter(t *testing.T, catalog *memory.ArtistCatalog, mem shellartist.Memory) chi.Router {
	t.Helper()
	return artistRouterOwning(t, catalog, mem, memory.OwnedSongs{})
}

func artistRouterOwning(t *testing.T, catalog *memory.ArtistCatalog, mem shellartist.Memory, owned memory.OwnedSongs) chi.Router {
	t.Helper()
	viewer, err := shellartist.New(catalog, mem, owned)
	if err != nil {
		t.Fatalf("shellartist.New: %v", err)
	}
	h, err := handler.NewArtistHandler(viewer, roomyLimit, findNow)
	if err != nil {
		t.Fatalf("NewArtistHandler: %v", err)
	}
	r := chi.NewRouter()
	r.Use(discAsTestUser)
	h.Mount(r)
	return r
}

func mapleChannelOf(t *testing.T) artist.Channel {
	t.Helper()
	channel, err := artist.NewChannel(mapleChannel)
	if err != nil {
		t.Fatalf("NewChannel: %v", err)
	}
	return channel
}

func browseLink(id string) core.ProviderLink {
	return core.ProviderLink{Provider: core.ProviderYouTube, ExternalID: core.ProviderExternalID(id), URL: "https://music.youtube.com/browse/" + id}
}

func release(title, id string, release core.RecordType) find.Item {
	return find.Item{Kind: find.KindAlbum, Title: title, Artists: []string{"Maple Sails"}, Year: 2020, Release: release, Image: "https://lh3.googleusercontent.com/" + id, Source: browseLink(id)}
}

func maplePage(t *testing.T) artist.Page {
	t.Helper()
	songs := make([]find.Item, 5)
	for i := range songs {
		songs[i] = find.Item{Kind: find.KindTrack, Title: fmt.Sprintf("Harbour Song %d", i+1), Artists: []string{"Maple Sails"}, Album: "Low Water", Source: ytLink(fmt.Sprintf("mapleSong%02d", i+1))}
	}
	return artist.Page{
		Channel: mapleChannelOf(t),
		Header: artist.Header{
			Name: "Maple Sails", Image: "https://lh3.googleusercontent.com/maple", Audience: "1.77M monthly audience", Views: 205716768,
			Description: "Maple Sails is a band.\n\nFrom Wikipedia under Creative Commons Attribution CC-BY-SA 3.0",
		},
		TopSongs: songs,
		Albums:   artist.Releases{Items: []find.Item{release("Low Water", "MPREb_lowWater", core.RecordTypeAlbum), release("Live at the Pier", "MPREb_pier", core.RecordTypeAlbum), release("Best Of", "MPREb_best", core.RecordTypeAlbum)}},
		Singles:  artist.Releases{Items: []find.Item{release("Shore EP", "MPREb_shore", core.RecordTypeEP), release("Tide", "MPREb_tide", core.RecordTypeSingle)}},
		Fans:     []find.Item{{Kind: find.KindArtist, Title: "Quiet Ferry", Image: "https://lh3.googleusercontent.com/ferry", Source: browseLink("UCquietFerryChannel00001")}},
	}
}

func mapleCatalog(t *testing.T, page artist.Page) *memory.ArtistCatalog {
	t.Helper()
	return &memory.ArtistCatalog{Pages: map[artist.Channel]artist.Page{page.Channel: page}}
}

func sectionKinds(body handler.ArtistPageResponse) []handler.ArtistSectionKind {
	out := make([]handler.ArtistSectionKind, len(body.Sections))
	for i, s := range body.Sections {
		out[i] = s.Kind
	}
	return out
}

func sectionOf(t *testing.T, body handler.ArtistPageResponse, kind handler.ArtistSectionKind) handler.ArtistSectionDTO {
	t.Helper()
	for _, s := range body.Sections {
		if s.Kind == kind {
			return s
		}
	}
	t.Fatalf("sections = %v, want one of kind %s", sectionKinds(body), kind)
	return handler.ArtistSectionDTO{}
}

func itemTitles(items []handler.FoundItemDTO) []string {
	out := make([]string, len(items))
	for i, item := range items {
		out[i] = item.Title
	}
	return out
}

func getArtist(t *testing.T, router chi.Router) handler.ArtistPageResponse {
	t.Helper()
	rec := discServe(t, router, http.MethodGet, artistPath(mapleChannel), nil)
	discAssertStatus(t, rec, http.StatusOK)
	var body handler.ArtistPageResponse
	discDecodeJSON(t, rec, &body)
	return body
}

func TestArtist_ASavedTopSongCarriesItsOwnedTrack(t *testing.T) {
	saved := find.Owned{Track: ids.NewTrackId(), Status: music.AcquisitionReady}
	owned := memory.OwnedSongs{Songs: map[ids.UserId]map[string]find.Owned{discTestUserId: {music.TrackIdentityKey("Harbour Song 2", "Maple Sails"): saved}}}

	body := getArtist(t, artistRouterOwning(t, mapleCatalog(t, maplePage(t)), shellstore.NoMemory{}, owned))

	top := body.Sections[0]
	if top.Kind != handler.ArtistSectionKindTopSongs || len(top.Items) != 5 {
		t.Fatalf("first section = %+v, want the five top songs", top)
	}
	want := handler.OwnedTrackDTO{TrackID: handler.OwnedTrackID(saved.Track.String()), Status: music.AcquisitionStatusReady}
	if got := top.Items[1].Owned; got == nil || *got != want {
		t.Errorf("Harbour Song 2 owned = %+v, want the saved track, ready", got)
	}
	for i, song := range top.Items {
		if i != 1 && song.Owned != nil {
			t.Errorf("%s owned = %+v, want none: the listener did not save it", song.Title, song.Owned)
		}
	}
}

func TestArtist_AnswersTheArtistAndItsSectionsInOrderFromYouTube(t *testing.T) {
	body := getArtist(t, artistRouter(t, mapleCatalog(t, maplePage(t)), shellstore.NoMemory{}))

	a := body.Artist
	if a.ImageURL != "https://lh3.googleusercontent.com/maple" || a.Audience != "1.77M monthly audience" || a.Views != 205716768 ||
		a.Description != "Maple Sails is a band.\n\nFrom Wikipedia under Creative Commons Attribution CC-BY-SA 3.0" {
		t.Errorf("artist = %+v, want Maple Sails's photo, audience, views and the whole About text", a)
	}
	if a.Genres == nil || len(a.Genres) != 0 || a.Rating != nil || a.Area != "" {
		t.Errorf("artist = %+v, want no genre, no rating and no area", a)
	}
	want := []handler.ArtistSectionKind{handler.ArtistSectionKindTopSongs, handler.ArtistSectionKindAlbums, handler.ArtistSectionKindEPs, handler.ArtistSectionKindSingles, handler.ArtistSectionKindFansAlsoLike}
	if !slices.Equal(sectionKinds(body), want) {
		t.Errorf("sections = %v, want %v", sectionKinds(body), want)
	}
	top := sectionOf(t, body, handler.ArtistSectionKindTopSongs)
	if len(top.Items) != 5 || top.Items[0].Kind != handler.ResultKindNameTrack || top.Items[0].Album != "Low Water" {
		t.Errorf("top songs = %+v, want five songs of Low Water", top)
	}
	albums := sectionOf(t, body, handler.ArtistSectionKindAlbums)
	if !slices.Equal(itemTitles(albums.Items), []string{"Low Water", "Live at the Pier", "Best Of"}) || albums.Items[0].Year != 2020 {
		t.Errorf("albums = %+v, want the three albums of 2020", albums)
	}
	if fans := sectionOf(t, body, handler.ArtistSectionKindFansAlsoLike); len(fans.Items) != 1 || fans.Items[0].Kind != handler.ResultKindNameArtist || fans.Items[0].Sources[0].ExternalID != "UCquietFerryChannel00001" {
		t.Errorf("fans also like = %+v, want Quiet Ferry with its channel", fans)
	}
	if body.Partial == nil || len(body.Partial) != 0 {
		t.Errorf("partial = %#v, want an empty list", body.Partial)
	}
}

func TestArtist_AChannelThatIsNotUCAndTwentyTwoCharactersIsAnInvalidParameter(t *testing.T) {
	rec := discServe(t, artistRouter(t, mapleCatalog(t, maplePage(t)), shellstore.NoMemory{}), http.MethodGet, artistPath("UCtooShort"), nil)

	assertErrorCode(t, rec, http.StatusBadRequest, "discovery.invalid_param")
}

func TestArtist_AChannelYouTubeDoesNotKnowIsContentUnserved(t *testing.T) {
	rec := discServe(t, artistRouter(t, &memory.ArtistCatalog{}, shellstore.NoMemory{}), http.MethodGet, artistPath(mapleChannel), nil)

	assertErrorCode(t, rec, http.StatusNotFound, "discovery.content_unserved")
}

func TestArtist_YouTubeRefusingTimingOutOrFailingGivesTheErrorsSearchGives(t *testing.T) {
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
			catalog := &memory.ArtistCatalog{Err: &find.SourceError{Reason: c.reason, Err: errors.New("youtube")}}

			rec := discServe(t, artistRouter(t, catalog, shellstore.NoMemory{}), http.MethodGet, artistPath(mapleChannel), nil)

			assertErrorCode(t, rec, c.status, c.code)
		})
	}
}

func storedMaple(t *testing.T) *memory.StoreFacts {
	t.Helper()
	facts := memory.NewStoreFacts()
	link := func(members ...core.MusicBrainzID) store.Link {
		l, err := store.NewLink(store.OutcomeLinked, members)
		if err != nil {
			t.Fatal(err)
		}
		return l
	}
	ctx, now := t.Context(), findNow()
	if err := errors.Join(
		facts.SaveLink(ctx, store.Key{Kind: find.KindArtist, YouTube: mapleChannel}, link(mapleArtist), now),
		facts.SaveArtist(ctx, store.Artist{
			MusicBrainz: mapleArtist, Name: "Maple Sails", Area: "Canada", Rating: store.Rating{Value: 4.5, Votes: 3, Known: true},
			Tags: []store.Tag{{Name: "surf rock", Votes: 4, Genre: true}, {Name: "seen live", Votes: 9}},
		}, now),
		facts.SaveLink(ctx, store.Key{Kind: find.KindAlbum, YouTube: "MPREb_pier"}, link(pierGroup), now),
		facts.SaveReleaseGroup(ctx, store.ReleaseGroup{MusicBrainz: pierGroup, Title: "Live at the Pier", Release: core.RecordTypeAlbum, Live: true, Year: 2019}, now),
		facts.SaveLink(ctx, store.Key{Kind: find.KindAlbum, YouTube: "MPREb_best"}, link(bestOfGroup), now),
		facts.SaveReleaseGroup(ctx, store.ReleaseGroup{MusicBrainz: bestOfGroup, Title: "Best Of", Release: core.RecordTypeCompilation}, now),
	); err != nil {
		t.Fatal(err)
	}
	return facts
}

func TestArtist_AStoredArtistAnswersItsAreaGenresAndRating(t *testing.T) {
	body := getArtist(t, artistRouter(t, mapleCatalog(t, maplePage(t)), storeMemory(t, storedMaple(t))))

	a := body.Artist
	if a.Area != "Canada" || !slices.Equal(a.Genres, []string{"surf rock"}) || a.Rating == nil || *a.Rating != (handler.ArtistRatingDTO{Value: 4.5, Votes: 3}) {
		t.Errorf("artist = %+v, want Canada, surf rock and rated 4.5 by 3", a)
	}
}

func TestArtist_AlbumsTheStoreLinksToLiveAndCompilationGroupsGetTheirOwnSections(t *testing.T) {
	body := getArtist(t, artistRouter(t, mapleCatalog(t, maplePage(t)), storeMemory(t, storedMaple(t))))

	want := []handler.ArtistSectionKind{
		handler.ArtistSectionKindTopSongs, handler.ArtistSectionKindAlbums, handler.ArtistSectionKindEPs, handler.ArtistSectionKindSingles,
		handler.ArtistSectionKindLive, handler.ArtistSectionKindCompilations, handler.ArtistSectionKindFansAlsoLike,
	}
	if !slices.Equal(sectionKinds(body), want) {
		t.Fatalf("sections = %v, want %v", sectionKinds(body), want)
	}
	if albums := itemTitles(sectionOf(t, body, handler.ArtistSectionKindAlbums).Items); !slices.Equal(albums, []string{"Low Water"}) {
		t.Errorf("albums = %v, want Low Water only", albums)
	}
	live := sectionOf(t, body, handler.ArtistSectionKindLive)
	if len(live.Items) != 1 || live.Items[0].Title != "Live at the Pier" {
		t.Errorf("live = %+v, want Live at the Pier", live)
	}
	comp := sectionOf(t, body, handler.ArtistSectionKindCompilations)
	if len(comp.Items) != 1 || comp.Items[0].Title != "Best Of" {
		t.Errorf("compilations = %+v, want Best Of", comp)
	}
}

func storedMapleAppearance(t *testing.T) *memory.StoreFacts {
	t.Helper()
	facts := storedMaple(t)
	id, err := album.NewID("MPREb_harderEver1")
	if err != nil {
		t.Fatal(err)
	}
	hit := artist.AlbumHit{
		ID: id, URL: "https://music.youtube.com/browse/MPREb_harderEver1", Title: "Harder Than Ever", Artists: []string{"Lil Baby", "Maple Sails"},
		Release: core.RecordTypeAlbum, Year: 2018, Image: "https://lh3.googleusercontent.com/harder", Explicit: true,
	}
	link, err := artist.NewAppearanceLink(artist.AppearanceLinked, hit)
	if err != nil {
		t.Fatal(err)
	}
	ctx, now := t.Context(), findNow()
	candidate := store.AppearanceCandidate{Collection: "1384782173", Title: "Harder Than Ever", Lead: "Lil Baby", Release: core.RecordTypeAlbum}
	if err := errors.Join(
		facts.SaveAppearances(ctx, mapleChannel, []store.AppearanceCandidate{candidate}, now),
		facts.SaveAppearanceLink(ctx, mapleChannel, "1384782173", link, now),
	); err != nil {
		t.Fatal(err)
	}
	return facts
}

func TestArtist_AnAlbumTheArtistAppearsOnIsAnAppearsOnItemBeforeFansAlsoLike(t *testing.T) {
	body := getArtist(t, artistRouter(t, mapleCatalog(t, maplePage(t)), storeMemory(t, storedMapleAppearance(t))))

	kinds := sectionKinds(body)
	if len(kinds) < 2 || kinds[len(kinds)-2] != handler.ArtistSectionKindAppearsOn || kinds[len(kinds)-1] != handler.ArtistSectionKindFansAlsoLike {
		t.Fatalf("sections = %v, want appears_on just before fans_also_like", kinds)
	}
	items := sectionOf(t, body, handler.ArtistSectionKindAppearsOn).Items
	if len(items) != 1 {
		t.Fatalf("appears on = %+v, want one album", items)
	}
	got := items[0]
	if got.Kind != handler.ResultKindNameAlbum || got.Title != "Harder Than Ever" || !slices.Equal(got.Artists, []string{"Lil Baby", "Maple Sails"}) || got.Year != 2018 ||
		got.ImageURL != "https://lh3.googleusercontent.com/harder" || !got.Explicit || got.IdentityKey == "" || got.FavoriteKey == "" {
		t.Errorf("item = %+v, want Harder Than Ever by Lil Baby and Maple Sails, 2018, explicit, with its cover and keys", got)
	}
	if len(got.Sources) != 1 || got.Sources[0].ExternalID != "MPREb_harderEver1" || got.Sources[0].URL != "https://music.youtube.com/browse/MPREb_harderEver1" {
		t.Errorf("sources = %+v, want the YouTube Music album", got.Sources)
	}
	if slices.Contains(body.Partial, handler.ArtistSectionKindAppearsOn) {
		t.Errorf("partial = %v, want appears_on never partial", body.Partial)
	}
}

func TestArtist_AFailingStoreStillAnswersWhatYouTubeFound(t *testing.T) {
	facts := storedMaple(t)
	facts.Err = errors.New("connection refused")

	body := getArtist(t, artistRouter(t, mapleCatalog(t, maplePage(t)), storeMemory(t, facts)))

	if body.Artist.Area != "" || slices.Contains(sectionKinds(body), handler.ArtistSectionKindLive) || len(sectionOf(t, body, handler.ArtistSectionKindAlbums).Items) != 3 {
		t.Errorf("body = %+v, want the YouTube page with no store facts", body)
	}
}

func TestArtist_AFullListThatCouldNotBeReadShowsWhatThePageHadAndIsPartial(t *testing.T) {
	page := maplePage(t)
	page.Singles.Partial = true

	body := getArtist(t, artistRouter(t, mapleCatalog(t, page), shellstore.NoMemory{}))

	if !slices.Equal(itemTitles(sectionOf(t, body, handler.ArtistSectionKindEPs).Items), []string{"Shore EP"}) || !slices.Equal(itemTitles(sectionOf(t, body, handler.ArtistSectionKindSingles).Items), []string{"Tide"}) {
		t.Error("EPs and singles, want Shore EP and Tide from the page")
	}
	if want := []handler.ArtistSectionKind{handler.ArtistSectionKindEPs, handler.ArtistSectionKindSingles}; !slices.Equal(body.Partial, want) {
		t.Errorf("partial = %v, want %v", body.Partial, want)
	}
}

func TestArtist_ThePageQueuesTheArtistAndEveryRelease(t *testing.T) {
	queue := memory.NewStoreQueue(store.QueueCap)
	mem, err := shellstore.NewMemory(shellstore.MemoryDeps{
		Facts: memory.NewStoreFacts(), Queue: queue, Launcher: inlineLauncher{}, Now: findNow,
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)), ReadTimeout: 50 * time.Millisecond, WriteTimeout: 250 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}

	getArtist(t, artistRouter(t, mapleCatalog(t, maplePage(t)), mem))

	due, err := queue.Due(t.Context(), findNow(), 20)
	if err != nil {
		t.Fatal(err)
	}
	keys := make([]core.ProviderExternalID, len(due))
	for i, d := range due {
		keys[i] = d.Wanted.Key.YouTube
	}
	want := []core.ProviderExternalID{mapleChannel, "MPREb_lowWater", "MPREb_pier", "MPREb_best", "MPREb_shore", "MPREb_tide"}
	if !slices.Equal(keys, want) {
		t.Errorf("queued = %v, want the artist and its five releases", keys)
	}
}
