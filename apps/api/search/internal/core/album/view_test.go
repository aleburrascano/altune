package album_test

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/album"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/core/store"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"slices"
	"testing"
	"time"
)

const lowWaterGroup = core.MusicBrainzID("c1d2e3f4-a5b6-4c7d-8e9f-0a1b2c3d4e07")

var viewNow = time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)

func lowWaterID(t *testing.T) album.ID {
	t.Helper()
	id, err := album.NewID("MPREb_mapleLow001")
	if err != nil {
		t.Fatalf("NewID: %v", err)
	}
	return id
}

func watch(id string) core.ProviderLink {
	return core.ProviderLink{Provider: core.ProviderYouTube, ExternalID: core.ProviderExternalID(id), URL: "https://music.youtube.com/watch?v=" + id}
}

func lowWater(t *testing.T) album.Page {
	t.Helper()
	return album.Page{
		ID:     lowWaterID(t),
		Source: core.ProviderLink{Provider: core.ProviderYouTube, ExternalID: "MPREb_mapleLow001", URL: "https://music.youtube.com/browse/MPREb_mapleLow001"},
		Header: album.Header{
			Title: "Low Water", Artists: []string{"Maple Sails", "Dune Lanterns"}, Year: 2019, Release: core.RecordTypeAlbum,
			Explicit: true, Image: "https://lh3.googleusercontent.com/lowWater=w544-h544-l90-rj",
		},
		Tracks: []album.Track{
			{Title: "Harbour Song 1", Artists: []string{"Maple Sails", "Dune Lanterns"}, Length: music.KnownTrackLength(181), Number: 1, Source: watch("mapleSong01")},
			{Title: "Tide Pool (feat. Guest Tide)", Artists: []string{"Maple Sails", "Guest Tide"}, Length: music.KnownTrackLength(255), Number: 2, Explicit: true, Source: watch("mapleSong02")},
			{Title: "Low Water", Artists: []string{"Maple Sails", "Dune Lanterns"}, Length: music.KnownTrackLength(3723), Number: 3, Source: watch("mapleSong03")},
		},
	}
}

func linkedAt(t *testing.T, at time.Time, members ...core.MusicBrainzID) store.StoredLink {
	t.Helper()
	outcome := store.OutcomeLinked
	if len(members) == 0 {
		outcome = store.OutcomeNone
	}
	link, err := store.NewLink(outcome, members)
	if err != nil {
		t.Fatalf("NewLink: %v", err)
	}
	return store.StoredLink{Link: link, Version: store.RuleVersion, At: at}
}

func storedLowWater(t *testing.T) store.AlbumFacts {
	t.Helper()
	return store.AlbumFacts{
		Link: linkedAt(t, viewNow.Add(-time.Hour), lowWaterGroup), Found: true, MusicBrainz: lowWaterGroup,
		Release: core.RecordTypeAlbum, Year: 2019, Rating: store.Rating{Value: 4.5, Votes: 3, Known: true},
		Label: "Harbour Records", Genres: []string{"surf rock", "dream pop"}, Cover: "https://coverartarchive.org/release-group/low/front",
		Copyright: "℗ 2019 Harbour Records",
	}
}

func viewOf(t *testing.T, page album.Page, stored store.AlbumFacts, owned map[string]album.Owned) album.View {
	t.Helper()
	return album.ViewOf(album.Known{Page: page, Stored: stored, At: viewNow, Owned: owned})
}

func TestViewOf_TheAlbumShowsYouTubesTitleArtistsYearTypeExplicitFlagCoverAndLink(t *testing.T) {
	view := viewOf(t, lowWater(t), store.AlbumFacts{}, nil)

	a := view.Album
	if a.ID != lowWaterID(t) || a.Title != "Low Water" || !slices.Equal(a.Artists, []string{"Maple Sails", "Dune Lanterns"}) || a.Year != 2019 ||
		a.Release != album.ReleaseAlbum || !a.Explicit || a.Image != "https://lh3.googleusercontent.com/lowWater=w544-h544-l90-rj" {
		t.Errorf("album = %+v, want Low Water by Maple Sails and Dune Lanterns, an explicit album of 2019 with its 544 cover", a)
	}
	if a.Source.URL != "https://music.youtube.com/browse/MPREb_mapleLow001" || a.Source.ExternalID != "MPREb_mapleLow001" {
		t.Errorf("source = %+v, want the album link", a.Source)
	}
	if a.Stored || a.Label != "" || len(a.Genres) != 0 || a.Rating.Known || a.Copyright != "" {
		t.Errorf("album = %+v, want no store facts", a)
	}
}

