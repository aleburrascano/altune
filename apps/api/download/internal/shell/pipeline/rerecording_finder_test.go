package pipeline_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/core"
	"altune/api/shared/logging"
	"altune/api/shared/music"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

const (
	bryanAdams        = "4dbf5678-7a31-406a-abbe-232f8ac2cd63"
	itsOnlyLove       = "7933a65c-2c66-4ec1-9880-e46b5d2f05de"
	itsOnlyLoveClassi = "25d68187-ee71-4f06-9e58-0b49d66bf8a8"
	otherArtist       = "00000000-0000-0000-0000-0000000000aa"
)

type stubRerecordingLookup struct {
	work        []core.WorkRecording
	details     map[string]core.RecordingDetail
	workErr     error
	detailErr   map[string]error
	detailCalls int
}

func (s *stubRerecordingLookup) WorkRecordings(context.Context, core.MBID) ([]core.WorkRecording, error) {
	return s.work, s.workErr
}

func (s *stubRerecordingLookup) RecordingDetail(_ context.Context, mbid core.MBID) (core.RecordingDetail, bool, error) {
	s.detailCalls++
	if err := s.detailErr[string(mbid)]; err != nil {
		return core.RecordingDetail{}, false, err
	}
	detail, ok := s.details[string(mbid)]
	return detail, ok, nil
}

func official(title, date string) []core.RecordingRelease {
	return []core.RecordingRelease{{Title: title, Date: date, IsOfficial: true}}
}

func itsOnlyLoveOriginal() core.RecordingDetail {
	return core.RecordingDetail{
		MBID: itsOnlyLove, Title: "It’s Only Love", ArtistIDs: []core.MBID{bryanAdams},
		Duration: music.KnownTrackLength(195), FirstReleaseDate: "1984-10-29", Releases: official("Reckless", "1984-10-29"),
	}
}

func itsOnlyLoveWork() *stubRerecordingLookup {
	work := []core.WorkRecording{
		{MBID: itsOnlyLove, Title: "It’s Only Love", ArtistIDs: []core.MBID{bryanAdams}},
		{MBID: "e5cdd7d1-727a-4a5d-9318-11a1cb8e19dc", Title: "It’s Only Love (classic version)", ArtistIDs: []core.MBID{bryanAdams}},
		{MBID: "b9eec01c-7c0b-48c2-ba44-f0b9952e6599", Title: "It’s Only Love (live at The Royal Albert Hall 2024)", ArtistIDs: []core.MBID{bryanAdams}},
		{MBID: "8d393956-4a15-4bf8-982b-d4e0aea20550", Title: "It’s Only Love", ArtistIDs: []core.MBID{bryanAdams}, Live: true},
		{MBID: "5d216325", Title: "It's Only Love", ArtistIDs: []core.MBID{bryanAdams}},
		{MBID: "9857887e-aa9a-47b0-868a-0f51049cdaed", Title: "It’s Only Love (classic version)", ArtistIDs: []core.MBID{bryanAdams}},
		{MBID: itsOnlyLoveClassi, Title: "It’s Only Love (classic version)", ArtistIDs: []core.MBID{bryanAdams}},
	}
	details := map[string]core.RecordingDetail{itsOnlyLove: itsOnlyLoveOriginal()}
	details["e5cdd7d1-727a-4a5d-9318-11a1cb8e19dc"] = core.RecordingDetail{
		MBID: "e5cdd7d1-727a-4a5d-9318-11a1cb8e19dc", Title: "It’s Only Love (classic version)", ArtistIDs: []core.MBID{bryanAdams},
		FirstReleaseDate: "2025-05-09", Releases: official("Bryan Adams: Classic", "2025-05-09"),
	}
	details["9857887e-aa9a-47b0-868a-0f51049cdaed"] = core.RecordingDetail{
		MBID: "9857887e-aa9a-47b0-868a-0f51049cdaed", Title: "It’s Only Love (classic version)", ArtistIDs: []core.MBID{bryanAdams},
		FirstReleaseDate: "2025-05-09", Releases: official("Classic", "2025-05-09"),
	}
	details[itsOnlyLoveClassi] = core.RecordingDetail{
		MBID: itsOnlyLoveClassi, Title: "It’s Only Love (classic version)", ArtistIDs: []core.MBID{bryanAdams},
		ISRCs: []core.ISRC{"IETLH2500023"}, Duration: music.KnownTrackLength(194), FirstReleaseDate: "2025-04-25", Releases: official("It’s Only Love", "2025-04-25"),
	}
	return &stubRerecordingLookup{work: work, details: details}
}

