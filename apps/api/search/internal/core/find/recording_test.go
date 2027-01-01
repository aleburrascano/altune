package find_test

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/find"
	"altune/api/shared/music"
	"reflect"
	"testing"
)

const (
	rihannaMBID core.MusicBrainzID = "73e5e69d-3554-40d8-8516-00cb38737a1c"
	drakeMBID   core.MusicBrainzID = "9fff2f8a-21e6-47de-a2b8-7f449929d43f"
	workMBID    core.MusicBrainzID = "4b1b8bb6-0bd2-4b0b-a6b2-b3f2e1c1a0a1"
)

func song(id, title string, artists ...string) find.Result {
	return find.Result{Kind: find.KindTrack, Title: title, Artists: artists, Sources: []core.ProviderLink{youtube(id)}}
}

func TestTracksOf_TheTopTrackComesFirstThenTheTrackSectionUpToTheLimit(t *testing.T) {
	slate := slateOf(t,
		song("fJ9rUzIMcZQ", "Bohemian Rhapsody", "Queen"),
		result(find.KindArtist, "Queen"),
		song("bVeIm2PCSaM", "Bohemian Rhapsody", "Panic! At The Disco"),
		result(find.KindAlbum, "A Night at the Opera"),
		song("6-HUgzYPm9g", "Bohemian Rhapsody", "The Muppets"),
	)

	got := find.TracksOf(slate, 2)

	if len(got) != 2 || got[0].Sources[0].ExternalID != "fJ9rUzIMcZQ" || got[1].Sources[0].ExternalID != "bVeIm2PCSaM" {
		t.Errorf("TracksOf = %+v, want Queen's song then Panic! At The Disco's, and no artist or album", got)
	}
}

func TestTracksOf_AnArtistOnTopIsNotATrack(t *testing.T) {
	slate := slateOf(t, result(find.KindArtist, "Queen"), song("fJ9rUzIMcZQ", "Bohemian Rhapsody", "Queen"))

	got := find.TracksOf(slate, 5)

	if len(got) != 1 || got[0].Title != "Bohemian Rhapsody" {
		t.Errorf("TracksOf = %+v, want the one song", got)
	}
}

func TestRecordingOf_AFoundTrackBeforeTheFillLinksItIsItsYouTubeVideoAlone(t *testing.T) {
	found := song("fJ9rUzIMcZQ", "Bohemian Rhapsody", "Queen")
	found.Album, found.Year, found.Length, found.Release = "A Night at the Opera", 1975, music.KnownTrackLength(355), core.RecordTypeAlbum

	got := find.RecordingOf(found)

	want := music.RecordingIdentity{
		Title: "Bohemian Rhapsody", Artist: "Queen", Album: "A Night at the Opera", Year: 1975, RecordType: "album", DurationSeconds: 355,
		Sources: []music.ProviderRef{{Provider: "youtube", ExternalID: "fJ9rUzIMcZQ", URL: "https://music.youtube.com/watch?v=fJ9rUzIMcZQ"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("RecordingOf = %+v, want %+v", got, want)
	}
}

func TestRecordingOf_ALinkedTrackCarriesItsMusicBrainzIDItsFirstISRCAndItsLeadsID(t *testing.T) {
	found := song("HL1UzIK-flA", "Work", "Rihanna", "Drake")
	found.MusicBrainz, found.ISRCs = workMBID, []string{"QM5FT1600116", "QM5FT1600117"}
	found.Credits = []find.Credit{{Name: "Rihanna", MusicBrainz: rihannaMBID}, {Name: "Drake", MusicBrainz: drakeMBID}}
	found.Explicit = true

	got := find.RecordingOf(found)

	if got.Artist != "Rihanna, Drake" || got.RecordingMBID != string(workMBID) || got.ISRC != "QM5FT1600116" || got.ArtistMBID != string(rihannaMBID) || got.Explicit == nil || !*got.Explicit {
		t.Errorf("RecordingOf = %+v, want the byline, the recording id, the first ISRC, Rihanna's id and explicit", got)
	}
}

func TestRecordingOf_ATrackNotMarkedExplicitSaysNothingAboutIt(t *testing.T) {
	if got := find.RecordingOf(song("fJ9rUzIMcZQ", "Bohemian Rhapsody", "Queen")); got.Explicit != nil {
		t.Errorf("Explicit = %v, want unknown", *got.Explicit)
	}
}

func workBy(artists ...string) find.Slate {
	found := song("HL1UzIK-flA", "Work", artists...)
	found.Credits = []find.Credit{{Name: "Drake", MusicBrainz: drakeMBID}, {Name: "Rihanna", MusicBrainz: rihannaMBID}}
	return find.Slate{Top: &found}
}

func TestFeaturedOf_ASongWhoseLeadIsAnotherArtistHasNoFeaturedArtist(t *testing.T) {
	if got := find.FeaturedOf(workBy("Rihanna", "Drake"), "Drake", "Work"); len(got) != 0 {
		t.Errorf("FeaturedOf = %+v, want none: the lead is Rihanna, not Drake", got)
	}
}

func TestFeaturedOf_TheBylineAfterTheLeadIsFeaturedWithItsStoredID(t *testing.T) {
	got := find.FeaturedOf(workBy("Drake", "Rihanna"), "drake", "Work (feat. Rihanna)")

	want := []find.FeaturedArtist{{Name: "Rihanna", MBID: rihannaMBID, Role: "featured"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("FeaturedOf = %+v, want %+v", got, want)
	}
}

func TestFeaturedOf_ASongOfAnotherTitleHasNoFeaturedArtist(t *testing.T) {
	if got := find.FeaturedOf(workBy("Drake", "Rihanna"), "Drake", "Hotline Bling"); len(got) != 0 {
		t.Errorf("FeaturedOf = %+v, want none: no found song is Hotline Bling", got)
	}
}

func TestFeaturedOf_AGuestTheStoreDoesNotCreditHasNoID(t *testing.T) {
	got := find.FeaturedOf(workBy("Drake", "Rihanna", "Future"), "Drake", "Work")

	if len(got) != 2 || got[1].Name != "Future" || got[1].MBID != "" {
		t.Errorf("FeaturedOf = %+v, want Rihanna then Future with no id", got)
	}
}
