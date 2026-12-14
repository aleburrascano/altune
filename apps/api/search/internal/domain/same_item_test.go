package domain_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/domain"
	"testing"
)

func sameItem(a, b domain.SearchResult, m domain.Matcher) (domain.EntityResolutionTier, bool) {
	return domain.SameItem(domain.ProfileOf(a), domain.ProfileOf(b), m)
}

func mkAlbum(title, credit string, provider domain.Provider, id, upc string) domain.SearchResult {
	r := memory.Res(domain.ResultKindAlbum, title, credit, provider)
	r.Sources = []domain.ProviderLink{{Provider: provider, ExternalID: domain.ProviderExternalID(id)}}
	r.UPC = upc
	return r
}

func mkTrack(title, credit string, provider domain.Provider, id, isrc string) domain.SearchResult {
	r := memory.Track(title, credit, provider)
	r.Sources = []domain.ProviderLink{{Provider: provider, ExternalID: domain.ProviderExternalID(id)}}
	r.ISRC = isrc
	return r
}

func TestSameItem_ASharedISRCIsTheSameRecordingWhateverTheTitlesAndTheModelSay(t *testing.T) {
	a := mkTrack("Halo", "Beyonce", domain.ProviderDeezer, "1", "USSM10800001")
	b := mkTrack("Completely Different Words", "Someone Else", domain.ProviderAppleMusic, "2", "ussm10800001")

	for name, model := range map[string]domain.Matcher{"no model": {}, "model": memory.SyntheticMatcher()} {
		tier, same := sameItem(a, b, model)
		if !same || tier != domain.EntityResolutionISRC {
			t.Errorf("%s: SameItem = (%v, %v), want same at the ISRC tier", name, tier, same)
		}
	}
}

func TestSameItem_ASharedUPCBeatsAProvidersOwnTwoDifferentIDs(t *testing.T) {
	a := mkAlbum("Pseudonica", "Artist", domain.ProviderDeezer, "288199032", "00602557618280")
	b := mkAlbum("Pseudonica (Deluxe)", "Artist", domain.ProviderDeezer, "288199033", "00602557618280")

	tier, same := sameItem(a, b, domain.Matcher{})

	if !same || tier != domain.EntityResolutionUPC {
		t.Fatalf("SameItem = (%v, %v), want same at the UPC tier although Deezer lists two ids", tier, same)
	}
}

func TestSameItem_ASharedUPCNeverFoldsTracks(t *testing.T) {
	a := mkTrack("One", "A", domain.ProviderDeezer, "1", "")
	a.UPC = "00602557618280"
	b := mkTrack("Two", "B", domain.ProviderITunes, "2", "")
	b.UPC = "00602557618280"

	if _, same := sameItem(a, b, memory.SyntheticMatcher()); same {
		t.Fatal("two tracks with one UPC were folded")
	}
}

func TestSameItem_DifferentUPCsWithNoOtherEvidenceFallToTheModel(t *testing.T) {
	a := mkAlbum("DAMN.", "Kendrick Lamar", domain.ProviderAppleMusic, "a1", "00602557618280")
	b := mkAlbum("DAMN.", "Kendrick Lamar", domain.ProviderDeezer, "d1", "00602557618297")

	if _, same := sameItem(a, b, domain.Matcher{}); same {
		t.Error("without a model, two different UPCs were folded")
	}
	if _, same := sameItem(a, b, memory.SyntheticMatcher()); !same {
		t.Error("with a model that sees the same title and credit, two different UPCs were not folded")
	}
}

func TestSameItem_AReleaseGroupLinkNeverOverridesTwoDifferentUPCs(t *testing.T) {
	standard := mkAlbum("DAMN.", "Kendrick Lamar", domain.ProviderAppleMusic, "a1", "00602557618280")
	deluxe := mkAlbum("DAMN. (Deluxe)", "Kendrick Lamar", domain.ProviderDeezer, "d1", "00602557618297")
	standard.ReleaseGroupMBID, deluxe.ReleaseGroupMBID = "rg-1", "rg-1"

	if _, same := sameItem(standard, deluxe, domain.Matcher{}); same {
		t.Fatal("one release group folded two albums whose UPCs differ")
	}
	if _, same := sameItem(standard, deluxe, memory.SyntheticMatcher()); !same {
		t.Fatal("two albums with different UPCs and one release group were not left to the model")
	}
}