func findRerecording(t *testing.T, authority *stubRerecordingLookup) (core.TrackLabel, bool) {
	t.Helper()
	resolver := newResolver(t, downloadtest.SilentRecordingSearch(), lookups{rerecording: authority})
	label, found, err := resolver.FindRerecording(t.Context(), core.RerecordingQuery{OriginalMBID: itsOnlyLove})
	if err != nil {
		t.Fatalf("FindRerecording: %v", err)
	}
	return label, found
}

func TestFindRerecording_BryanAdamsItsOnlyLoveTakesTheClassicVersionWithAnISRC(t *testing.T) {
	logs := logging.CaptureText(t, slog.LevelDebug)

	label, found := findRerecording(t, itsOnlyLoveWork())

	want := core.TrackLabel{
		MBID: itsOnlyLoveClassi, Title: "It’s Only Love (classic version)", Album: "It’s Only Love",
		Year: 2025, ISRC: "IETLH2500023", Duration: music.KnownTrackLength(194),
	}
	if !found || label != want {
		t.Fatalf("FindRerecording = %+v, %v; want %+v, true", label, found, want)
	}
	for _, field := range []string{"acquisition.rerecording_found", "rerecording_mbid=" + itsOnlyLoveClassi, "candidates=3"} {
		if !strings.Contains(logs.String(), field) {
			t.Errorf("log lacks %q:\n%s", field, logs.String())
		}
	}
}

func onlyRecording(rec core.WorkRecording, detail core.RecordingDetail) *stubRerecordingLookup {
	return &stubRerecordingLookup{
		work:    []core.WorkRecording{rec},
		details: map[string]core.RecordingDetail{itsOnlyLove: itsOnlyLoveOriginal(), string(rec.MBID): detail},
	}
}

func laterClassic(rec core.WorkRecording) (core.WorkRecording, core.RecordingDetail) {
	return rec, core.RecordingDetail{
		MBID: rec.MBID, Title: rec.Title, ArtistIDs: rec.ArtistIDs, ISRCs: []core.ISRC{"IETLH2500099"},
		FirstReleaseDate: "2025-04-25", Releases: official("Classic", "2025-04-25"),
	}
}

func TestFindRerecording_NoneWhenNoOtherRecordingIsALabelledLaterStudioRerecordingByTheSameArtist(t *testing.T) {
	liveByAttribute, liveByAttributeDetail := laterClassic(core.WorkRecording{MBID: "live-attr", Title: "It’s Only Love (classic version)", ArtistIDs: []core.MBID{bryanAdams}})
	liveByAttribute.Live = true
	liveByTitle, liveByTitleDetail := laterClassic(core.WorkRecording{MBID: "live-title", Title: "It’s Only Love (classic version) (live at The Royal Albert Hall 2024)", ArtistIDs: []core.MBID{bryanAdams}})
	liveInDisambiguation, liveInDisambiguationDetail := laterClassic(core.WorkRecording{MBID: "live-disamb", Title: "It’s Only Love", Disambiguation: "classic version, live", ArtistIDs: []core.MBID{bryanAdams}})
	unlabelled, unlabelledDetail := laterClassic(core.WorkRecording{MBID: "unlabelled", Title: "It's Only Love", ArtistIDs: []core.MBID{bryanAdams}})
	otherLead, otherLeadDetail := laterClassic(core.WorkRecording{MBID: "other-lead", Title: "It’s Only Love (classic version)", ArtistIDs: []core.MBID{otherArtist}})
	otherSong, otherSongDetail := laterClassic(core.WorkRecording{MBID: "other-song", Title: "Heaven (classic version)", ArtistIDs: []core.MBID{bryanAdams}})
	earlier, earlierDetail := laterClassic(core.WorkRecording{MBID: "earlier", Title: "It’s Only Love (classic version)", ArtistIDs: []core.MBID{bryanAdams}})
	earlierDetail.FirstReleaseDate = "1984-01-01"
	undated, undatedDetail := laterClassic(core.WorkRecording{MBID: "undated", Title: "It’s Only Love (classic version)", ArtistIDs: []core.MBID{bryanAdams}})
	undatedDetail.FirstReleaseDate = ""
	promoOnly, promoOnlyDetail := laterClassic(core.WorkRecording{MBID: "promo", Title: "It’s Only Love (classic version)", ArtistIDs: []core.MBID{bryanAdams}})
	promoOnlyDetail.Releases = []core.RecordingRelease{{Title: "Classic", Date: "2025-04-25"}}
	noArtist, noArtistDetail := laterClassic(core.WorkRecording{MBID: "no-artist", Title: "It’s Only Love (classic version)", ArtistIDs: []core.MBID{bryanAdams}})
	noArtist.ArtistIDs = nil

	for name, authority := range map[string]*stubRerecordingLookup{
		"live by attribute":          onlyRecording(liveByAttribute, liveByAttributeDetail),
		"live by title":              onlyRecording(liveByTitle, liveByTitleDetail),
		"live in disambiguation":     onlyRecording(liveInDisambiguation, liveInDisambiguationDetail),
		"no re-recording label":      onlyRecording(unlabelled, unlabelledDetail),
		"another lead artist":        onlyRecording(otherLead, otherLeadDetail),
		"another song of the work":   onlyRecording(otherSong, otherSongDetail),
		"released before original":   onlyRecording(earlier, earlierDetail),
		"no release date":            onlyRecording(undated, undatedDetail),
		"no official release":        onlyRecording(promoOnly, promoOnlyDetail),
		"no artist credit":           onlyRecording(noArtist, noArtistDetail),
		"only the original listed":   {work: itsOnlyLoveWork().work[:1], details: itsOnlyLoveWork().details},
		"unknown original":           {work: itsOnlyLoveWork().work},
		"golden without the classic": {work: itsOnlyLoveWork().work[2:5], details: itsOnlyLoveWork().details},
	} {
		t.Run(name, func(t *testing.T) {
			if label, found := findRerecording(t, authority); found {
				t.Errorf("FindRerecording = %+v, true; want none", label)
			}
		})
	}
}

