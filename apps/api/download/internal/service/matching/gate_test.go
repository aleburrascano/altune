package matching_test

import (
	"altune/api/download/internal/domain"
	"altune/api/download/internal/service/matching"
	"altune/api/shared/music"
	"errors"
	"testing"
)

func TestGate_AdmitFetched(t *testing.T) {
	const floor = 112
	muxed := domain.SourceFormat{ID: "18", Kbps: 96}
	audioOnly := domain.SourceFormat{ID: "140", Kbps: 130}
	cases := []struct {
		name    string
		gate    matching.ReplacementGate
		grade   domain.Grade
		fetched domain.SourceFormat
		wantErr error
	}{
		{"a muxed file at A takes a same-grade audio-only stream", matching.ReplacementGate{Current: domain.GradeA, Stored: muxed, FloorKbps: floor}, domain.GradeA, audioOnly, nil},
		{"a muxed file at A refuses a lower-grade audio-only stream", matching.ReplacementGate{Current: domain.GradeA, Stored: muxed, FloorKbps: floor}, domain.GradeB, audioOnly, matching.ErrNotAnUpgrade},
		{"a muxed file at A refuses a same-grade muxed stream", matching.ReplacementGate{Current: domain.GradeA, Stored: muxed, FloorKbps: floor}, domain.GradeA, muxed, matching.ErrNotAnUpgrade},
		{"a muxed file at A refuses an audio-only stream under the floor", matching.ReplacementGate{Current: domain.GradeA, Stored: muxed, FloorKbps: floor}, domain.GradeA, domain.SourceFormat{ID: "139", Kbps: 48}, matching.ErrNotAnUpgrade},
		{"an audio-only file at A takes no same-grade stream", matching.ReplacementGate{Current: domain.GradeA}, domain.GradeA, audioOnly, matching.ErrNotAnUpgrade},
		{"a muxed file at B still takes a higher grade", matching.ReplacementGate{Current: domain.GradeB, Stored: muxed, FloorKbps: floor}, domain.GradeA, muxed, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.gate.AdmitFetched(tc.grade, tc.fetched, music.TrackLength{})
			if !errors.Is(err, tc.wantErr) || (tc.wantErr == nil && err != nil) {
				t.Errorf("AdmitFetched = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestGate_AdmitFetchedByCatalogLength(t *testing.T) {
	fmt140 := domain.SourceFormat{ID: "140", Kbps: 130}
	cases := []struct {
		name    string
		gate    matching.ReplacementGate
		grade   domain.Grade
		seconds float64
		wantErr error
	}{
		{"a file fitting the catalog replaces a missing stored edit", matching.ReplacementGate{Current: domain.GradeB, CatalogLength: music.KnownTrackLength(285), StoredLength: music.KnownTrackLength(231)}, domain.GradeB, 285, nil},
		{"a fitting stored file keeps the tie, fetched fitting", matching.ReplacementGate{Current: domain.GradeB, CatalogLength: music.KnownTrackLength(285), StoredLength: music.KnownTrackLength(284)}, domain.GradeB, 285, matching.ErrNotAnUpgrade},
		{"a fitting stored file keeps the tie, fetched missing", matching.ReplacementGate{Current: domain.GradeB, CatalogLength: music.KnownTrackLength(285), StoredLength: music.KnownTrackLength(284)}, domain.GradeB, 231, matching.ErrNotAnUpgrade},
		{"a fetched file that also misses is refused", matching.ReplacementGate{Current: domain.GradeB, CatalogLength: music.KnownTrackLength(285), StoredLength: music.KnownTrackLength(231)}, domain.GradeB, 231, matching.ErrNotAnUpgrade},
		{"a lower grade is refused", matching.ReplacementGate{Current: domain.GradeA, CatalogLength: music.KnownTrackLength(285), StoredLength: music.KnownTrackLength(231)}, domain.GradeB, 285, matching.ErrNotAnUpgrade},
		{"an unknown catalog length is refused", matching.ReplacementGate{Current: domain.GradeB, StoredLength: music.KnownTrackLength(231)}, domain.GradeB, 285, matching.ErrNotAnUpgrade},
		{"an unknown stored length is refused", matching.ReplacementGate{Current: domain.GradeB, CatalogLength: music.KnownTrackLength(285)}, domain.GradeB, 285, matching.ErrNotAnUpgrade},
		{"an unknown fetched length is refused", matching.ReplacementGate{Current: domain.GradeB, CatalogLength: music.KnownTrackLength(285), StoredLength: music.KnownTrackLength(231)}, domain.GradeB, 0, matching.ErrNotAnUpgrade},
		{"a zero catalog length is refused even beside a tiny fetched length", matching.ReplacementGate{Current: domain.GradeB, StoredLength: music.KnownTrackLength(231)}, domain.GradeB, 3, matching.ErrNotAnUpgrade},
		{"a zero fetched length is refused even beside a tiny catalog length", matching.ReplacementGate{Current: domain.GradeB, CatalogLength: music.KnownTrackLength(4), StoredLength: music.KnownTrackLength(231)}, domain.GradeB, 0, matching.ErrNotAnUpgrade},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.gate.AdmitFetched(tc.grade, fmt140, music.KnownTrackLength(tc.seconds))
			if !errors.Is(err, tc.wantErr) || (tc.wantErr == nil && err != nil) {
				t.Errorf("AdmitFetched = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestGate_RefetchesCurrentSource(t *testing.T) {
	muxed := domain.SourceFormat{ID: "18", Kbps: 96}
	if !(matching.ReplacementGate{Current: domain.GradeA, Stored: muxed, FloorKbps: 112}).RefetchesCurrentSource() {
		t.Error("a muxed file must be refetched from its own source")
	}
	if (matching.ReplacementGate{Current: domain.GradeA, Stored: domain.SourceFormat{ID: "140", Kbps: 130}, FloorKbps: 112}).RefetchesCurrentSource() {
		t.Error("an audio-only file above the floor must not be refetched")
	}
	if (matching.ReplacementGate{Current: domain.GradeA, Stored: muxed}).RefetchesCurrentSource() {
		t.Error("a zero floor switches the rescue off")
	}
}

func TestGate_AdmitFetchedByCatalogLengthAtTheToleranceEdges(t *testing.T) {
	fmt140 := domain.SourceFormat{ID: "140", Kbps: 130}
	cases := []struct {
		name    string
		gate    matching.ReplacementGate
		seconds float64
		wantErr error
	}{
		{"a fetched file exactly 12 s long fits and is admitted", matching.ReplacementGate{Current: domain.GradeB, CatalogLength: music.KnownTrackLength(400), StoredLength: music.KnownTrackLength(300)}, 412, nil},
		{"a fetched file exactly 12 s short fits and is admitted", matching.ReplacementGate{Current: domain.GradeB, CatalogLength: music.KnownTrackLength(400), StoredLength: music.KnownTrackLength(300)}, 388, nil},
		{"a fetched file just over 12 s long misses and is refused", matching.ReplacementGate{Current: domain.GradeB, CatalogLength: music.KnownTrackLength(400), StoredLength: music.KnownTrackLength(300)}, 412.1, matching.ErrNotAnUpgrade},
		{"a fetched file just over 12 s short misses and is refused", matching.ReplacementGate{Current: domain.GradeB, CatalogLength: music.KnownTrackLength(400), StoredLength: music.KnownTrackLength(300)}, 387.9, matching.ErrNotAnUpgrade},
		{"a stored file exactly 12 s long fits and keeps the tie", matching.ReplacementGate{Current: domain.GradeB, CatalogLength: music.KnownTrackLength(400), StoredLength: music.KnownTrackLength(412)}, 400, matching.ErrNotAnUpgrade},
		{"a stored file exactly 12 s short fits and keeps the tie", matching.ReplacementGate{Current: domain.GradeB, CatalogLength: music.KnownTrackLength(400), StoredLength: music.KnownTrackLength(388)}, 400, matching.ErrNotAnUpgrade},
		{"a stored file just over 12 s long misses and is replaced", matching.ReplacementGate{Current: domain.GradeB, CatalogLength: music.KnownTrackLength(400), StoredLength: music.KnownTrackLength(412.1)}, 400, nil},
		{"a stored file just over 12 s short misses and is replaced", matching.ReplacementGate{Current: domain.GradeB, CatalogLength: music.KnownTrackLength(400), StoredLength: music.KnownTrackLength(387.9)}, 400, nil},
		{"at a short catalog the 5 s floor applies to the fetched file", matching.ReplacementGate{Current: domain.GradeB, CatalogLength: music.KnownTrackLength(100), StoredLength: music.KnownTrackLength(80)}, 105, nil},
		{"at a short catalog just past the 5 s floor the fetched file misses", matching.ReplacementGate{Current: domain.GradeB, CatalogLength: music.KnownTrackLength(100), StoredLength: music.KnownTrackLength(80)}, 105.1, matching.ErrNotAnUpgrade},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.gate.AdmitFetched(domain.GradeB, fmt140, music.KnownTrackLength(tc.seconds))
			if !errors.Is(err, tc.wantErr) || (tc.wantErr == nil && err != nil) {
				t.Errorf("AdmitFetched = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestGate_AdmitFetchedReplacesAStoredFileLongerThanTheCatalog(t *testing.T) {
	fmt140 := domain.SourceFormat{ID: "140", Kbps: 130}
	gate := matching.ReplacementGate{Current: domain.GradeB, CatalogLength: music.KnownTrackLength(195), StoredLength: music.KnownTrackLength(292)}
	if err := gate.AdmitFetched(domain.GradeB, fmt140, music.KnownTrackLength(195)); err != nil {
		t.Errorf("fitting fetched file: AdmitFetched = %v, want nil", err)
	}
	if err := gate.AdmitFetched(domain.GradeB, fmt140, music.KnownTrackLength(292)); !errors.Is(err, matching.ErrNotAnUpgrade) {
		t.Errorf("fetched file as long as the stored one: AdmitFetched = %v, want ErrNotAnUpgrade", err)
	}
}

func TestGate_AdmitFetchedRefusesAFetchedFileLongerThanTheCatalog(t *testing.T) {
	fmt140 := domain.SourceFormat{ID: "140", Kbps: 130}
	gate := matching.ReplacementGate{Current: domain.GradeB, CatalogLength: music.KnownTrackLength(285), StoredLength: music.KnownTrackLength(231)}
	if err := gate.AdmitFetched(domain.GradeB, fmt140, music.KnownTrackLength(340)); !errors.Is(err, matching.ErrNotAnUpgrade) {
		t.Errorf("AdmitFetched = %v, want ErrNotAnUpgrade", err)
	}
}

func TestGate_AdmitFetchedStillTakesAHigherGradeWhateverTheLength(t *testing.T) {
	fmt140 := domain.SourceFormat{ID: "140", Kbps: 130}
	gate := matching.ReplacementGate{Current: domain.GradeB, CatalogLength: music.KnownTrackLength(285), StoredLength: music.KnownTrackLength(284)}
	if err := gate.AdmitFetched(domain.GradeA, fmt140, music.KnownTrackLength(120)); err != nil {
		t.Errorf("AdmitFetched = %v, want nil", err)
	}
}

func TestGate_AdmitFetchedLengthRescueAlongsideTheLowBitrateRescue(t *testing.T) {
	const floor = 112
	muxed := domain.SourceFormat{ID: "18", Kbps: 96}
	audioOnly := domain.SourceFormat{ID: "140", Kbps: 130}
	cases := []struct {
		name    string
		gate    matching.ReplacementGate
		fetched domain.SourceFormat
		seconds float64
		wantErr error
	}{
		{"a muxed stored edit takes a same-grade muxed file that fits the catalog", matching.ReplacementGate{Current: domain.GradeA, Stored: muxed, FloorKbps: floor, CatalogLength: music.KnownTrackLength(285), StoredLength: music.KnownTrackLength(231)}, muxed, 285, nil},
		{"a muxed stored file still takes a better stream that misses the catalog", matching.ReplacementGate{Current: domain.GradeA, Stored: muxed, FloorKbps: floor, CatalogLength: music.KnownTrackLength(285), StoredLength: music.KnownTrackLength(284)}, audioOnly, 231, nil},
		{"a muxed fitting stored file refuses a same-grade muxed file", matching.ReplacementGate{Current: domain.GradeA, Stored: muxed, FloorKbps: floor, CatalogLength: music.KnownTrackLength(285), StoredLength: music.KnownTrackLength(284)}, muxed, 285, matching.ErrNotAnUpgrade},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.gate.AdmitFetched(domain.GradeA, tc.fetched, music.KnownTrackLength(tc.seconds))
			if !errors.Is(err, tc.wantErr) || (tc.wantErr == nil && err != nil) {
				t.Errorf("AdmitFetched = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestGate_AdmitFetchedLengthRescueIgnoresNegativeAndNaNLengths(t *testing.T) {
	fmt140 := domain.SourceFormat{ID: "140", Kbps: 130}
	zero := 0.0
	nan := zero / zero
	cases := []struct {
		name    string
		gate    matching.ReplacementGate
		seconds float64
	}{
		{"a negative catalog length", matching.ReplacementGate{Current: domain.GradeB, CatalogLength: music.KnownTrackLength(-285), StoredLength: music.KnownTrackLength(231)}, -285},
		{"a negative stored length", matching.ReplacementGate{Current: domain.GradeB, CatalogLength: music.KnownTrackLength(285), StoredLength: music.KnownTrackLength(-231)}, 285},
		{"a negative fetched length", matching.ReplacementGate{Current: domain.GradeB, CatalogLength: music.KnownTrackLength(285), StoredLength: music.KnownTrackLength(231)}, -285},
		{"a NaN catalog length", matching.ReplacementGate{Current: domain.GradeB, CatalogLength: music.KnownTrackLength(nan), StoredLength: music.KnownTrackLength(231)}, 285},
		{"a NaN stored length", matching.ReplacementGate{Current: domain.GradeB, CatalogLength: music.KnownTrackLength(285), StoredLength: music.KnownTrackLength(nan)}, 285},
		{"a NaN fetched length", matching.ReplacementGate{Current: domain.GradeB, CatalogLength: music.KnownTrackLength(285), StoredLength: music.KnownTrackLength(231)}, nan},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.gate.AdmitFetched(domain.GradeB, fmt140, music.KnownTrackLength(tc.seconds)); !errors.Is(err, matching.ErrNotAnUpgrade) {
				t.Errorf("AdmitFetched = %v, want ErrNotAnUpgrade", err)
			}
		})
	}
}

func TestGate_AdmitFetchedLengthRescueNeedsAKnownCurrentGrade(t *testing.T) {
	fmt140 := domain.SourceFormat{ID: "140", Kbps: 130}
	odd := domain.Grade("Z")
	gate := matching.ReplacementGate{Current: odd, CatalogLength: music.KnownTrackLength(285), StoredLength: music.KnownTrackLength(231)}
	if err := gate.AdmitFetched(odd, fmt140, music.KnownTrackLength(285)); err == nil {
		t.Error("AdmitFetched = nil, want an unknown grade kept out of the length rescue")
	}
}