func TestSameItem_AReleaseGroupLinkFoldsAlbumsWhenNeitherSideHasADifferingUPC(t *testing.T) {
	withUPC := mkAlbum("DAMN.", "Kendrick Lamar", domain.ProviderAppleMusic, "a1", "00602557618280")
	without := mkAlbum("DAMN.", "Kendrick Lamar", domain.ProviderDeezer, "d1", "")
	other := mkAlbum("DAMN.", "Kendrick Lamar", domain.ProviderITunes, "i1", "")
	for _, r := range []*domain.SearchResult{&withUPC, &without, &other} {
		r.ReleaseGroupMBID = "rg-1"
	}

	for name, pair := range map[string][2]domain.SearchResult{"one side without a UPC": {withUPC, without}, "neither side with a UPC": {without, other}} {
		tier, same := sameItem(pair[0], pair[1], domain.Matcher{})
		if !same || tier != domain.EntityResolutionMBID {
			t.Errorf("%s: SameItem = (%v, %v), want same at the MusicBrainz tier", name, tier, same)
		}
	}
}

func TestSameItem_ADifferentReleaseGroupStaysDifferentWhateverTheUPCs(t *testing.T) {
	a := mkAlbum("DAMN.", "Kendrick Lamar", domain.ProviderAppleMusic, "a1", "")
	b := mkAlbum("DAMN.", "Kendrick Lamar", domain.ProviderDeezer, "d1", "")
	a.ReleaseGroupMBID, b.ReleaseGroupMBID = "rg-1", "rg-2"

	if _, same := sameItem(a, b, memory.SyntheticMatcher()); same {
		t.Fatal("two release groups were folded")
	}
}

func TestSameItem_ATrackFollowsOnlyItsRecordingLinkSoDifferentISRCsOnOneRecordingFold(t *testing.T) {
	a := mkTrack("Halo", "Beyonce", domain.ProviderDeezer, "1", "USSM10800001")
	b := mkTrack("Halo", "Beyonce", domain.ProviderAppleMusic, "2", "USSM10800002")
	a.ReleaseGroupMBID, b.ReleaseGroupMBID = "rg-1", "rg-2"
	a.RecordingMBID, b.RecordingMBID = "rec-1", "rec-1"

	tier, same := sameItem(a, b, domain.Matcher{})

	if !same || tier != domain.EntityResolutionMBID {
		t.Fatalf("SameItem = (%v, %v), want same by the recording link whatever the release groups say", tier, same)
	}
}

func TestSameItem_AMatchOnAnyOfAnItemsISRCsCountsAndSoDoesAnyOfItsUPCs(t *testing.T) {
	a := mkTrack("Halo", "Beyonce", domain.ProviderDeezer, "1", "USSM10800001")
	a.OtherISRCs = []string{"USSM10800002", "USSM10800003"}
	b := mkTrack("Other Words", "Someone Else", domain.ProviderAppleMusic, "2", "USSM10800003")
	c := mkTrack("Other Words", "Someone Else", domain.ProviderAppleMusic, "3", "USSM10800009")

	if tier, same := sameItem(a, b, domain.Matcher{}); !same || tier != domain.EntityResolutionISRC {
		t.Errorf("SameItem(a, b) = (%v, %v), want same at the ISRC tier through a's third code", tier, same)
	}
	if _, same := sameItem(b, a, domain.Matcher{}); !same {
		t.Error("the match is not symmetric")
	}
	if _, same := sameItem(a, c, domain.Matcher{}); same {
		t.Error("two items sharing no ISRC were folded")
	}

	x := mkAlbum("Pseudonica", "Artist", domain.ProviderDeezer, "1", "00602557618280")
	x.OtherUPCs = []string{"00602557618297"}
	y := mkAlbum("Pseudonica Deluxe", "Artist", domain.ProviderAppleMusic, "2", "00602557618297")
	if tier, same := sameItem(x, y, domain.Matcher{}); !same || tier != domain.EntityResolutionUPC {
		t.Errorf("SameItem(x, y) = (%v, %v), want same at the UPC tier through x's second code", tier, same)
	}
}

func TestSameItem_MusicBrainzKnowingAnyOfTheISRCsOfAnItemDecidesTheRecording(t *testing.T) {
	a := mkTrack("Halo", "Beyonce", domain.ProviderDeezer, "1", "USSM10800001")
	a.OtherISRCs = []string{"USSM10800002"}
	b := mkTrack("Halo (Remastered)", "Beyonce", domain.ProviderAppleMusic, "2", "USSM10800005")
	model := domain.Matcher{}.WithRecordings(domain.RecordingIndex{"USSM10800002": {"rec-1"}, "USSM10800005": {"rec-1"}})

	if tier, same := sameItem(a, b, model); !same || tier != domain.EntityResolutionMBID {
		t.Fatalf("SameItem = (%v, %v), want same at the MusicBrainz tier through a's second ISRC", tier, same)
	}
}