func TestFindRerecording_NoneWithoutARerecordingLookup(t *testing.T) {
	resolver := newResolver(t, downloadtest.SilentRecordingSearch(), lookups{})

	label, found, err := resolver.FindRerecording(t.Context(), core.RerecordingQuery{OriginalMBID: itsOnlyLove})

	if err != nil || found || label != (core.TrackLabel{}) {
		t.Fatalf("FindRerecording = %+v, %v, %v; want zero, false, nil", label, found, err)
	}
}

func TestFindRerecording_LogsNoneWithTheCandidateCount(t *testing.T) {
	logs := logging.CaptureText(t, slog.LevelDebug)
	authority := itsOnlyLoveWork()
	authority.work = authority.work[:6]
	authority.details["e5cdd7d1-727a-4a5d-9318-11a1cb8e19dc"] = core.RecordingDetail{}
	delete(authority.details, "9857887e-aa9a-47b0-868a-0f51049cdaed")

	if _, found := findRerecording(t, authority); found {
		t.Fatal("FindRerecording found a re-recording; want none")
	}
	for _, field := range []string{"acquisition.rerecording_none", "original_mbid=" + itsOnlyLove, "candidates=2"} {
		if !strings.Contains(logs.String(), field) {
			t.Errorf("log lacks %q:\n%s", field, logs.String())
		}
	}
}

func TestFindRerecording_PrefersAnISRCThenTheEarliestReleaseThenMusicBrainzOrder(t *testing.T) {
	first, firstDetail := laterClassic(core.WorkRecording{MBID: "first", Title: "It’s Only Love (Re-Recorded)", ArtistIDs: []core.MBID{bryanAdams}})
	firstDetail.ISRCs, firstDetail.FirstReleaseDate = nil, "2020-01-01"
	second, secondDetail := laterClassic(core.WorkRecording{MBID: "second", Title: "It’s Only Love", Disambiguation: "re-recording", ArtistIDs: []core.MBID{bryanAdams}})
	secondDetail.FirstReleaseDate = "2024-06-01"
	third, thirdDetail := laterClassic(core.WorkRecording{MBID: "third", Title: "It’s Only Love (Rerecorded)", ArtistIDs: []core.MBID{bryanAdams}})
	thirdDetail.FirstReleaseDate = "2023-03-01"
	fourth, fourthDetail := laterClassic(core.WorkRecording{MBID: "fourth", Title: "It’s Only Love (Taylor’s Version)", ArtistIDs: []core.MBID{bryanAdams}})
	fourthDetail.FirstReleaseDate = "2023-03-01"
	authority := &stubRerecordingLookup{
		work: []core.WorkRecording{first, second, third, fourth},
		details: map[string]core.RecordingDetail{
			itsOnlyLove: itsOnlyLoveOriginal(), "first": firstDetail, "second": secondDetail, "third": thirdDetail, "fourth": fourthDetail,
		},
	}

	label, found := findRerecording(t, authority)

	if !found || label.MBID != "third" {
		t.Fatalf("FindRerecording = %+v, %v; want third (ISRC, earliest, first listed)", label, found)
	}
}

