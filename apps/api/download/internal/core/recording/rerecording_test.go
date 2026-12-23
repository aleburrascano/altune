package recording_test

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/core/recording"
	"altune/api/shared/music"
	"slices"
	"testing"
)

const (
	bryanAdams        core.MBID = "4dbf5678-7a31-406a-abbe-232f8ac2cd63"
	tinaTurner        core.MBID = "00000000-0000-0000-0000-0000000000bb"
	otherArtist       core.MBID = "00000000-0000-0000-0000-0000000000aa"
	itsOnlyLove       core.MBID = "7933a65c-2c66-4ec1-9880-e46b5d2f05de"
	itsOnlyLoveClassi core.MBID = "25d68187-ee71-4f06-9e58-0b49d66bf8a8"
	classicOnAlbum    core.MBID = "e5cdd7d1-727a-4a5d-9318-11a1cb8e19dc"
	classicOnClassic  core.MBID = "9857887e-aa9a-47b0-868a-0f51049cdaed"
)

func official(title, date string) []core.RecordingRelease {
	return []core.RecordingRelease{{Title: title, Date: date, IsOfficial: true}}
}

func itsOnlyLoveOriginal() core.RecordingDetail {
	return core.RecordingDetail{
		MBID: itsOnlyLove, Title: "It’s Only Love", ArtistIDs: []core.MBID{bryanAdams},
		Duration: music.KnownTrackLength(195), FirstReleaseDate: "1984-10-29", Releases: official("Reckless", "1984-10-29"),
	}
}

func itsOnlyLoveWork() []core.WorkRecording {
	return []core.WorkRecording{
		{MBID: itsOnlyLove, Title: "It’s Only Love", ArtistIDs: []core.MBID{bryanAdams}},
		{MBID: classicOnAlbum, Title: "It’s Only Love (classic version)", ArtistIDs: []core.MBID{bryanAdams}},
		{MBID: "b9eec01c-7c0b-48c2-ba44-f0b9952e6599", Title: "It’s Only Love (live at The Royal Albert Hall 2024)", ArtistIDs: []core.MBID{bryanAdams}},
		{MBID: "8d393956-4a15-4bf8-982b-d4e0aea20550", Title: "It’s Only Love", ArtistIDs: []core.MBID{bryanAdams}, Live: true},
		{MBID: "5d216325", Title: "It's Only Love", ArtistIDs: []core.MBID{bryanAdams}},
		{MBID: classicOnClassic, Title: "It’s Only Love (classic version)", ArtistIDs: []core.MBID{bryanAdams}},
		{MBID: itsOnlyLoveClassi, Title: "It’s Only Love (classic version)", ArtistIDs: []core.MBID{bryanAdams}},
	}
}

func itsOnlyLoveClassicDetails() []core.RecordingDetail {
	return []core.RecordingDetail{
		{
			MBID: classicOnAlbum, Title: "It’s Only Love (classic version)", ArtistIDs: []core.MBID{bryanAdams},
			FirstReleaseDate: "2025-05-09", Releases: official("Bryan Adams: Classic", "2025-05-09"),
		},
		{
			MBID: classicOnClassic, Title: "It’s Only Love (classic version)", ArtistIDs: []core.MBID{bryanAdams},
			FirstReleaseDate: "2025-05-09", Releases: official("Classic", "2025-05-09"),
		},
		{
			MBID: itsOnlyLoveClassi, Title: "It’s Only Love (classic version)", ArtistIDs: []core.MBID{bryanAdams},
			ISRCs: []core.ISRC{"IETLH2500023"}, Duration: music.KnownTrackLength(194), FirstReleaseDate: "2025-04-25", Releases: official("It’s Only Love", "2025-04-25"),
		},
	}
}

func byBryanAdams(mbid core.MBID, title string) core.WorkRecording {
	return core.WorkRecording{MBID: mbid, Title: title, ArtistIDs: []core.MBID{bryanAdams}}
}

