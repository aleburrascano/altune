package downloadfromsearch_test

import (
	"altune/api/app/internal/adapters/downloadfromsearch"
	"altune/api/download"
	"altune/api/search"
	"altune/api/shared/music"
	"context"
	"errors"
	"reflect"
	"testing"
)

type stubMusicBrainz struct {
	isrc      []search.ISRCRecording
	recording search.MusicBrainzRecording
	work      []search.MusicBrainzWorkRecording
	detail    search.MusicBrainzRecordingDetail
	found     bool
	err       error
	asked     string
}

func (s *stubMusicBrainz) RecordingsByISRC(_ context.Context, isrc string) ([]search.ISRCRecording, error) {
	s.asked = isrc
	return s.isrc, s.err
}

func (s *stubMusicBrainz) RecordingByMBID(_ context.Context, mbid string) (search.MusicBrainzRecording, bool, error) {
	s.asked = mbid
	return s.recording, s.found, s.err
}

func (s *stubMusicBrainz) WorkRecordings(_ context.Context, mbid string) ([]search.MusicBrainzWorkRecording, error) {
	s.asked = mbid
	return s.work, s.err
}

func (s *stubMusicBrainz) RecordingDetail(_ context.Context, mbid string) (search.MusicBrainzRecordingDetail, bool, error) {
	s.asked = mbid
	return s.detail, s.found, s.err
}

const cureLiveMBID = "95ccd64c-5b38-43e0-827d-bb14b271372a"

func TestRecordingsByISRC_CarriesEachRecordingAndItsLength(t *testing.T) {
	mb := &stubMusicBrainz{isrc: []search.ISRCRecording{{MBID: "single-edit", Duration: music.KnownTrackLength(220)}, {MBID: "album", Duration: music.KnownTrackLength(237)}}}

	got, err := downloadfromsearch.NewRecordings(mb).RecordingsByISRC(t.Context(), "CAA509814003")

	want := []download.ISRCRecording{{MBID: "single-edit", Duration: music.KnownTrackLength(220)}, {MBID: "album", Duration: music.KnownTrackLength(237)}}
	if err != nil || !reflect.DeepEqual(got, want) || mb.asked != "CAA509814003" {
		t.Errorf("recordings %+v, err %v, asked %q; want %+v for the asked ISRC", got, err, mb.asked, want)
	}
}

func TestRecordingByMBID_CarriesEveryFactAcrossTheDiscoveryBoundary(t *testing.T) {
	mb := &stubMusicBrainz{found: true, recording: search.MusicBrainzRecording{
		MBID: cureLiveMBID, Title: "Boys Don’t Cry", Disambiguation: "live, 1991-03-03: The Limehouse, London, UK",
		Artists: []string{"The Cure"}, ISRCs: []string{"GBAAA8000001"}, Duration: music.KnownTrackLength(187),
	}}

	facts, found, err := downloadfromsearch.NewRecordings(mb).RecordingByMBID(t.Context(), cureLiveMBID)

	want := download.RecordingFacts{
		MBID: cureLiveMBID, Title: "Boys Don’t Cry", Disambiguation: "live, 1991-03-03: The Limehouse, London, UK",
		Artists: []string{"The Cure"}, ISRCs: []download.ISRC{"GBAAA8000001"}, Duration: music.KnownTrackLength(187),
	}
	if err != nil || !found || !reflect.DeepEqual(facts, want) || mb.asked != cureLiveMBID {
		t.Errorf("facts %+v found %v err %v asked %q; want %+v", facts, found, err, mb.asked, want)
	}
}

func TestWorkRecordings_CarriesEveryFactTheRerecordingSearchReads(t *testing.T) {
	mb := &stubMusicBrainz{work: []search.MusicBrainzWorkRecording{{
		MBID: "classic", Title: "It’s Only Love (classic version)", Disambiguation: "2025 re-recording",
		ArtistIDs: []string{"bryan-adams"}, Duration: music.KnownTrackLength(194), Live: true,
	}}}

	got, err := downloadfromsearch.NewRecordings(mb).WorkRecordings(t.Context(), "original")

	want := []download.WorkRecording{{
		MBID: "classic", Title: "It’s Only Love (classic version)", Disambiguation: "2025 re-recording",
		ArtistIDs: []download.MBID{"bryan-adams"}, Live: true,
	}}
	if err != nil || !reflect.DeepEqual(got, want) || mb.asked != "original" {
		t.Errorf("work %+v, err %v, asked %q; want %+v", got, err, mb.asked, want)
	}
}