func TestViewOf_TheTracksComeInYouTubesOrderWithTheirNumbersLengthsArtistsAndLinks(t *testing.T) {
	view := viewOf(t, lowWater(t), store.AlbumFacts{}, nil)

	if len(view.Tracks) != 3 {
		t.Fatalf("tracks = %+v, want three", view.Tracks)
	}
	second := view.Tracks[1]
	if second.Track.Title != "Tide Pool (feat. Guest Tide)" || second.Track.Number != 2 || second.Track.Length.WholeSeconds() != 255 || !second.Track.Explicit ||
		!slices.Equal(second.Track.Artists, []string{"Maple Sails", "Guest Tide"}) || second.Track.Source.ExternalID != "mapleSong02" || second.Owns {
		t.Errorf("second track = %+v, want Tide Pool, number 2, 4:15, explicit, by Maple Sails and Guest Tide, not owned", second)
	}
	if view.Tracks[0].Track.Number != 1 || view.Tracks[2].Track.Number != 3 || view.Tracks[2].Track.Length.WholeSeconds() != 3723 {
		t.Errorf("tracks = %+v, want 1, 2 and 3 in order, the last 1:02:03", view.Tracks)
	}
}

func TestViewOf_AStoredAlbumShowsItsLabelGenresRatingAndCopyright(t *testing.T) {
	view := viewOf(t, lowWater(t), storedLowWater(t), nil)

	a := view.Album
	if !a.Stored || a.Label != "Harbour Records" || !slices.Equal(a.Genres, []string{"surf rock", "dream pop"}) ||
		a.Rating != (store.Rating{Value: 4.5, Votes: 3, Known: true}) || a.Copyright != "℗ 2019 Harbour Records" {
		t.Errorf("album = %+v, want Harbour Records, surf rock and dream pop, 4.5 by 3, and the copyright", a)
	}
}

func TestViewOf_TheStoresMusicBrainzTypeWinsOverYouTubes(t *testing.T) {
	stored := storedLowWater(t)
	stored.Release = core.RecordTypeEP

	if got := viewOf(t, lowWater(t), stored, nil).Album.Release; got != album.ReleaseEP {
		t.Errorf("release = %v, want the EP MusicBrainz says over YouTube's album", got)
	}
}

func TestViewOf_AStoredCompilationIsACompilation(t *testing.T) {
	stored := storedLowWater(t)
	stored.Release = core.RecordTypeCompilation

	if got := viewOf(t, lowWater(t), stored, nil).Album.Release; got != album.ReleaseCompilation {
		t.Errorf("release = %v, want a compilation", got)
	}
}

func TestViewOf_ALiveReleaseGroupIsLiveWhateverEitherTypeSays(t *testing.T) {
	stored := storedLowWater(t)
	stored.Release, stored.Live = core.RecordTypeCompilation, true

	if got := viewOf(t, lowWater(t), stored, nil).Album.Release; got != album.ReleaseLive {
		t.Errorf("release = %v, want live over YouTube's album and MusicBrainz's compilation", got)
	}
}

func TestViewOf_YouTubesTypeStandsWhenTheStoreKnowsNone(t *testing.T) {
	page := lowWater(t)
	page.Header.Release = core.RecordTypeSingle
	stored := storedLowWater(t)
	stored.Release = core.RecordTypeUnknown

	if got := viewOf(t, page, stored, nil).Album.Release; got != album.ReleaseSingle {
		t.Errorf("release = %v, want YouTube's single", got)
	}
}

func TestViewOf_AYearOrCoverYouTubeLacksComesFromTheStoreAndYouTubesWinOtherwise(t *testing.T) {
	stored := storedLowWater(t)
	stored.Year = 2020

	if a := viewOf(t, lowWater(t), stored, nil).Album; a.Year != 2019 || a.Image != "https://lh3.googleusercontent.com/lowWater=w544-h544-l90-rj" {
		t.Errorf("album = %+v, want YouTube's year 2019 and its cover", a)
	}
	page := lowWater(t)
	page.Header.Year, page.Header.Image = 0, ""
	if a := viewOf(t, page, stored, nil).Album; a.Year != 2020 || a.Image != "https://coverartarchive.org/release-group/low/front" {
		t.Errorf("album = %+v, want the stored year 2020 and the Cover Art Archive front", a)
	}
}