func TestFindRerecording_LabelTakesTheEarliestOfficialRelease(t *testing.T) {
	rec, detail := laterClassic(core.WorkRecording{MBID: "multi", Title: "It’s Only Love (classic version)", ArtistIDs: []core.MBID{bryanAdams}})
	detail.Releases = []core.RecordingRelease{
		{Title: "Bootleg", Date: "2024-01-01"},
		{Title: "Undated", IsOfficial: true},
		{Title: "Later", Date: "2026-02-02", IsOfficial: true},
		{Title: "Earliest", Date: "2025-04-25", IsOfficial: true},
	}

	label, found := findRerecording(t, onlyRecording(rec, detail))

	if !found || label.Album != "Earliest" || label.Year != 2025 {
		t.Fatalf("FindRerecording = %+v, %v; want album Earliest, year 2025", label, found)
	}
}

const rerecordingLookupCap = 5

func TestFindRerecording_LooksUpAtMostFiveCandidatesBesideTheOriginal(t *testing.T) {
	authority := &stubRerecordingLookup{details: map[string]core.RecordingDetail{itsOnlyLove: itsOnlyLoveOriginal()}}
	for i := range 40 {
		rec, detail := laterClassic(core.WorkRecording{MBID: core.MBID(fmt.Sprintf("classic-%d", i)), Title: "It’s Only Love (classic version)", ArtistIDs: []core.MBID{bryanAdams}})
		detail.Releases = nil
		authority.work = append(authority.work, rec)
		authority.details[string(rec.MBID)] = detail
	}

	findRerecording(t, authority)

	if authority.detailCalls != 1+rerecordingLookupCap {
		t.Fatalf("RecordingDetail calls = %d; want the original plus %d candidates", authority.detailCalls, rerecordingLookupCap)
	}
}

func TestFindRerecording_MusicBrainzErrorsAreReturned(t *testing.T) {
	boom := errors.New("musicbrainz 503")
	originalFails := itsOnlyLoveWork()
	originalFails.detailErr = map[string]error{itsOnlyLove: boom}
	workFails := itsOnlyLoveWork()
	workFails.workErr = boom
	candidateFails := itsOnlyLoveWork()
	candidateFails.detailErr = map[string]error{itsOnlyLoveClassi: boom}

	for name, authority := range map[string]*stubRerecordingLookup{
		"original detail": originalFails, "work recordings": workFails, "candidate detail": candidateFails,
	} {
		t.Run(name, func(t *testing.T) {
			resolver := newResolver(t, downloadtest.SilentRecordingSearch(), lookups{rerecording: authority})
			_, found, err := resolver.FindRerecording(t.Context(), core.RerecordingQuery{OriginalMBID: itsOnlyLove})
			if !errors.Is(err, boom) || found {
				t.Fatalf("FindRerecording = found %v, err %v; want the MusicBrainz error", found, err)
			}
		})
	}
}

func TestFindRerecording_NoneWhenTheLabelledRecordingCameOutTheSameDayAsTheOriginal(t *testing.T) {
	rec, detail := laterClassic(core.WorkRecording{MBID: "same-day", Title: "It’s Only Love (classic version)", ArtistIDs: []core.MBID{bryanAdams}})
	detail.FirstReleaseDate = "1984-10-29"
	detail.Releases = official("Reckless", "1984-10-29")

	if label, found := findRerecording(t, onlyRecording(rec, detail)); found {
		t.Fatalf("FindRerecording = %+v, true; want none for a release that does not sort after the original", label)
	}
}

func TestFindRerecording_FollowsTheLeadArtistOfTheCreditNotItsOtherNames(t *testing.T) {
	const tinaTurner = "00000000-0000-0000-0000-0000000000bb"
	duet, duetDetail := laterClassic(core.WorkRecording{MBID: "duet", Title: "It’s Only Love (classic version)", ArtistIDs: []core.MBID{bryanAdams}})
	duet.ArtistIDs = []core.MBID{bryanAdams, tinaTurner}
	duetDetail.ArtistIDs = duet.ArtistIDs
	featuring, featuringDetail := laterClassic(core.WorkRecording{MBID: "featuring", Title: "It’s Only Love (classic version)", ArtistIDs: []core.MBID{tinaTurner}})
	featuring.ArtistIDs = []core.MBID{tinaTurner, bryanAdams}
	featuringDetail.ArtistIDs = featuring.ArtistIDs

	t.Run("Bryan Adams & Tina Turner counts", func(t *testing.T) {
		label, found := findRerecording(t, onlyRecording(duet, duetDetail))
		if !found || label.MBID != "duet" {
			t.Fatalf("FindRerecording = %+v, %v; want duet, true", label, found)
		}
	})
	t.Run("Tina Turner feat. Bryan Adams does not", func(t *testing.T) {
		if label, found := findRerecording(t, onlyRecording(featuring, featuringDetail)); found {
			t.Fatalf("FindRerecording = %+v, true; want none for another lead artist", label)
		}
	})
}

