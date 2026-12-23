package artist_test

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/artist"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/core/store"
	"fmt"
	"slices"
	"testing"
	"time"
)

const (
	viewChannelID = "UCmapleSailsChannel00001"
	liveGroup     = core.MusicBrainzID("c1d2e3f4-a5b6-4c7d-8e9f-0a1b2c3d4e01")
	bestOfGroup   = core.MusicBrainzID("c1d2e3f4-a5b6-4c7d-8e9f-0a1b2c3d4e02")
	plainGroup    = core.MusicBrainzID("c1d2e3f4-a5b6-4c7d-8e9f-0a1b2c3d4e03")
	mapleArtist   = core.MusicBrainzID("a74b1b7f-71a5-4011-9441-d0b5e4122799")
)

var viewNow = time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)

func viewChannel(t *testing.T) artist.Channel {
	t.Helper()
	channel, err := artist.NewChannel(viewChannelID)
	if err != nil {
		t.Fatalf("NewChannel: %v", err)
	}
	return channel
}

func yt(id string) core.ProviderLink {
	return core.ProviderLink{Provider: core.ProviderYouTube, ExternalID: core.ProviderExternalID(id), URL: "https://music.youtube.com/browse/" + id}
}

func songs(n int) []find.Item {
	out := make([]find.Item, n)
	for i := range out {
		out[i] = find.Item{Kind: find.KindTrack, Title: fmt.Sprintf("Harbour Song %d", i+1), Artists: []string{"Maple Sails"}, Source: yt(fmt.Sprintf("song%02d", i+1))}
	}
	return out
}

func album(title, id string, release core.RecordType) find.Item {
	return find.Item{Kind: find.KindAlbum, Title: title, Artists: []string{"Maple Sails"}, Year: 2020, Release: release, Source: yt(id)}
}

func fans(n int) []find.Item {
	out := make([]find.Item, n)
	for i := range out {
		out[i] = find.Item{Kind: find.KindArtist, Title: fmt.Sprintf("Fan Band %d", i+1), Source: yt(fmt.Sprintf("UCfanBand%015d", i+1))}
	}
	return out
}

func basicPage(t *testing.T) artist.Page {
	t.Helper()
	return artist.Page{
		Channel:      viewChannel(t),
		Header:       artist.Header{Name: "Maple Sails", Image: "https://lh3.googleusercontent.com/maple", Description: "About the band.", Audience: "1.77M monthly audience", Views: 205716768},
		TopSongs:     songs(5),
		MoreTopSongs: true,
		Albums:       artist.Releases{Items: []find.Item{album("Low Water", "MPREb_lowWater", core.RecordTypeAlbum), album("Live at the Pier", "MPREb_pier", core.RecordTypeAlbum), album("Best Of", "MPREb_best", core.RecordTypeAlbum)}},
		Singles:      artist.Releases{Items: []find.Item{album("Tide", "MPREb_tide", core.RecordTypeSingle), album("Shore EP", "MPREb_shore", core.RecordTypeEP)}},
		Fans:         fans(3),
	}
}

func albumKey(id string) store.Key {
	return store.Key{Kind: find.KindAlbum, YouTube: core.ProviderExternalID(id)}
}

func linkedAt(t *testing.T, at time.Time, members ...core.MusicBrainzID) store.StoredLink {
	t.Helper()
	link, err := store.NewLink(store.OutcomeLinked, members)
	if err != nil {
		t.Fatalf("NewLink: %v", err)
	}
	return store.StoredLink{Link: link, Version: store.RuleVersion, At: at}
}

func storedGroup(t *testing.T, at time.Time, member store.Member) store.Recalled {
	t.Helper()
	return store.Recalled{Link: linkedAt(t, at, member.MusicBrainz), Members: []store.Member{member}}
}

func kinds(view artist.View) []artist.SectionKind {
	out := make([]artist.SectionKind, len(view.Sections))
	for i, s := range view.Sections {
		out[i] = s.Kind
	}
	return out
}

func section(t *testing.T, view artist.View, kind artist.SectionKind) artist.Section {
	t.Helper()
	for _, s := range view.Sections {
		if s.Kind == kind {
			return s
		}
	}
	t.Fatalf("sections = %v, want one of kind %d", kinds(view), kind)
	return artist.Section{}
}

func titles(s artist.Section) []string {
	out := make([]string, len(s.Results))
	for i, r := range s.Results {
		out[i] = r.Title
	}
	return out
}

