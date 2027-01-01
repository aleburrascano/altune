package store_test

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/store"
	"fmt"
	"slices"
	"testing"
)

func song(collection, title, lead string, release core.RecordType) store.AppearanceCandidate {
	return store.AppearanceCandidate{Collection: store.AppleCollectionID(collection), Title: title, Lead: lead, Release: release}
}

func collections(candidates []store.AppearanceCandidate) []store.AppleCollectionID {
	out := make([]store.AppleCollectionID, len(candidates))
	for i, c := range candidates {
		out[i] = c.Collection
	}
	return out
}

const drake store.AppleArtistID = "271256"

func candidatesOf(candidates []store.AppearanceCandidate) []store.AppearanceCandidate {
	songs := make([]store.AppleSong, len(candidates))
	for i, c := range candidates {
		songs[i] = store.AppleSong{Candidate: c}
	}
	return store.CandidatesOf(drake, "Drake", songs)
}

func TestCandidatesOf_AnAlbumWhoseAppleLeadIsTheArtistIsDroppedWhateverItsName(t *testing.T) {
	got := store.CandidatesOf(drake, "Drake", []store.AppleSong{
		{Candidate: song("1650000001", "Her Loss", "Drake & 21 Savage", core.RecordTypeAlbum), LeadApple: drake},
		{Candidate: song("1384782173", "Harder Than Ever", "Lil Baby", core.RecordTypeAlbum), LeadApple: "1276656483"},
	})

	if want := []store.AppleCollectionID{"1384782173"}; !slices.Equal(collections(got), want) {
		t.Errorf("CandidatesOf = %v, want Her Loss dropped by its Apple lead", collections(got))
	}
}

func TestCandidatesOf_AnAlbumLedBySomeoneWhoseNameHoldsACommaIsACandidate(t *testing.T) {
	got := store.CandidatesOf(drake, "Drake", []store.AppleSong{
		{Candidate: song("1500000001", "Call Me If You Get Lost", "Tyler, The Creator", core.RecordTypeAlbum), LeadApple: "420368335"},
	})

	if len(got) != 1 || got[0].Lead != "Tyler, The Creator" {
		t.Errorf("CandidatesOf = %+v, want Tyler, The Creator's album with its whole lead", got)
	}
}

func TestCandidatesOf_AnAlbumLedBySomeoneElseIsACandidate(t *testing.T) {
	got := candidatesOf([]store.AppearanceCandidate{song("1017053934", "DS2 (Deluxe)", "Future", core.RecordTypeAlbum)})

	want := []store.AppearanceCandidate{song("1017053934", "DS2 (Deluxe)", "Future", core.RecordTypeAlbum)}
	if !slices.Equal(got, want) {
		t.Errorf("CandidatesOf = %+v, want %+v", got, want)
	}
}

func TestCandidatesOf_TheArtistsOwnAlbumsAreDroppedWhateverTheCase(t *testing.T) {
	got := candidatesOf([]store.AppearanceCandidate{
		song("1418213110", "Scorpion", "Drake", core.RecordTypeAlbum),
		song("1440818", "Her Loss", "DRAKE", core.RecordTypeAlbum),
		song("1384782173", "Harder Than Ever", "Lil Baby", core.RecordTypeAlbum),
	})

	if want := []store.AppleCollectionID{"1384782173"}; !slices.Equal(collections(got), want) {
		t.Errorf("CandidatesOf = %v, want only Lil Baby's album", collections(got))
	}
}

func TestCandidatesOf_VariousArtistsAlbumsAreDropped(t *testing.T) {
	got := candidatesOf([]store.AppearanceCandidate{
		song("200000001", "Summer Hits 2016", "Various Artists", core.RecordTypeCompilation),
		song("200000002", "Major Key", "DJ Khaled", core.RecordTypeAlbum),
	})

	if want := []store.AppleCollectionID{"200000002"}; !slices.Equal(collections(got), want) {
		t.Errorf("CandidatesOf = %v, want the Various Artists album dropped", collections(got))
	}
}

func TestCandidatesOf_EachAlbumIsACandidateOnceThoughSeveralSongsOrEditionsNameIt(t *testing.T) {
	got := candidatesOf([]store.AppearanceCandidate{
		song("200000002", "Major Key", "DJ Khaled", core.RecordTypeAlbum),
		song("200000002", "Major Key", "DJ Khaled", core.RecordTypeAlbum),
		song("200000003", "Major Key (Explicit)", "DJ Khaled", core.RecordTypeAlbum),
		song("200000004", "Major Key", "Someone Else", core.RecordTypeAlbum),
	})

	if want := []store.AppleCollectionID{"200000002", "200000004"}; !slices.Equal(collections(got), want) {
		t.Errorf("CandidatesOf = %v, want one Major Key by DJ Khaled and the other artist's", collections(got))
	}
}

func TestCandidatesOf_KeepsTheFirstTwentyInApplesOrder(t *testing.T) {
	var songs []store.AppearanceCandidate
	for i := range 25 {
		songs = append(songs, song(fmt.Sprintf("3000000%02d", i), fmt.Sprintf("Record %d", i), fmt.Sprintf("Lead %d", i), core.RecordTypeAlbum))
	}

	got := candidatesOf(songs)

	if len(got) != store.AppearancesKept || got[0].Collection != "300000000" || got[19].Collection != "300000019" {
		t.Errorf("CandidatesOf = %v, want the first 20 in order", collections(got))
	}
}

func TestCandidatesOf_ASongWithoutACollectionTitleOrLeadIsDropped(t *testing.T) {
	got := candidatesOf([]store.AppearanceCandidate{
		song("", "Major Key", "DJ Khaled", core.RecordTypeAlbum),
		song("12ab", "Major Key", "DJ Khaled", core.RecordTypeAlbum),
		song("200000005", "", "DJ Khaled", core.RecordTypeAlbum),
		song("200000006", "Major Key", "", core.RecordTypeAlbum),
	})

	if len(got) != 0 {
		t.Errorf("CandidatesOf = %+v, want none", got)
	}
}

func TestAppleIDs_AreDigitsOnly(t *testing.T) {
	if !store.AppleArtistID("271256").Valid() || store.AppleArtistID("").Valid() || store.AppleArtistID("id271256").Valid() || !store.AppleCollectionID("1017053934").Valid() || store.AppleCollectionID("10 17").Valid() {
		t.Error("Valid: want digits only, and never empty")
	}
}
