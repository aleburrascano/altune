package store_test

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/core/store"
	"altune/api/shared/music"
	"slices"
	"testing"
	"time"
)

func TestMerge_AGroupsYearIsTheEarliestOfItsRecordingsAndItsIDThatRecordings(t *testing.T) {
	fact, ok := store.Merge([]store.Member{{MusicBrainz: mbA, Year: 2025}, {MusicBrainz: mbB, Year: 2023}, {MusicBrainz: mbC}})

	if !ok || fact.Year != 2023 || fact.MusicBrainz != mbB {
		t.Errorf("Merge = %+v, %v; want year 2023 and the id of the 2023 recording", fact, ok)
	}
}

func TestMerge_AGroupHoldsEveryISRCOfItsRecordingsOnce(t *testing.T) {
	fact, _ := store.Merge([]store.Member{{MusicBrainz: mbA, ISRCs: []string{"USUG12500001", "USUG12500002"}}, {MusicBrainz: mbB, ISRCs: []string{"USUG12500002", "QZDA72500003"}}})

	want := []string{"QZDA72500003", "USUG12500001", "USUG12500002"}
	if !slices.Equal(fact.ISRCs, want) {
		t.Errorf("ISRCs = %v, want %v", fact.ISRCs, want)
	}
}

func TestMerge_AGroupNamesItsComposersWhenEveryRecordingsWorksAgree(t *testing.T) {
	fact, _ := store.Merge([]store.Member{{MusicBrainz: mbA, Composers: []string{"Shane Boose", "Tony Berg"}}, {MusicBrainz: mbB, Composers: []string{"Tony Berg", "Shane Boose"}}})

	if !slices.Equal(fact.Composers, []string{"Shane Boose", "Tony Berg"}) {
		t.Errorf("Composers = %v, want Shane Boose and Tony Berg", fact.Composers)
	}
}

func TestMerge_AGroupWhoseWorksDisagreeNamesNoComposer(t *testing.T) {
	fact, _ := store.Merge([]store.Member{{MusicBrainz: mbA, Composers: []string{"Shane Boose"}}, {MusicBrainz: mbB, Composers: []string{"Someone Else"}}, {MusicBrainz: mbC}})

	if len(fact.Composers) != 0 {
		t.Errorf("Composers = %v, want none", fact.Composers)
	}
}

func TestMerge_AReleaseGroupMusicBrainzMarksLiveIsALiveFact(t *testing.T) {
	fact, ok := store.Merge([]store.Member{{MusicBrainz: mbA, Year: 2019, Release: core.RecordTypeAlbum, Live: true}})

	if !ok || !fact.Live || fact.Release != core.RecordTypeAlbum {
		t.Errorf("Merge = %+v, %v; want a live album", fact, ok)
	}
}

func TestMerge_NoMemberIsNoFact(t *testing.T) {
	if _, ok := store.Merge(nil); ok {
		t.Error("Merge(nil) found a fact, want none")
	}
}

func youtubeLink(id core.ProviderExternalID) core.ProviderLink {
	return core.ProviderLink{Provider: core.ProviderYouTube, ExternalID: id, URL: "https://music.youtube.com/browse/" + string(id)}
}

func lpResult(image string, release core.RecordType) find.Result {
	return find.Result{Kind: find.KindAlbum, Title: "I Barely Know Her", Artists: []string{"sombr"}, Release: release, Image: image, Sources: []core.ProviderLink{youtubeLink("MPREb_Va0lfSWvZTo")}}
}

var lpKey = store.Key{Kind: find.KindAlbum, YouTube: "MPREb_Va0lfSWvZTo"}

func recalledAlbum(t *testing.T, ageDays int, member store.Member) store.Recalled {
	t.Helper()
	return store.Recalled{Link: store.StoredLink{Link: mustLink(t, store.OutcomeLinked, member.MusicBrainz), Version: store.RuleVersion, At: fillNow.Add(-time.Duration(ageDays) * day)}, Members: []store.Member{member}}
}

