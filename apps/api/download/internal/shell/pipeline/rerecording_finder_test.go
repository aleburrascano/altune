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

func laterClassic(rec core.WorkRecording) (core.WorkRecording, core.RecordingDetail) {
	return rec, core.RecordingDetail{
		MBID: rec.MBID, Title: rec.Title, ArtistIDs: rec.ArtistIDs, ISRCs: []core.ISRC{"IETLH2500099"},
		FirstReleaseDate: "2025-04-25", Releases: official("Classic", "2025-04-25"),
	}
}

func TestFindRerecording_NoneWhenMusicBrainzDoesNotKnowTheOriginal(t *testing.T) {
	if label, found := findRerecording(t, &stubRerecordingLookup{work: itsOnlyLoveWork().work}); found {
		t.Errorf("FindRerecording = %+v, true; want none", label)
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
