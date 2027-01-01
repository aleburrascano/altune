package store_test

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/core/store"
	"altune/api/shared/music"
	"errors"
	"slices"
	"testing"
)

const (
	mbA core.MusicBrainzID = "a74b1b7f-71a5-4011-9441-d0b5e4122711"
	mbB core.MusicBrainzID = "b5f8d0a1-2c3e-4f5a-8b9c-0d1e2f3a4b5c"
	mbC core.MusicBrainzID = "c1d2e3f4-a5b6-4c7d-8e9f-0a1b2c3d4e5f"
)

func wantedTrack(title, artist string, seconds float64) store.Wanted {
	return store.Wanted{Key: store.Key{Kind: find.KindTrack, YouTube: "c-8abSPAPOU"}, Title: title, Artist: artist, Length: music.KnownTrackLength(seconds)}
}

func recording(id core.MusicBrainzID, title, artist string, seconds float64) store.Candidate {
	return store.Candidate{MusicBrainz: id, Title: title, Artist: artist, Length: music.KnownTrackLength(seconds)}
}

func assertLinked(t *testing.T, link store.Link, want ...core.MusicBrainzID) {
	t.Helper()
	got := link.Members()
	slices.Sort(got)
	slices.Sort(want)
	if link.Outcome() != store.OutcomeLinked || !slices.Equal(got, want) {
		t.Errorf("link = outcome %d members %v, want linked to %v", link.Outcome(), got, want)
	}
}

func assertOutcome(t *testing.T, link store.Link, want store.Outcome) {
	t.Helper()
	if link.Outcome() != want || len(link.Members()) != 0 {
		t.Errorf("link = outcome %d members %v, want outcome %d with no member", link.Outcome(), link.Members(), want)
	}
}

func TestDecide_AYouTubeChannelLinkInMusicBrainzLinksTheArtistEvenWhenTwoShareTheName(t *testing.T) {
	wanted := store.Wanted{Key: store.Key{Kind: find.KindArtist, YouTube: "UCyI0V6RmULLsRxegMTCmkWQ"}, Title: "sombr"}
	candidates := []store.Candidate{{MusicBrainz: mbB, Title: "sombr"}, {MusicBrainz: mbC, Title: "Sombr"}}

	link := store.Decide(wanted, store.ChannelOf(mbA), candidates)

	assertLinked(t, link, mbA)
}

func TestDecide_TheOneArtistOfTheSameNameLinks(t *testing.T) {
	wanted := store.Wanted{Key: store.Key{Kind: find.KindArtist, YouTube: "UCyI0V6RmULLsRxegMTCmkWQ"}, Title: "sombr"}

	link := store.Decide(wanted, store.NoChannel, []store.Candidate{{MusicBrainz: mbA, Title: "Sombr"}, {MusicBrainz: mbB, Title: "Sombre"}})

	assertLinked(t, link, mbA)
}

func TestDecide_TwoArtistsOfTheSameNameAreAmbiguous(t *testing.T) {
	wanted := store.Wanted{Key: store.Key{Kind: find.KindArtist, YouTube: "UCyI0V6RmULLsRxegMTCmkWQ"}, Title: "sombr"}

	link := store.Decide(wanted, store.NoChannel, []store.Candidate{{MusicBrainz: mbA, Title: "sombr"}, {MusicBrainz: mbB, Title: "SOMBR"}})

	assertOutcome(t, link, store.OutcomeAmbiguous)
}

func TestDecide_ARecordingOfTheSameTitleAndLeadArtistFiveSecondsAwayLinks(t *testing.T) {
	link := store.Decide(wantedTrack("back to friends", "sombr", 180), store.NoChannel, []store.Candidate{recording(mbA, "Back to Friends", "sombr", 185)})

	assertLinked(t, link, mbA)
}

func TestDecide_ARecordingSixSecondsAwayFromAThreeMinuteTrackIsNone(t *testing.T) {
	link := store.Decide(wantedTrack("back to friends", "sombr", 180), store.NoChannel, []store.Candidate{recording(mbA, "back to friends", "sombr", 186)})

	assertOutcome(t, link, store.OutcomeNone)
}

func TestDecide_ALongTrackAllowsThreePercentOfItsLength(t *testing.T) {
	near := store.Decide(wantedTrack("canal street", "sombr", 400), store.NoChannel, []store.Candidate{recording(mbA, "canal street", "sombr", 411)})
	far := store.Decide(wantedTrack("canal street", "sombr", 400), store.NoChannel, []store.Candidate{recording(mbA, "canal street", "sombr", 413)})

	assertLinked(t, near, mbA)
	assertOutcome(t, far, store.OutcomeNone)
}