func TestEnrich_ALinkedAlbumGetsItsYearMusicBrainzIDAndACoverWhereYouTubeHasNone(t *testing.T) {
	copies := find.Copies{Results: []find.Result{lpResult("", core.RecordTypeAlbum)}}
	recalled := map[store.Key]store.Recalled{lpKey: recalledAlbum(t, 1, store.Member{MusicBrainz: mbA, Year: 2025, Release: core.RecordTypeAlbum, Cover: "https://coverartarchive.org/release-group/a74b1b7f-71a5-4011-9441-d0b5e4122711/front-500"})}

	got := store.Enrich(copies, recalled, fillNow).Results[0]

	if got.Year != 2025 || got.MusicBrainz != mbA || got.Image != "https://coverartarchive.org/release-group/a74b1b7f-71a5-4011-9441-d0b5e4122711/front-500" || !got.Stored {
		t.Errorf("Enrich = %+v, want year 2025, the MusicBrainz id, the cover and stored", got)
	}
}

func TestEnrich_ALinkedTrackCarriesEveryISRCAndTheCreditsOfItsEarliestRecording(t *testing.T) {
	song := find.Result{Kind: find.KindTrack, Title: "Work", Artists: []string{"Rihanna", "Drake"}, Sources: []core.ProviderLink{youtubeLink("HL1UzIK-flA")}}
	key := store.Key{Kind: find.KindTrack, YouTube: "HL1UzIK-flA"}
	early := store.Member{MusicBrainz: mbA, Year: 2016, ISRCs: []string{"QM5FT1600116"}, Credits: []store.Credit{{Artist: mbB, Name: "Rihanna"}, {Artist: mbC, Name: "Drake"}}}
	late := store.Member{MusicBrainz: mbB, Year: 2017, ISRCs: []string{"QM5FT1600117"}, Credits: []store.Credit{{Artist: mbB, Name: "Rihanna"}}}
	recalled := map[store.Key]store.Recalled{key: {Link: store.StoredLink{Link: mustLink(t, store.OutcomeLinked, mbA, mbB), Version: store.RuleVersion, At: fillNow.Add(-day)}, Members: []store.Member{late, early}}}

	got := store.Enrich(find.Copies{Results: []find.Result{song}}, recalled, fillNow).Results[0]

	wantCredits := []find.Credit{{Name: "Rihanna", MusicBrainz: mbB}, {Name: "Drake", MusicBrainz: mbC}}
	if got.MusicBrainz != mbA || !slices.Equal(got.ISRCs, []string{"QM5FT1600116", "QM5FT1600117"}) || !slices.Equal(got.Credits, wantCredits) {
		t.Errorf("Enrich = %+v, want the 2016 recording's id and credits and both ISRCs", got)
	}
}

func TestEnrich_YouTubesOwnCoverIsKept(t *testing.T) {
	copies := find.Copies{Results: []find.Result{lpResult("https://lh3.googleusercontent.com/lp", core.RecordTypeAlbum)}}
	recalled := map[store.Key]store.Recalled{lpKey: recalledAlbum(t, 1, store.Member{MusicBrainz: mbA, Cover: "https://coverartarchive.org/x"})}

	got := store.Enrich(copies, recalled, fillNow).Results[0]

	if got.Image != "https://lh3.googleusercontent.com/lp" {
		t.Errorf("Image = %q, want YouTube's", got.Image)
	}
}

func TestEnrich_WhereTheReleaseTypeDisagreesMusicBrainzWins(t *testing.T) {
	copies := find.Copies{Results: []find.Result{lpResult("", core.RecordTypeAlbum)}}
	recalled := map[store.Key]store.Recalled{lpKey: recalledAlbum(t, 1, store.Member{MusicBrainz: mbA, Release: core.RecordTypeEP})}

	got := store.Enrich(copies, recalled, fillNow).Results[0]

	if got.Release != core.RecordTypeEP {
		t.Errorf("Release = %q, want MusicBrainz's ep", got.Release)
	}
}