func TestSameItem_MusicBrainzLinkingTwoISRCsToOneRecordingMeansSame(t *testing.T) {
	a := mkTrack("Halo", "Beyonce", domain.ProviderDeezer, "1", "USSM10800001")
	b := mkTrack("Halo (Remastered)", "Beyonce", domain.ProviderAppleMusic, "2", "USSM10800002")
	model := domain.Matcher{}.WithRecordings(domain.RecordingIndex{"USSM10800001": {"rec-1"}, "USSM10800002": {"rec-1"}})

	tier, same := sameItem(a, b, model)

	if !same || tier != domain.EntityResolutionMBID {
		t.Fatalf("SameItem = (%v, %v), want same at the MusicBrainz tier", tier, same)
	}
}

func TestSameItem_MusicBrainzLinkingTwoISRCsToDifferentRecordingsMeansDifferentWhateverTheModelSays(t *testing.T) {
	a := mkTrack("Halo", "Beyonce", domain.ProviderDeezer, "1", "USSM10800001")
	b := mkTrack("Halo", "Beyonce", domain.ProviderAppleMusic, "2", "USSM10800002")
	model := memory.SyntheticMatcher().WithRecordings(domain.RecordingIndex{"USSM10800001": {"rec-1"}, "USSM10800002": {"rec-2"}})

	if _, same := sameItem(a, b, model); same {
		t.Fatal("two ISRCs MusicBrainz puts on different recordings were folded")
	}
}

func TestSameItem_AnISRCMusicBrainzDoesNotKnowLeavesTheModelToDecide(t *testing.T) {
	a := mkTrack("Halo", "Beyonce", domain.ProviderDeezer, "1", "USSM10800001")
	b := mkTrack("Halo", "Beyonce", domain.ProviderAppleMusic, "2", "USSM10800002")
	model := memory.SyntheticMatcher().WithRecordings(domain.RecordingIndex{"USSM10800001": {"rec-1"}})

	if _, same := sameItem(a, b, model); !same {
		t.Fatal("a pair MusicBrainz knows only half of was not left to the model")
	}
}

func TestSameItem_RecordingMBIDsOnTheResultsAreMusicBrainzFacts(t *testing.T) {
	a := mkTrack("Halo", "Beyonce", domain.ProviderDeezer, "1", "")
	b := mkTrack("Halo", "Beyonce", domain.ProviderAppleMusic, "2", "")
	a.RecordingMBID, b.RecordingMBID = "mb-1", "mb-2"

	if _, same := sameItem(a, b, memory.SyntheticMatcher()); same {
		t.Fatal("two different recording MBIDs were folded")
	}
	b.RecordingMBID = "mb-1"
	if _, same := sameItem(a, b, domain.Matcher{}); !same {
		t.Fatal("one recording MBID was not folded")
	}
}

func TestSameItem_TheModelWeighsTheVersionLabelsOfTheTitles(t *testing.T) {
	plain := mkTrack("Halo", "Beyonce", domain.ProviderDeezer, "1", "")
	live := mkTrack("Halo (Live)", "Beyonce", domain.ProviderAppleMusic, "2", "")
	copyOfPlain := mkTrack("HALO", "Beyonce", domain.ProviderAppleMusic, "3", "")
	model := memory.SyntheticMatcher()

	if _, same := sameItem(plain, live, model); same {
		t.Error("a live version was folded into the studio one")
	}
	if _, same := sameItem(plain, copyOfPlain, model); !same {
		t.Error("the same title in another case was not folded")
	}
}

func TestSameItem_WithoutAModelOnlyFactsFold(t *testing.T) {
	a := mkTrack("Halo", "Beyonce", domain.ProviderDeezer, "1", "")
	b := mkTrack("Halo", "Beyonce", domain.ProviderAppleMusic, "2", "")

	if _, same := sameItem(a, b, domain.Matcher{}); same {
		t.Fatal("a zero model folded two items without any fact")
	}
}

func TestSameItem_NeverFoldsItemsOfDifferentKindsOrArtists(t *testing.T) {
	model := memory.SyntheticMatcher()
	a := memory.Res(domain.ResultKindArtist, "Drake", "", domain.ProviderDeezer)
	b := memory.Res(domain.ResultKindArtist, "Drake", "", domain.ProviderITunes)
	if _, same := sameItem(a, b, model); same {
		t.Error("two artists were decided by the item model")
	}
	song := mkTrack("Drake", "Drake", domain.ProviderDeezer, "1", "")
	rec := mkAlbum("Drake", "Drake", domain.ProviderDeezer, "2", "")
	if _, same := sameItem(song, rec, model); same {
		t.Error("a track and an album were folded")
	}
}

func TestSameItem_AProvidersOwnTwoIDsCountAgainstTheMatchOnlyThroughTheModel(t *testing.T) {
	a := mkAlbum("Pseudonica", "Artist", domain.ProviderDeezer, "1", "")
	b := mkAlbum("Pseudonica", "Artist", domain.ProviderDeezer, "2", "")

	if _, same := sameItem(a, b, memory.SyntheticMatcher()); same {
		t.Fatal("two Deezer ids with no global id between them were folded by a model that weighs the rival id against it")
	}
}