func TestViewOf_TheSectionsComeInTheOrderTopSongsAlbumsEPsSinglesFansAlsoLike(t *testing.T) {
	view := artist.ViewOf(artist.Known{Page: basicPage(t), Stored: artist.Stored{At: viewNow}})

	want := []artist.SectionKind{artist.SectionTopSongs, artist.SectionAlbums, artist.SectionEPs, artist.SectionSingles, artist.SectionFansAlsoLike}
	if !slices.Equal(kinds(view), want) {
		t.Errorf("sections = %v, want %v", kinds(view), want)
	}
}

func TestViewOf_TheHeaderNamesTheArtistWithItsPhotoAboutAudienceViewsAndChannelLink(t *testing.T) {
	view := artist.ViewOf(artist.Known{Page: basicPage(t), Stored: artist.Stored{At: viewNow}})

	a := view.Artist
	if a.Name != "Maple Sails" || a.Image != "https://lh3.googleusercontent.com/maple" || a.Description != "About the band." || a.Audience != "1.77M monthly audience" || a.Views != 205716768 {
		t.Errorf("artist = %+v, want Maple Sails with its photo, about text, audience and views", a)
	}
	if a.Channel != viewChannel(t) || a.Source != (core.ProviderLink{Provider: core.ProviderYouTube, ExternalID: viewChannelID, URL: "https://music.youtube.com/channel/" + viewChannelID}) {
		t.Errorf("artist source = %+v, want the YouTube Music channel link", a.Source)
	}
}

func TestViewOf_TopSongsShowFiveAndSayWhenYouTubeHasMore(t *testing.T) {
	page := basicPage(t)
	page.TopSongs = songs(7)

	top := section(t, artist.ViewOf(artist.Known{Page: page, Stored: artist.Stored{At: viewNow}}), artist.SectionTopSongs)

	if len(top.Results) != 5 || top.Results[4].Title != "Harbour Song 5" || !top.HasMore {
		t.Errorf("top songs = %v, has more %v; want the first five and more", titles(top), top.HasMore)
	}
}

func TestViewOf_FansAlsoLikeShowsTenArtists(t *testing.T) {
	page := basicPage(t)
	page.Fans = fans(12)

	got := section(t, artist.ViewOf(artist.Known{Page: page, Stored: artist.Stored{At: viewNow}}), artist.SectionFansAlsoLike)

	if len(got.Results) != 10 || got.Results[9].Title != "Fan Band 10" || got.HasMore || got.Results[0].Kind != find.KindArtist {
		t.Errorf("fans also like = %v, has more %v; want the first ten artists and no more", titles(got), got.HasMore)
	}
}

func TestViewOf_SinglesAndEPsAreSplitByTheTypeYouTubeGives(t *testing.T) {
	view := artist.ViewOf(artist.Known{Page: basicPage(t), Stored: artist.Stored{At: viewNow}})

	if eps := titles(section(t, view, artist.SectionEPs)); !slices.Equal(eps, []string{"Shore EP"}) {
		t.Errorf("EPs = %v, want Shore EP", eps)
	}
	if singles := titles(section(t, view, artist.SectionSingles)); !slices.Equal(singles, []string{"Tide"}) {
		t.Errorf("singles = %v, want Tide", singles)
	}
}

func TestViewOf_AnAlbumTheStoreLinksToALiveReleaseGroupMovesToLive(t *testing.T) {
	stored := artist.Stored{At: viewNow, Releases: map[store.Key]store.Recalled{
		albumKey("MPREb_pier"): storedGroup(t, viewNow.Add(-time.Hour), store.Member{MusicBrainz: liveGroup, Year: 2019, Release: core.RecordTypeAlbum, Live: true}),
	}}

	view := artist.ViewOf(artist.Known{Page: basicPage(t), Stored: stored})

	if live := section(t, view, artist.SectionLive); !slices.Equal(titles(live), []string{"Live at the Pier"}) || live.Results[0].MusicBrainz != liveGroup {
		t.Errorf("live = %v, want Live at the Pier with its release group", titles(live))
	}
	if albums := titles(section(t, view, artist.SectionAlbums)); slices.Contains(albums, "Live at the Pier") {
		t.Errorf("albums = %v, want Live at the Pier moved out", albums)
	}
}