func TestViewOf_AStaleStoredLinkShowsYouTubeOnly(t *testing.T) {
	stored := storedLowWater(t)
	stored.Link = linkedAt(t, viewNow.Add(-31*24*time.Hour), lowWaterGroup)
	stored.Release = core.RecordTypeEP

	a := viewOf(t, lowWater(t), stored, nil).Album
	if a.Stored || a.Label != "" || len(a.Genres) != 0 || a.Rating.Known || a.Copyright != "" || a.Release != album.ReleaseAlbum {
		t.Errorf("album = %+v, want YouTube's album with no store facts", a)
	}
}

func TestViewOf_AnAlbumTheStoreFoundNothingForShowsYouTubeOnly(t *testing.T) {
	stored := store.AlbumFacts{Link: linkedAt(t, viewNow.Add(-time.Hour)), Found: true}

	a := viewOf(t, lowWater(t), stored, nil).Album
	if !a.Stored || a.Label != "" || a.Rating.Known || a.Release != album.ReleaseAlbum {
		t.Errorf("album = %+v, want it stored as none, with YouTube's facts only", a)
	}
}

func TestViewOf_TheIdentityKeyFindsTheLibrarysSongsOfTheAlbumByItsLeadArtist(t *testing.T) {
	key := viewOf(t, lowWater(t), store.AlbumFacts{}, nil).Album.IdentityKey

	if !music.AlbumKeyMatches(key, "Low Water", "", "Maple Sails") {
		t.Errorf("identity key %q, want it to match a saved song of Low Water by Maple Sails", key)
	}
	if music.AlbumKeyMatches(key, "Low Water", "", "Dune Lanterns") || music.AlbumKeyMatches(key, "High Water", "", "Maple Sails") {
		t.Errorf("identity key %q, want no match for another lead artist or another album", key)
	}
}

func TestViewOf_ATrackTheListenerOwnsCarriesItsLibraryTrackAndStatus(t *testing.T) {
	page := lowWater(t)
	song := ids.NewTrackId()
	owned := map[string]album.Owned{album.OwnershipKey(page.Tracks[1]): {Track: song, Status: music.AcquisitionPending}}

	view := viewOf(t, page, store.AlbumFacts{}, owned)

	if len(view.Tracks) != 3 {
		t.Fatalf("tracks = %+v, want three", view.Tracks)
	}
	if row := view.Tracks[1]; !row.Owns || row.Owned != (album.Owned{Track: song, Status: music.AcquisitionPending}) {
		t.Errorf("second track = %+v, want owned as %s, pending", row, song)
	}
	if view.Tracks[0].Owns || view.Tracks[2].Owns {
		t.Errorf("tracks = %+v, want only the second owned", view.Tracks)
	}
}

func TestWantedOf_QueuesTheAlbumOnlyNeverItsTracks(t *testing.T) {
	wanted := album.WantedOf(viewOf(t, lowWater(t), store.AlbumFacts{}, nil))

	want := []store.Wanted{{Key: store.Key{Kind: find.KindAlbum, YouTube: "MPREb_mapleLow001"}, Title: "Low Water", Artist: "Maple Sails", Release: core.RecordTypeAlbum}}
	if !slices.Equal(wanted, want) {
		t.Errorf("wanted = %+v, want only the album, by its lead artist", wanted)
	}
}

func TestWantedOf_AStoredAlbumIsQueuedAgainOnlyOnceItsLinkIsStale(t *testing.T) {
	if wanted := album.WantedOf(viewOf(t, lowWater(t), storedLowWater(t), nil)); len(wanted) != 0 {
		t.Errorf("wanted = %+v, want nothing for an album with a fresh link", wanted)
	}
	stale := storedLowWater(t)
	stale.Link = linkedAt(t, viewNow.Add(-31*24*time.Hour), lowWaterGroup)
	if wanted := album.WantedOf(viewOf(t, lowWater(t), stale, nil)); len(wanted) != 1 || wanted[0].Key.YouTube != "MPREb_mapleLow001" {
		t.Errorf("wanted = %+v, want the album queued again once its link is stale", wanted)
	}
}
