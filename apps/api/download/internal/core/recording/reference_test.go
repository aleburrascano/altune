package recording_test

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/core/recording"
	"altune/api/shared/music"
	"slices"
	"testing"
)

const drinkingISRC core.ISRC = "CAA509814003"

func drinkingSearched(seconds float64) core.ResolvedRecording {
	return core.ResolvedRecording{ISRC: drinkingISRC, MBID: "remix-mbid", Duration: music.KnownTrackLength(seconds)}
}

func registered(pairs ...core.ISRCRecording) []core.ISRCRecording {
	return pairs
}

func rec(mbid core.MBID, seconds float64) core.ISRCRecording {
	return core.ISRCRecording{MBID: mbid, Duration: music.KnownTrackLength(seconds)}
}

func anchorDrinking(searchSeconds, catalogSeconds float64, recordings []core.ISRCRecording) recording.Anchoring {
	return recording.Anchor(recording.ISRCFacts{
		Searched:      drinkingSearched(searchSeconds),
		CatalogLength: music.KnownTrackLength(catalogSeconds),
		ISRC:          drinkingISRC,
		Registered:    recordings,
	})
}

func withoutISRC(searchSeconds, catalogSeconds float64) recording.Anchoring {
	return recording.Anchor(recording.ISRCFacts{
		Searched:      drinkingSearched(searchSeconds),
		CatalogLength: music.KnownTrackLength(catalogSeconds),
	})
}

func TestAnchor_ISRCRecordingReplacesMismatchedSearchMBID(t *testing.T) {
	got := anchorDrinking(236, 0, registered(rec("single-edit", 220), rec("album-version", 237)))

	if got.Identity.MBID != "album-version" || got.Identity.Duration != music.KnownTrackLength(237) {
		t.Errorf("identity = %+v, want the ISRC recording nearest the search length and its 237", got.Identity)
	}
	if got.Outcome != recording.AnchorAdopted {
		t.Errorf("outcome = %v, want AnchorAdopted", got.Outcome)
	}
}

func TestAnchor_AnISRCWithNoRecordingsSaysSo(t *testing.T) {
	got := anchorDrinking(236, 0, nil)

	if got.Outcome != recording.AnchorNoRecordings || got.Identity.MBID != "remix-mbid" {
		t.Errorf("anchoring = %+v, want AnchorNoRecordings with the search identity kept", got)
	}
}

func TestAnchor_SearchMBIDKeptWhenISRCAgrees(t *testing.T) {
	got := anchorDrinking(236, 0, registered(rec("other", 236), rec("remix-mbid", 300)))

	if got.Identity.MBID != "remix-mbid" || got.Identity.Duration != music.KnownTrackLength(236) {
		t.Errorf("identity = %+v, want the search's MBID and length untouched", got.Identity)
	}
	if got.Outcome != recording.AnchorConfirmed {
		t.Errorf("outcome = %v, want AnchorConfirmed", got.Outcome)
	}
}