func TestDecide_SeveralRecordingsThatAllPassLinkAsOneGroup(t *testing.T) {
	candidates := []store.Candidate{
		recording(mbA, "back to friends", "sombr", 200),
		recording(mbB, "back to friends", "sombr", 202),
		recording(mbC, "back to friends", "sombr", 260),
	}

	link := store.Decide(wantedTrack("back to friends", "sombr", 201), store.NoChannel, candidates)

	assertLinked(t, link, mbA, mbB)
}

func TestDecide_ATrackWithoutAYouTubeLengthIsAmbiguousNotLinked(t *testing.T) {
	wanted := wantedTrack("back to friends", "sombr", 0)

	link := store.Decide(wanted, store.NoChannel, []store.Candidate{recording(mbA, "back to friends", "sombr", 200)})

	assertOutcome(t, link, store.OutcomeAmbiguous)
}

func TestDecide_ARecordingByAnotherLeadArtistIsNone(t *testing.T) {
	link := store.Decide(wantedTrack("back to friends", "sombr", 200), store.NoChannel, []store.Candidate{recording(mbA, "back to friends", "Yukon", 200)})

	assertOutcome(t, link, store.OutcomeNone)
}

func TestDecide_AFeatureCreditInTheTitleDoesNotKeepARecordingApart(t *testing.T) {
	link := store.Decide(wantedTrack("Wholeworldslatt (feat. Veeze)", "LUCKI", 206), store.NoChannel, []store.Candidate{recording(mbA, "Wholeworldslatt", "LUCKI", 206)})

	assertLinked(t, link, mbA)
}

func album(id core.MusicBrainzID, title string, release core.RecordType) store.Candidate {
	return store.Candidate{MusicBrainz: id, Title: title, Artist: "sombr", Release: release}
}

func wantedAlbum(release core.RecordType) store.Wanted {
	return store.Wanted{Key: store.Key{Kind: find.KindAlbum, YouTube: "MPREb_Va0lfSWvZTo"}, Title: "I Barely Know Her", Artist: "sombr", Release: release}
}

func TestDecide_AnAlbumOfTheSameTitleArtistAndReleaseTypeLinks(t *testing.T) {
	link := store.Decide(wantedAlbum(core.RecordTypeAlbum), store.NoChannel, []store.Candidate{album(mbA, "I Barely Know Her", core.RecordTypeAlbum), album(mbB, "I Barely Know Her", core.RecordTypeSingle)})

	assertLinked(t, link, mbA)
}

func TestDecide_AnAlbumWithTwoCandidatesIsAmbiguous(t *testing.T) {
	link := store.Decide(wantedAlbum(core.RecordTypeAlbum), store.NoChannel, []store.Candidate{album(mbA, "I Barely Know Her", core.RecordTypeAlbum), album(mbB, "I Barely Know Her", core.RecordTypeAlbum)})

	assertOutcome(t, link, store.OutcomeAmbiguous)
}

func TestDecide_ASingleOnYouTubeDoesNotLinkAnAlbumOfTheSameTitle(t *testing.T) {
	link := store.Decide(wantedAlbum(core.RecordTypeSingle), store.NoChannel, []store.Candidate{album(mbA, "I Barely Know Her", core.RecordTypeAlbum)})

	assertOutcome(t, link, store.OutcomeNone)
}

func TestDecide_NothingFoundIsNone(t *testing.T) {
	link := store.Decide(wantedTrack("back to friends", "sombr", 200), store.NoChannel, nil)

	assertOutcome(t, link, store.OutcomeNone)
}

func TestNewLink_RefusesALinkedOutcomeWithoutAMemberAndAnUnlinkedOneWithMembers(t *testing.T) {
	_, empty := store.NewLink(store.OutcomeLinked, nil)
	_, extra := store.NewLink(store.OutcomeNone, []core.MusicBrainzID{mbA})
	_, unknown := store.NewLink(store.Outcome(9), nil)
	group, err := store.NewLink(store.OutcomeLinked, []core.MusicBrainzID{mbA, mbB})

	if !errors.Is(empty, store.ErrLinkedWithoutMember) || !errors.Is(extra, store.ErrMemberWithoutLink) || !errors.Is(unknown, store.ErrUnknownOutcome) {
		t.Errorf("NewLink errors = %v, %v, %v; want linked without member, member without link, unknown outcome", empty, extra, unknown)
	}
	if err != nil {
		t.Fatalf("NewLink(linked, two) = %v", err)
	}
	assertLinked(t, group, mbA, mbB)
}