func TestFindRerecording_TakesATaylorsVersionWrittenWithAStraightApostropheInCapitals(t *testing.T) {
	rec, detail := laterClassic(core.WorkRecording{MBID: "tv", Title: "IT'S ONLY LOVE (TAYLOR'S VERSION)", ArtistIDs: []core.MBID{bryanAdams}})
	detail.Releases = official("Only Love (Taylor's Version)", "2025-04-25")

	label, found := findRerecording(t, onlyRecording(rec, detail))

	want := core.TrackLabel{
		MBID: "tv", Title: "IT'S ONLY LOVE (TAYLOR'S VERSION)", Album: "Only Love (Taylor's Version)",
		Year: 2025, ISRC: "IETLH2500099",
	}
	if !found || label != want {
		t.Fatalf("FindRerecording = %+v, %v; want %+v, true", label, found, want)
	}
}

func TestFindRerecording_NoneForARemasterOfTheOriginal(t *testing.T) {
	for _, title := range []string{"It’s Only Love (Remastered 2014)", "It’s Only Love - 2004 Remaster"} {
		t.Run(title, func(t *testing.T) {
			rec, detail := laterClassic(core.WorkRecording{MBID: "remaster", Title: title, ArtistIDs: []core.MBID{bryanAdams}})
			if label, found := findRerecording(t, onlyRecording(rec, detail)); found {
				t.Fatalf("FindRerecording = %+v, true; want none for a recording without a re-recording label", label)
			}
		})
	}
}

func TestFindRerecording_SkipsACandidateMusicBrainzNoLongerKnowsAndTakesTheNext(t *testing.T) {
	gone, _ := laterClassic(core.WorkRecording{MBID: "gone", Title: "It’s Only Love (classic version)", ArtistIDs: []core.MBID{bryanAdams}})
	kept, keptDetail := laterClassic(core.WorkRecording{MBID: "kept", Title: "It’s Only Love (classic version)", ArtistIDs: []core.MBID{bryanAdams}})
	authority := &stubRerecordingLookup{
		work:    []core.WorkRecording{gone, kept},
		details: map[string]core.RecordingDetail{itsOnlyLove: itsOnlyLoveOriginal(), "kept": keptDetail},
	}

	label, found := findRerecording(t, authority)

	if !found || label.MBID != "kept" {
		t.Fatalf("FindRerecording = %+v, %v; want kept, true", label, found)
	}
}

func TestFindRerecording_AYearOnlyReleaseDateAfterTheOriginalCounts(t *testing.T) {
	rec, detail := laterClassic(core.WorkRecording{MBID: "year-only", Title: "It’s Only Love (classic version)", ArtistIDs: []core.MBID{bryanAdams}})
	detail.FirstReleaseDate = "2025"
	detail.Releases = official("Classic", "2025")

	label, found := findRerecording(t, onlyRecording(rec, detail))

	if !found || label.MBID != "year-only" || label.Year != 2025 || label.Album != "Classic" {
		t.Fatalf("FindRerecording = %+v, %v; want year-only, Classic, 2025, true", label, found)
	}
}

func TestFindRerecording_NoneAndNoPanicWhenTheOriginalHasNoArtistCredit(t *testing.T) {
	rec, detail := laterClassic(core.WorkRecording{MBID: "classic", Title: "It’s Only Love (classic version)", ArtistIDs: []core.MBID{bryanAdams}})
	authority := onlyRecording(rec, detail)
	original := itsOnlyLoveOriginal()
	original.ArtistIDs = nil
	authority.details[itsOnlyLove] = original

	if label, found := findRerecording(t, authority); found {
		t.Fatalf("FindRerecording = %+v, true; want none when the original names no lead artist", label)
	}
}

func TestFindRerecording_TheSameWorkGivesTheSameAnswerEveryTime(t *testing.T) {
	for i := range 20 {
		label, found := findRerecording(t, itsOnlyLoveWork())
		if !found || label.MBID != itsOnlyLoveClassi {
			t.Fatalf("run %d: FindRerecording = %+v, %v; want %s", i, label, found, itsOnlyLoveClassi)
		}
	}
}