func laterClassic(mbid core.MBID, title string) core.RecordingDetail {
	return core.RecordingDetail{
		MBID: mbid, Title: title, ArtistIDs: []core.MBID{bryanAdams}, ISRCs: []core.ISRC{"IETLH2500099"},
		FirstReleaseDate: "2025-04-25", Releases: official("Classic", "2025-04-25"),
	}
}

func mbidsOf(work []core.WorkRecording) []core.MBID {
	ids := make([]core.MBID, len(work))
	for i, rec := range work {
		ids[i] = rec.MBID
	}
	return ids
}

func TestLabelledRerecordings_ItsOnlyLoveKeepsTheThreeClassicVersions(t *testing.T) {
	got := recording.LabelledRerecordings(itsOnlyLoveOriginal(), itsOnlyLoveWork())

	if want := []core.MBID{classicOnAlbum, classicOnClassic, itsOnlyLoveClassi}; !slices.Equal(mbidsOf(got), want) {
		t.Fatalf("LabelledRerecordings = %v, want %v", mbidsOf(got), want)
	}
}

func TestLabelledRerecordings_KeepsNoneThatIsNotALabelledStudioRerecordingByTheSameLeadArtist(t *testing.T) {
	liveByAttribute := byBryanAdams("live-attr", "It’s Only Love (classic version)")
	liveByAttribute.Live = true
	liveInDisambiguation := byBryanAdams("live-disamb", "It’s Only Love")
	liveInDisambiguation.Disambiguation = "classic version, live"
	noArtist := byBryanAdams("no-artist", "It’s Only Love (classic version)")
	noArtist.ArtistIDs = nil
	otherLead := byBryanAdams("other-lead", "It’s Only Love (classic version)")
	otherLead.ArtistIDs = []core.MBID{otherArtist}

	for name, work := range map[string][]core.WorkRecording{
		"live by attribute":          {liveByAttribute},
		"live by title":              {byBryanAdams("live-title", "It’s Only Love (classic version) (live at The Royal Albert Hall 2024)")},
		"live in disambiguation":     {liveInDisambiguation},
		"no re-recording label":      {byBryanAdams("unlabelled", "It's Only Love")},
		"another lead artist":        {otherLead},
		"another song of the work":   {byBryanAdams("other-song", "Heaven (classic version)")},
		"no artist credit":           {noArtist},
		"a remaster in brackets":     {byBryanAdams("remaster", "It’s Only Love (Remastered 2014)")},
		"a remaster after a dash":    {byBryanAdams("remaster", "It’s Only Love - 2004 Remaster")},
		"only the original listed":   itsOnlyLoveWork()[:1],
		"golden without the classic": itsOnlyLoveWork()[2:5],
	} {
		t.Run(name, func(t *testing.T) {
			if got := recording.LabelledRerecordings(itsOnlyLoveOriginal(), work); len(got) != 0 {
				t.Errorf("LabelledRerecordings = %v; want none", mbidsOf(got))
			}
		})
	}
}

func TestLabelledRerecordings_NoneWhenTheOriginalHasNoArtistCredit(t *testing.T) {
	original := itsOnlyLoveOriginal()
	original.ArtistIDs = nil

	if got := recording.LabelledRerecordings(original, []core.WorkRecording{byBryanAdams("classic", "It’s Only Love (classic version)")}); len(got) != 0 {
		t.Fatalf("LabelledRerecordings = %v; want none when the original names no lead artist", mbidsOf(got))
	}
}