func TestAnchor_TheISRCRecordingNearestTheSearchLengthWins(t *testing.T) {
	cases := []struct {
		name         string
		searchLength float64
		recordings   []core.ISRCRecording
		wantMBID     core.MBID
		wantDuration float64
		wantOutcome  recording.AnchorOutcome
	}{
		{
			name:        "no search length and several recordings keeps the search identity",
			recordings:  registered(rec("a", 236), rec("b", 237)),
			wantMBID:    "remix-mbid",
			wantOutcome: recording.AnchorAmbiguous,
		},
		{
			name:         "no search length and one recording adopts it",
			recordings:   registered(rec("only", 237)),
			wantMBID:     "only",
			wantDuration: 237,
			wantOutcome:  recording.AnchorAdopted,
		},
		{
			name:         "an exact tie keeps the first recording MusicBrainz lists",
			searchLength: 236,
			recordings:   registered(rec("first", 235), rec("second", 237)),
			wantMBID:     "first",
			wantDuration: 235,
			wantOutcome:  recording.AnchorAdopted,
		},
		{
			name:         "recordings without a length are never the nearest",
			searchLength: 236,
			recordings:   registered(core.ISRCRecording{MBID: "unknown"}, rec("far", 300)),
			wantMBID:     "far",
			wantDuration: 300,
			wantOutcome:  recording.AnchorAdopted,
		},
		{
			name:         "several recordings none with a length keeps the search identity",
			searchLength: 236,
			recordings:   registered(core.ISRCRecording{MBID: "x"}, core.ISRCRecording{MBID: "y"}),
			wantMBID:     "remix-mbid",
			wantDuration: 236,
			wantOutcome:  recording.AnchorAmbiguous,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := anchorDrinking(tc.searchLength, 0, tc.recordings)

			if got.Identity.MBID != tc.wantMBID || got.Identity.Duration != music.KnownTrackLength(tc.wantDuration) {
				t.Errorf("identity = {MBID:%q Duration:%v}, want {MBID:%q Duration:%v}",
					got.Identity.MBID, got.Identity.Duration, tc.wantMBID, tc.wantDuration)
			}
			if got.Outcome != tc.wantOutcome {
				t.Errorf("outcome = %v, want %v", got.Outcome, tc.wantOutcome)
			}
		})
	}
}

func TestAnchor_ISRCAnchorPicksTheRecordingNearestTheCatalogLength(t *testing.T) {
	got := anchorDrinking(167, 139, registered(rec("long", 167), rec("catalog", 139)))

	if got.Identity.MBID != "catalog" {
		t.Errorf("MBID = %q, want the recording nearest the catalog length", got.Identity.MBID)
	}
}

func TestAnchor_ASearchThatFoundNothingTakesTheLoneISRCRecordingAndTheISRC(t *testing.T) {
	got := recording.Anchor(recording.ISRCFacts{ISRC: drinkingISRC, Registered: registered(rec("album-version", 237))})

	want := core.ResolvedRecording{ISRC: drinkingISRC, MBID: "album-version", Duration: music.KnownTrackLength(237), MBIDs: []core.MBID{"album-version"}}
	if got.Identity.MBID != want.MBID || got.Identity.ISRC != want.ISRC || got.Identity.Duration != want.Duration || !slices.Equal(got.Identity.MBIDs, want.MBIDs) {
		t.Errorf("identity = %+v, want %+v", got.Identity, want)
	}
	if got.Identity.ReferenceDoubted {
		t.Error("ReferenceDoubted = true, want false: there was no search MBID to doubt")
	}
}

func TestAnchor_NoISRCRecordingsAndNoSearchMBIDYieldsNoReference(t *testing.T) {
	got := recording.Anchor(recording.ISRCFacts{ISRC: drinkingISRC})

	if len(got.Identity.MBIDs) != 0 || got.Outcome != recording.AnchorNoRecordings {
		t.Errorf("MBIDs = %v outcome %v, want none and AnchorNoRecordings", got.Identity.MBIDs, got.Outcome)
	}
}

func TestAnchor_ISRCReferenceSetKeepsAllRegisteredRecordingsWhenSearchMBIDAgrees(t *testing.T) {
	got := anchorDrinking(236, 0, registered(rec("other", 236), rec("remix-mbid", 236), rec("third", 236)))

	assertMBIDs(t, got.Identity.MBIDs, "remix-mbid", "other", "third")
	if got.Identity.ReferenceDoubted {
		t.Error("ReferenceDoubted = true, want false: the search MBID is registered to the ISRC")
	}
}

func TestAnchor_ISRCReferenceSetKeepsEveryRegisteredRecording(t *testing.T) {
	got := anchorDrinking(236, 0, registered(
		rec("b", 236), rec("c", 236), rec("d", 236), rec("e", 236), rec("f", 236), rec("remix-mbid", 236), rec("g", 236),
	))

	assertMBIDs(t, got.Identity.MBIDs, "remix-mbid", "b", "c", "d", "e", "f", "g")
}