func TestRecordingDetail_CarriesEveryFactAndRelease(t *testing.T) {
	mb := &stubMusicBrainz{found: true, detail: search.MusicBrainzRecordingDetail{
		MBID: "classic", Title: "It’s Only Love (classic version)", ArtistIDs: []string{"bryan-adams"},
		ISRCs: []string{"IETLH2500023"}, Duration: music.KnownTrackLength(194), FirstReleaseDate: "2025-04-25",
		Releases: []search.MusicBrainzRelease{{Title: "It’s Only Love", Date: "2025-04-25", Status: "Official"}, {Title: "Promo", Date: "2025-04-01", Status: "Promotion"}},
	}}

	got, found, err := downloadfromsearch.NewRecordings(mb).RecordingDetail(t.Context(), "classic")

	want := download.RecordingDetail{
		MBID: "classic", Title: "It’s Only Love (classic version)", ArtistIDs: []download.MBID{"bryan-adams"},
		ISRCs: []download.ISRC{"IETLH2500023"}, Duration: music.KnownTrackLength(194), FirstReleaseDate: "2025-04-25",
		Releases: []download.RecordingRelease{{Title: "It’s Only Love", Date: "2025-04-25", IsOfficial: true}, {Title: "Promo", Date: "2025-04-01"}},
	}
	if err != nil || !found || !reflect.DeepEqual(got, want) || mb.asked != "classic" {
		t.Errorf("detail %+v found %v err %v asked %q; want %+v", got, found, err, mb.asked, want)
	}
}

func TestRecordings_PassNotFoundThrough(t *testing.T) {
	recordings := downloadfromsearch.NewRecordings(&stubMusicBrainz{recording: search.MusicBrainzRecording{MBID: "stale"}})

	if _, found, err := recordings.RecordingByMBID(t.Context(), cureLiveMBID); found || err != nil {
		t.Errorf("unknown recording = found %v err %v; want not found without error", found, err)
	}
	if detail, found, err := recordings.RecordingDetail(t.Context(), cureLiveMBID); found || err != nil || detail.MBID != "" {
		t.Errorf("unknown detail = %+v found %v err %v; want an empty not found", detail, found, err)
	}
}

func TestRecordings_PassFailuresThrough(t *testing.T) {
	boom := errors.New("503")
	recordings := downloadfromsearch.NewRecordings(&stubMusicBrainz{
		err: boom, found: true,
		isrc: []search.ISRCRecording{{MBID: "partial"}}, work: []search.MusicBrainzWorkRecording{{MBID: "partial"}},
	})
	ctx := t.Context()

	if got, err := recordings.RecordingsByISRC(ctx, "isrc"); !errors.Is(err, boom) || got != nil {
		t.Errorf("RecordingsByISRC = %+v, %v; want only the failure", got, err)
	}
	if _, _, err := recordings.RecordingByMBID(ctx, "mbid"); !errors.Is(err, boom) {
		t.Errorf("RecordingByMBID err = %v, want the failure", err)
	}
	if got, err := recordings.WorkRecordings(ctx, "mbid"); !errors.Is(err, boom) || got != nil {
		t.Errorf("WorkRecordings = %+v, %v; want only the failure", got, err)
	}
	if got, found, err := recordings.RecordingDetail(ctx, "mbid"); !errors.Is(err, boom) || found || got.MBID != "" {
		t.Errorf("RecordingDetail = %+v, %v, %v; want only the failure", got, found, err)
	}
}

func TestNoopRecordingLookups_AnswerARecordingNobodyKnowsLikeTheRealLookup(t *testing.T) {
	unknowing := downloadfromsearch.NewRecordings(&stubMusicBrainz{})
	for name, lookups := range map[string]struct {
		isrc      download.ISRCLookup
		recording download.RecordingLookup
	}{
		"no-op":                             {download.NoopISRCLookup(), download.NoopRecordingLookup()},
		"musicbrainz without the recording": {unknowing, unknowing},
	} {
		t.Run(name, func(t *testing.T) {
			if got, err := lookups.isrc.RecordingsByISRC(t.Context(), "USAT21234567"); err != nil || len(got) != 0 {
				t.Errorf("RecordingsByISRC = %+v, %v, want none and no error", got, err)
			}
			if got, found, err := lookups.recording.RecordingByMBID(t.Context(), cureLiveMBID); err != nil || found || !reflect.DeepEqual(got, download.RecordingFacts{}) {
				t.Errorf("RecordingByMBID = %+v, %v, %v, want not found and no error", got, found, err)
			}
		})
	}
}

func TestNoopRerecordingLookup_AnswersARecordingNobodyKnowsLikeTheRealLookup(t *testing.T) {
	for name, lookup := range map[string]download.RerecordingLookup{
		"no-op":                             download.NoopRerecordingLookup(),
		"musicbrainz without the recording": downloadfromsearch.NewRecordings(&stubMusicBrainz{}),
	} {
		t.Run(name, func(t *testing.T) {
			if got, err := lookup.WorkRecordings(t.Context(), cureLiveMBID); err != nil || len(got) != 0 {
				t.Errorf("WorkRecordings = %+v, %v, want none and no error", got, err)
			}
			if got, found, err := lookup.RecordingDetail(t.Context(), cureLiveMBID); err != nil || found || !reflect.DeepEqual(got, download.RecordingDetail{}) {
				t.Errorf("RecordingDetail = %+v, %v, %v, want not found and no error", got, found, err)
			}
		})
	}
}