func TestViewOf_AnAlbumTheStoreLinksToACompilationMovesToCompilations(t *testing.T) {
	stored := artist.Stored{At: viewNow, Releases: map[store.Key]store.Recalled{
		albumKey("MPREb_best"): storedGroup(t, viewNow.Add(-time.Hour), store.Member{MusicBrainz: bestOfGroup, Release: core.RecordTypeCompilation}),
	}}

	view := artist.ViewOf(artist.Known{Page: basicPage(t), Stored: stored})

	comp := section(t, view, artist.SectionCompilations)
	if !slices.Equal(titles(comp), []string{"Best Of"}) || comp.Results[0].Release != core.RecordTypeCompilation {
		t.Errorf("compilations = %v, want Best Of as a compilation", titles(comp))
	}
	if !slices.Equal(kinds(view)[2:5], []artist.SectionKind{artist.SectionEPs, artist.SectionSingles, artist.SectionCompilations}) {
		t.Errorf("sections = %v, want compilations after singles", kinds(view))
	}
}

func TestViewOf_ALiveCompilationMovesToLive(t *testing.T) {
	stored := artist.Stored{At: viewNow, Releases: map[store.Key]store.Recalled{
		albumKey("MPREb_best"): storedGroup(t, viewNow.Add(-time.Hour), store.Member{MusicBrainz: bestOfGroup, Release: core.RecordTypeCompilation, Live: true}),
	}}

	view := artist.ViewOf(artist.Known{Page: basicPage(t), Stored: stored})

	if live := titles(section(t, view, artist.SectionLive)); !slices.Equal(live, []string{"Best Of"}) {
		t.Errorf("live = %v, want Best Of", live)
	}
	if slices.Contains(kinds(view), artist.SectionCompilations) {
		t.Errorf("sections = %v, want no compilations", kinds(view))
	}
}

func TestViewOf_AnAlbumWhoseStoredLinkIsStaleStaysUnderAlbums(t *testing.T) {
	stale := viewNow.Add(-store.FactsLast - time.Hour)
	stored := artist.Stored{At: viewNow, Releases: map[store.Key]store.Recalled{
		albumKey("MPREb_pier"): storedGroup(t, stale, store.Member{MusicBrainz: liveGroup, Live: true}),
	}}

	view := artist.ViewOf(artist.Known{Page: basicPage(t), Stored: stored})

	if albums := titles(section(t, view, artist.SectionAlbums)); !slices.Contains(albums, "Live at the Pier") {
		t.Errorf("albums = %v, want Live at the Pier kept", albums)
	}
	if slices.Contains(kinds(view), artist.SectionLive) {
		t.Errorf("sections = %v, want no live section", kinds(view))
	}
}

func TestViewOf_AStoredReleaseGetsItsMusicBrainzIDAndYear(t *testing.T) {
	page := basicPage(t)
	page.Albums.Items[0].Year = 0
	stored := artist.Stored{At: viewNow, Releases: map[store.Key]store.Recalled{
		albumKey("MPREb_lowWater"): storedGroup(t, viewNow.Add(-time.Hour), store.Member{MusicBrainz: plainGroup, Year: 2018, Release: core.RecordTypeAlbum}),
	}}

	albums := section(t, artist.ViewOf(artist.Known{Page: page, Stored: stored}), artist.SectionAlbums)

	if albums.Results[0].MusicBrainz != plainGroup || albums.Results[0].Year != 2018 || !albums.Results[0].Stored {
		t.Errorf("Low Water = %+v, want its release group and the year 2018", albums.Results[0])
	}
}

func TestViewOf_AnEmptySectionIsLeftOut(t *testing.T) {
	page := basicPage(t)
	page.Singles = artist.Releases{}
	page.Fans = nil

	view := artist.ViewOf(artist.Known{Page: page, Stored: artist.Stored{At: viewNow}})

	if !slices.Equal(kinds(view), []artist.SectionKind{artist.SectionTopSongs, artist.SectionAlbums}) {
		t.Errorf("sections = %v, want top songs and albums only", kinds(view))
	}
}

func TestViewOf_AnAlbumListThatCouldNotBeCompletedSaysSoForAlbumsLiveAndCompilations(t *testing.T) {
	page := basicPage(t)
	page.Albums.Partial = true

	view := artist.ViewOf(artist.Known{Page: page, Stored: artist.Stored{At: viewNow}})

	if !section(t, view, artist.SectionAlbums).HasMore {
		t.Error("albums has more = false, want true for a list that could not be completed")
	}
	want := []artist.SectionKind{artist.SectionAlbums, artist.SectionLive, artist.SectionCompilations}
	if !slices.Equal(view.Partial, want) {
		t.Errorf("partial = %v, want %v", view.Partial, want)
	}
}