func TestAnchor_SoleISRCRecordingMismatchDoubtsTheReference(t *testing.T) {
	got := anchorDrinking(236, 0, registered(rec("5d6efd30", 235)))

	if got.Identity.MBID != "5d6efd30" {
		t.Errorf("MBID = %q, want the sole ISRC recording", got.Identity.MBID)
	}
	assertMBIDs(t, got.Identity.MBIDs, "5d6efd30")
	if !got.Identity.ReferenceDoubted {
		t.Error("ReferenceDoubted = false, want true: the search MBID was not registered to the ISRC")
	}
}

func TestAnchor_AnchoredReferenceSetListsAnchorFirstAndDropsTheSearchMBID(t *testing.T) {
	got := anchorDrinking(236, 0, registered(rec("single-edit", 220), rec("album-version", 237)))

	assertMBIDs(t, got.Identity.MBIDs, "album-version", "single-edit")
	if !got.Identity.ReferenceDoubted {
		t.Error("ReferenceDoubted = false, want true: the search MBID was not registered to the ISRC")
	}
}

func TestAnchor_AmbiguousAnchorStillDoubtsTheUnregisteredSearchMBID(t *testing.T) {
	got := anchorDrinking(0, 0, registered(rec("a", 236), rec("b", 237)))

	assertMBIDs(t, got.Identity.MBIDs, "remix-mbid", "a", "b")
	if !got.Identity.ReferenceDoubted {
		t.Error("ReferenceDoubted = false, want true: remix-mbid is not registered to the ISRC")
	}
}

func TestAnchor_ReferenceSetListsARepeatedISRCRecordingOnce(t *testing.T) {
	got := anchorDrinking(236, 0, registered(rec("other", 236), rec("remix-mbid", 236), rec("other", 236), rec("remix-mbid", 236)))

	assertMBIDs(t, got.Identity.MBIDs, "remix-mbid", "other")
}

func TestAnchor_ISRCRecordingWithoutAnMBIDIsNotAReference(t *testing.T) {
	got := anchorDrinking(236, 0, registered(rec("", 236), rec("remix-mbid", 236), rec("other", 236)))

	assertMBIDs(t, got.Identity.MBIDs, "remix-mbid", "other")
}

func TestAnchor_SearchDurationDisagreementDoubtsTheReferenceWithNoISRC(t *testing.T) {
	got := withoutISRC(236, 300)

	if got.Identity.MBID != "remix-mbid" {
		t.Errorf("MBID = %q, want the search MBID kept as-is", got.Identity.MBID)
	}
	if !got.Identity.ReferenceDoubted {
		t.Error("ReferenceDoubted = false, want true: 236s search result vs a 300s track disagrees by more than max(5s, 3%)")
	}
}

func TestAnchor_ReferenceIsDoubtedOnlyPastTheLengthTolerance(t *testing.T) {
	cases := []struct {
		name     string
		catalog  float64
		searched float64
		doubted  bool
	}{
		{"an unknown catalog length never disagrees", 0, 236, false},
		{"an unknown searched length never disagrees", 236, 0, false},
		{"within tolerance of a 238s track", 238, 236, false},
		{"exactly at the floor tolerance is not a disagreement", 100, 105, false},
		{"exactly five seconds off is not a disagreement", 105, 100, false},
		{"one second past the floor tolerance disagrees", 100, 106, true},
		{"within three percent of a long track", 612, 600, false},
		{"exactly at the percentage tolerance is not a disagreement", 1000, 970, false},
		{"one second past the percentage tolerance disagrees", 1000, 969, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := withoutISRC(tc.searched, tc.catalog)

			if got.Identity.MBID != "remix-mbid" {
				t.Fatalf("identity %+v; want the searched recording", got.Identity)
			}
			if got.Identity.ReferenceDoubted != tc.doubted {
				t.Errorf("ReferenceDoubted = %v for a %vs catalog length and a %vs searched one, want %v", got.Identity.ReferenceDoubted, tc.catalog, tc.searched, tc.doubted)
			}
		})
	}
}

func TestAnchor_UnknownTrackLengthNeverDoubtsTheReference(t *testing.T) {
	got := withoutISRC(236, 0)

	if got.Identity.ReferenceDoubted {
		t.Error("ReferenceDoubted = true, want false: a track with no length cannot disagree")
	}
	assertMBIDs(t, got.Identity.MBIDs, "remix-mbid")
}