func TestLabelledRerecordings_KnowsEveryReRecordingLabel(t *testing.T) {
	inDisambiguation := byBryanAdams("disamb", "It’s Only Love")
	inDisambiguation.Disambiguation = "re-recording"
	work := []core.WorkRecording{
		byBryanAdams("re-recorded", "It’s Only Love (Re-Recorded)"),
		inDisambiguation,
		byBryanAdams("rerecorded", "It’s Only Love (Rerecorded)"),
		byBryanAdams("taylors", "It’s Only Love (Taylor’s Version)"),
		byBryanAdams("taylors-caps", "IT'S ONLY LOVE (TAYLOR'S VERSION)"),
		byBryanAdams("classic", "It’s Only Love (classic version)"),
	}

	got := recording.LabelledRerecordings(itsOnlyLoveOriginal(), work)

	if !slices.Equal(mbidsOf(got), mbidsOf(work)) {
		t.Fatalf("LabelledRerecordings = %v, want every one of %v", mbidsOf(got), mbidsOf(work))
	}
}

func TestLabelledRerecordings_FollowsTheLeadArtistOfTheCreditNotItsOtherNames(t *testing.T) {
	duet := byBryanAdams("duet", "It’s Only Love (classic version)")
	duet.ArtistIDs = []core.MBID{bryanAdams, tinaTurner}
	featuring := byBryanAdams("featuring", "It’s Only Love (classic version)")
	featuring.ArtistIDs = []core.MBID{tinaTurner, bryanAdams}

	got := recording.LabelledRerecordings(itsOnlyLoveOriginal(), []core.WorkRecording{duet, featuring})

	if want := []core.MBID{"duet"}; !slices.Equal(mbidsOf(got), want) {
		t.Fatalf("LabelledRerecordings = %v, want %v: Bryan Adams & Tina Turner counts, Tina Turner feat. Bryan Adams does not", mbidsOf(got), want)
	}
}