func TestViewOf_ASinglesListThatCouldNotBeCompletedSaysSoForEPsAndSingles(t *testing.T) {
	page := basicPage(t)
	page.Singles.Partial = true

	view := artist.ViewOf(artist.Known{Page: page, Stored: artist.Stored{At: viewNow}})

	if !section(t, view, artist.SectionEPs).HasMore || !section(t, view, artist.SectionSingles).HasMore || section(t, view, artist.SectionAlbums).HasMore {
		t.Error("has more, want it on EPs and singles only")
	}
	if want := []artist.SectionKind{artist.SectionEPs, artist.SectionSingles}; !slices.Equal(view.Partial, want) {
		t.Errorf("partial = %v, want %v", view.Partial, want)
	}
}

func TestViewOf_ACompletePageIsNotPartial(t *testing.T) {
	view := artist.ViewOf(artist.Known{Page: basicPage(t), Stored: artist.Stored{At: viewNow}})

	if len(view.Partial) != 0 || view.Partial == nil {
		t.Errorf("partial = %#v, want an empty list", view.Partial)
	}
}

func storedArtist(t *testing.T, at time.Time) store.ArtistFacts {
	t.Helper()
	return store.ArtistFacts{
		Link: linkedAt(t, at, mapleArtist), Found: true, MusicBrainz: mapleArtist, Area: "Canada",
		Genres: []string{"surf rock", "psychedelic"}, Rating: store.Rating{Value: 4.5, Votes: 3, Known: true},
	}
}

func TestViewOf_AStoredArtistShowsItsAreaGenresRatingAndMusicBrainzID(t *testing.T) {
	view := artist.ViewOf(artist.Known{Page: basicPage(t), Stored: artist.Stored{At: viewNow, Artist: storedArtist(t, viewNow.Add(-time.Hour))}})

	a := view.Artist
	if a.MusicBrainz != mapleArtist || a.Area != "Canada" || !slices.Equal(a.Genres, []string{"surf rock", "psychedelic"}) || a.Rating != (store.Rating{Value: 4.5, Votes: 3, Known: true}) || !a.Stored {
		t.Errorf("artist = %+v, want Canada, two genres, rated 4.5 by 3 and the MusicBrainz id", a)
	}
}

func TestViewOf_AnArtistWhoseStoredLinkIsStaleShowsNoStoreFacts(t *testing.T) {
	facts := storedArtist(t, viewNow.Add(-store.FactsLast-time.Hour))

	a := artist.ViewOf(artist.Known{Page: basicPage(t), Stored: artist.Stored{At: viewNow, Artist: facts}}).Artist

	if a.Name != "Maple Sails" || a.Audience != "1.77M monthly audience" || a.MusicBrainz != "" || a.Area != "" || len(a.Genres) != 0 || a.Rating.Known || a.Stored {
		t.Errorf("artist = %+v, want the YouTube header with no store facts and not stored", a)
	}
}

func TestWantedOf_QueuesTheArtistAndEveryReleaseWithoutAFreshLink(t *testing.T) {
	stored := artist.Stored{At: viewNow, Releases: map[store.Key]store.Recalled{
		albumKey("MPREb_lowWater"): storedGroup(t, viewNow.Add(-time.Hour), store.Member{MusicBrainz: plainGroup}),
	}}
	view := artist.ViewOf(artist.Known{Page: basicPage(t), Stored: stored})

	wanted := artist.WantedOf(view)

	keys := make([]store.Key, len(wanted))
	for i, w := range wanted {
		keys[i] = w.Key
	}
	want := []store.Key{
		{Kind: find.KindArtist, YouTube: viewChannelID},
		albumKey("MPREb_pier"), albumKey("MPREb_best"), albumKey("MPREb_shore"), albumKey("MPREb_tide"),
	}
	if !slices.Equal(keys, want) {
		t.Errorf("wanted = %v, want the artist then each release without a fresh link, and no song or fan", keys)
	}
	if wanted[0].Title != "Maple Sails" || wanted[1].Title != "Live at the Pier" || wanted[1].Artist != "Maple Sails" || wanted[1].Release != core.RecordTypeAlbum {
		t.Errorf("wanted = %+v, want the artist's name and each release's title, artist and type", wanted)
	}
}

func TestWantedOf_AStoredArtistIsNotQueuedAgain(t *testing.T) {
	view := artist.ViewOf(artist.Known{Page: basicPage(t), Stored: artist.Stored{At: viewNow, Artist: storedArtist(t, viewNow.Add(-time.Hour))}})

	for _, w := range artist.WantedOf(view) {
		if w.Key.Kind == find.KindArtist {
			t.Errorf("wanted = %+v, want the stored artist left out", w)
		}
	}
}