func TestEnrich_AYearYouTubeHasIsKept(t *testing.T) {
	result := lpResult("", core.RecordTypeAlbum)
	result.Year = 2024
	recalled := map[store.Key]store.Recalled{lpKey: recalledAlbum(t, 1, store.Member{MusicBrainz: mbA, Year: 2025})}

	got := store.Enrich(find.Copies{Results: []find.Result{result}}, recalled, fillNow).Results[0]

	if got.Year != 2024 {
		t.Errorf("Year = %d, want YouTube's 2024", got.Year)
	}
}

func TestEnrich_AnExpiredLinkAddsNothingAndIsNotStored(t *testing.T) {
	copies := find.Copies{Results: []find.Result{lpResult("", core.RecordTypeAlbum)}}
	recalled := map[store.Key]store.Recalled{lpKey: recalledAlbum(t, 31, store.Member{MusicBrainz: mbA, Year: 2025})}

	got := store.Enrich(copies, recalled, fillNow).Results[0]

	if got.Year != 0 || got.MusicBrainz != "" || got.Stored {
		t.Errorf("Enrich = %+v, want YouTube's facts only and not stored", got)
	}
}

func TestEnrich_ANoneOutcomeAddsNothingButIsStored(t *testing.T) {
	copies := find.Copies{Results: []find.Result{lpResult("", core.RecordTypeAlbum)}}
	recalled := map[store.Key]store.Recalled{lpKey: {Link: store.StoredLink{Link: mustLink(t, store.OutcomeNone), Version: store.RuleVersion, At: fillNow.Add(-day)}}}

	got := store.Enrich(copies, recalled, fillNow).Results[0]

	if got.MusicBrainz != "" || got.Year != 0 || !got.Stored {
		t.Errorf("Enrich = %+v, want nothing added and stored", got)
	}
}

func TestKeysOf_EachResultIsKeyedByItsFirstYouTubeSource(t *testing.T) {
	other := core.ProviderLink{Provider: core.ProviderMusicBrainz, ExternalID: "x"}
	copies := find.Copies{Results: []find.Result{
		{Kind: find.KindTrack, Title: "a", Sources: []core.ProviderLink{other, youtubeLink("song"), youtubeLink("video")}},
		{Kind: find.KindTrack, Title: "b", Sources: []core.ProviderLink{other}},
	}}

	got := store.KeysOf(copies)

	if !slices.Equal(got, []store.Key{{Kind: find.KindTrack, YouTube: "song"}}) {
		t.Errorf("KeysOf = %v, want only the song's key", got)
	}
}

func TestWantedOf_TheShownItemsWithoutAFreshLinkAreWantedWithTheirCatalogText(t *testing.T) {
	song := find.Result{Kind: find.KindTrack, Title: "back to friends", Artists: []string{"sombr", "Yukon"}, Length: music.KnownTrackLength(200), Sources: []core.ProviderLink{youtubeLink("c-8abSPAPOU")}}
	stored := find.Result{Kind: find.KindArtist, Title: "sombr", Stored: true, Sources: []core.ProviderLink{youtubeLink("UCyI0V6RmULLsRxegMTCmkWQ")}}
	lp := lpResult("", core.RecordTypeAlbum)
	noYouTube := find.Result{Kind: find.KindTrack, Title: "x", Sources: []core.ProviderLink{{Provider: core.ProviderMusicBrainz, ExternalID: "x"}}}
	slate := find.Slate{Top: &stored, Sections: []find.Section{{Kind: find.KindTrack, Results: []find.Result{song, noYouTube}}, {Kind: find.KindAlbum, Results: []find.Result{lp}}}}

	got := store.WantedOf(slate)

	want := []store.Wanted{
		{Key: store.Key{Kind: find.KindTrack, YouTube: "c-8abSPAPOU"}, Title: "back to friends", Artist: "sombr", Length: music.KnownTrackLength(200)},
		{Key: lpKey, Title: "I Barely Know Her", Artist: "sombr", Release: core.RecordTypeAlbum},
	}
	if len(got) != len(want) {
		t.Fatalf("WantedOf = %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("wanted %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}