func TestAnchor_ACatalogLengthConflictIsNamedOnlyWhenTheISRCRegistersTheReference(t *testing.T) {
	cases := []struct {
		name       string
		searched   float64
		catalog    float64
		recordings []core.ISRCRecording
		conflict   bool
		doubted    bool
	}{
		{"registered alone, 197s against 300s", 197, 300, registered(rec("remix-mbid", 197)), true, false},
		{"registered alone, 100s against 106s", 100, 106, registered(rec("remix-mbid", 100)), true, false},
		{"registered among several", 197, 300, registered(rec("other-mbid", 300), rec("remix-mbid", 197), rec("third-mbid", 250)), true, false},
		{"registered, lengths agree", 236, 237, registered(rec("remix-mbid", 236)), false, false},
		{"registered, exactly five seconds off", 197, 202, registered(rec("remix-mbid", 197)), false, false},
		{"registered, unknown catalog length", 197, 0, registered(rec("remix-mbid", 197)), false, false},
		{"registered, unknown reference length", 0, 300, registered(core.ISRCRecording{MBID: "remix-mbid"}), false, false},
		{"other recordings only", 197, 300, registered(rec("other-mbid", 300)), false, true},
		{"no registered recordings", 197, 300, nil, false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := anchorDrinking(tc.searched, tc.catalog, tc.recordings)

			if got.CatalogLengthConflict != tc.conflict {
				t.Errorf("CatalogLengthConflict = %v, want %v", got.CatalogLengthConflict, tc.conflict)
			}
			if got.Identity.ReferenceDoubted != tc.doubted {
				t.Errorf("ReferenceDoubted = %v, want %v", got.Identity.ReferenceDoubted, tc.doubted)
			}
		})
	}
}

func TestAnchor_ARegisteredReferenceKeepsItsOwnLengthOverTheCatalogs(t *testing.T) {
	got := anchorDrinking(197, 300, registered(rec("other-mbid", 300), rec("remix-mbid", 197), rec("third-mbid", 250)))

	if got.Identity.MBID != "remix-mbid" || got.Identity.Duration != music.KnownTrackLength(197) {
		t.Errorf("identity = %q/%vs, want remix-mbid/197s kept, not the 300s recording nearest the catalog length", got.Identity.MBID, got.Identity.Duration)
	}
}

func TestPinned_ClaimsTheISRCOnlyWhenThePinHasExactlyOne(t *testing.T) {
	const pin core.MBID = "2b2af12b-48f1-444e-8591-cacb9f88f02a"
	cases := []struct {
		name  string
		isrcs []core.ISRC
		want  core.ISRC
	}{
		{"no ISRC", nil, ""},
		{"one ISRC", []core.ISRC{"GBAAA8000001"}, "GBAAA8000001"},
		{"several ISRCs", []core.ISRC{"GBAAA8000001", "GBAAA8000002"}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := recording.Pinned(pin, core.RecordingFacts{MBID: pin, ISRCs: tc.isrcs, Duration: music.KnownTrackLength(157.306)})

			if got.ISRC != tc.want || got.MBID != pin || !slices.Equal(got.MBIDs, []core.MBID{pin}) {
				t.Errorf("identity %+v, want the pin alone with ISRC %q", got, tc.want)
			}
			if got.Duration != music.KnownTrackLength(157.306) || got.ReferenceDoubted {
				t.Errorf("duration %v doubted %v, want the pinned length and a trusted reference", got.Duration, got.ReferenceDoubted)
			}
		})
	}
}

func TestReferenceSet_ListsTheReferenceFirstThenEachOtherRecordingOnce(t *testing.T) {
	got := recording.ReferenceSet("pin", registered(rec("sibling", 157), rec("pin", 157), rec("", 157), rec("sibling", 157)))

	assertMBIDs(t, got, "pin", "sibling")
}

func assertMBIDs(t *testing.T, got []core.MBID, want ...core.MBID) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Fatalf("MBIDs = %v, want %v", got, want)
	}
}