func TestRerecordingCandidate_ReleasedLaterOfficiallyNeedsAFirstReleaseAfterTheOriginalAndAnOfficialRelease(t *testing.T) {
	cases := []struct {
		name     string
		date     string
		releases []core.RecordingRelease
		want     bool
	}{
		{"later and official", "2025-04-25", official("Classic", "2025-04-25"), true},
		{"a year-only date after the original", "2025", official("Classic", "2025"), true},
		{"released before the original", "1984-01-01", official("Classic", "1984-01-01"), false},
		{"the same day as the original", "1984-10-29", official("Reckless", "1984-10-29"), false},
		{"no release date", "", official("Classic", "2025-04-25"), false},
		{"no official release", "2025-04-25", []core.RecordingRelease{{Title: "Classic", Date: "2025-04-25"}}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			candidate := laterClassic("classic", "It’s Only Love (classic version)")
			candidate.FirstReleaseDate, candidate.Releases = tc.date, tc.releases

			if got := (recording.RerecordingCandidate{Original: itsOnlyLoveOriginal(), Candidate: candidate}).ReleasedLaterOfficially(); got != tc.want {
				t.Errorf("ReleasedLaterOfficially = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestChooseRerecording_ItsOnlyLoveTakesTheClassicVersionWithAnISRC(t *testing.T) {
	label, found := recording.ChooseRerecording(itsOnlyLoveClassicDetails())

	want := core.TrackLabel{
		MBID: itsOnlyLoveClassi, Title: "It’s Only Love (classic version)", Album: "It’s Only Love",
		Year: 2025, ISRC: "IETLH2500023", Duration: music.KnownTrackLength(194),
	}
	if !found || label != want {
		t.Fatalf("ChooseRerecording = %+v, %v; want %+v, true", label, found, want)
	}
}

func TestChooseRerecording_NoneFromNoCandidates(t *testing.T) {
	if label, found := recording.ChooseRerecording(nil); found || label != (core.TrackLabel{}) {
		t.Fatalf("ChooseRerecording = %+v, %v; want zero, false", label, found)
	}
}

func TestChooseRerecording_PrefersAnISRCThenTheEarliestReleaseThenListOrder(t *testing.T) {
	first := laterClassic("first", "It’s Only Love (Re-Recorded)")
	first.ISRCs, first.FirstReleaseDate = nil, "2020-01-01"
	second := laterClassic("second", "It’s Only Love")
	second.FirstReleaseDate = "2024-06-01"
	third := laterClassic("third", "It’s Only Love (Rerecorded)")
	third.FirstReleaseDate = "2023-03-01"
	fourth := laterClassic("fourth", "It’s Only Love (Taylor’s Version)")
	fourth.FirstReleaseDate = "2023-03-01"

	label, found := recording.ChooseRerecording([]core.RecordingDetail{first, second, third, fourth})

	if !found || label.MBID != "third" {
		t.Fatalf("ChooseRerecording = %+v, %v; want third (ISRC, earliest, first listed)", label, found)
	}
}

func TestChooseRerecording_LabelTakesTheEarliestOfficialRelease(t *testing.T) {
	detail := laterClassic("multi", "It’s Only Love (classic version)")
	detail.Releases = []core.RecordingRelease{
		{Title: "Bootleg", Date: "2024-01-01"},
		{Title: "Undated", IsOfficial: true},
		{Title: "Later", Date: "2026-02-02", IsOfficial: true},
		{Title: "Earliest", Date: "2025-04-25", IsOfficial: true},
	}

	label, found := recording.ChooseRerecording([]core.RecordingDetail{detail})

	if !found || label.Album != "Earliest" || label.Year != 2025 {
		t.Fatalf("ChooseRerecording = %+v, %v; want album Earliest, year 2025", label, found)
	}
}

func TestChooseRerecording_LabelTakesTheFirstListedOfSeveralUndatedOfficialReleases(t *testing.T) {
	detail := laterClassic("undated", "It’s Only Love (classic version)")
	detail.Releases = []core.RecordingRelease{
		{Title: "First", IsOfficial: true},
		{Title: "Second", IsOfficial: true},
	}

	label, found := recording.ChooseRerecording([]core.RecordingDetail{detail})

	if !found || label.Album != "First" || label.Year != 0 {
		t.Fatalf("ChooseRerecording = %+v, %v; want album First and no year", label, found)
	}
}

func TestChooseRerecording_LabelsATaylorsVersionWithItsReleaseAndISRC(t *testing.T) {
	detail := laterClassic("tv", "IT'S ONLY LOVE (TAYLOR'S VERSION)")
	detail.Releases = official("Only Love (Taylor's Version)", "2025-04-25")

	label, found := recording.ChooseRerecording([]core.RecordingDetail{detail})

	want := core.TrackLabel{
		MBID: "tv", Title: "IT'S ONLY LOVE (TAYLOR'S VERSION)", Album: "Only Love (Taylor's Version)",
		Year: 2025, ISRC: "IETLH2500099",
	}
	if !found || label != want {
		t.Fatalf("ChooseRerecording = %+v, %v; want %+v, true", label, found, want)
	}
}

func TestChooseRerecording_AYearOnlyReleaseDateGivesItsYear(t *testing.T) {
	detail := laterClassic("year-only", "It’s Only Love (classic version)")
	detail.FirstReleaseDate = "2025"
	detail.Releases = official("Classic", "2025")

	label, found := recording.ChooseRerecording([]core.RecordingDetail{detail})

	if !found || label.MBID != "year-only" || label.Year != 2025 || label.Album != "Classic" {
		t.Fatalf("ChooseRerecording = %+v, %v; want year-only, Classic, 2025, true", label, found)
	}
}

func TestChooseRerecording_TheSameCandidatesGiveTheSameAnswerEveryTime(t *testing.T) {
	for i := range 20 {
		label, found := recording.ChooseRerecording(itsOnlyLoveClassicDetails())
		if !found || label.MBID != itsOnlyLoveClassi {
			t.Fatalf("run %d: ChooseRerecording = %+v, %v; want %s", i, label, found, itsOnlyLoveClassi)
		}
	}
}
