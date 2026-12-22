package evidence_test

import (
	"altune/api/download/internal/adapters/evidence"
	"altune/api/download/internal/core"
	"encoding/json"
	"math"
	"reflect"
	"testing"
	"time"
)

func TestRead_EvidenceThatIsNoAcquisitionRecordIsUnreadableAndReadsAsNothing(t *testing.T) {
	cases := map[string]string{
		"truncated JSON":           `{"verdict":`,
		"an array":                 `[]`,
		"a grade that is a number": `{"grade":5,"verdict":"hard"}`,
	}
	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			got := evidence.Read([]byte(raw))
			if got.Unreadable == nil || !reflect.DeepEqual(got.Acquisition, core.AcquisitionEvidence{}) {
				t.Errorf("Read(%s) = %+v, want it unreadable with no evidence", raw, got)
			}
		})
	}
}

func TestWrite_RefusesAScoreThatIsNotANumber(t *testing.T) {
	if raw, err := evidence.Write(core.AcquisitionEvidence{FingerprintScore: math.NaN()}); err == nil {
		t.Errorf("Write = %s, nil, want an error", raw)
	}
}

func TestReadUpgradeProgress_ReadsEveryKeyTheUpgradeStoreWrites(t *testing.T) {
	stored := `{"upgrade_tries": 2, "upgrade_tried_at": "2026-12-02T08:15:30.123456+00:00", "upgrade_last_outcome": "kept_current", "best_available_generation": 3, "best_available_reason": "nothing better", "best_available_at": "2026-12-03T00:00:00+00:00", "in_place_generation": 3, "in_place_at": "2026-12-01T09:00:00.123456+00:00", "in_place_basis": "acoustid", "in_place_bit_error_rate": 0.06, "in_place_failures": 1}`

	got, err := evidence.ReadUpgradeProgress([]byte(stored))

	want := core.UpgradeProgress{
		TriedAt: time.Date(2026, 12, 2, 8, 15, 30, 123_456_000, time.UTC), Tries: 2, LastOutcome: "kept_current",
		BestAvailableGeneration: 3, BestAvailableReason: "nothing better", BestAvailableAt: time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC),
		InPlaceGeneration: 3, InPlaceAt: time.Date(2026, 12, 1, 9, 0, 0, 123_456_000, time.UTC), InPlaceBasis: "acoustid",
		InPlaceBitErrorRate: 0.06, InPlaceFailures: 1,
	}
	if err != nil || !sameProgress(got, want) {
		t.Errorf("ReadUpgradeProgress = %+v, %v, want %+v", got, err, want)
	}
}

func sameProgress(got, want core.UpgradeProgress) bool {
	times := [][2]time.Time{{got.TriedAt, want.TriedAt}, {got.BestAvailableAt, want.BestAvailableAt}, {got.InPlaceAt, want.InPlaceAt}}
	for _, pair := range times {
		if !pair[0].Equal(pair[1]) {
			return false
		}
	}
	got.TriedAt, got.BestAvailableAt, got.InPlaceAt = want.TriedAt, want.BestAvailableAt, want.InPlaceAt
	return got == want
}

func TestReadUpgradeProgress_RefusesCorruptProgressInsteadOfCallingItNeverTried(t *testing.T) {
	cases := map[string]string{
		"not an object":         `[]`,
		"not JSON":              `{"upgrade_tried_at":`,
		"tries is not a number": `{"upgrade_tried_at": "2026-01-10T12:00:00Z", "upgrade_tries": "two"}`,
		"outcome is not text":   `{"upgrade_tried_at": "2026-01-10T12:00:00Z", "upgrade_last_outcome": 7}`,
	}
	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			if progress, err := evidence.ReadUpgradeProgress([]byte(raw)); err == nil {
				t.Errorf("ReadUpgradeProgress(%s) = %+v, nil, want an error", raw, progress)
			}
		})
	}
}

const (
	currentTrack           = `{"verdict":"hard","acoustid_score":0.93,"duration_delta_seconds":1.5,"channel":"Artist - Topic","qualifiers":["live"],"resolved":true,"source_title":"Song","isrc_source":"catalog","source_kind":"art_track","pipeline_generation":3,"grade":"A","source_format_id":"251","source_kbps":128,"completed_at":"2026-12-01T10:00:00.5Z"}`
	currentTrackAsPostgres = `{"grade": "A", "channel": "Artist - Topic", "verdict": "hard", "resolved": true, "qualifiers": ["live"], "isrc_source": "catalog", "source_kbps": 128, "source_kind": "art_track", "completed_at": "2026-12-01T10:00:00.5Z", "source_title": "Song", "acoustid_score": 0.93, "source_format_id": "251", "pipeline_generation": 3, "duration_delta_seconds": 1.5}`
	zeroTrack              = `{"verdict":"","acoustid_score":0,"duration_delta_seconds":null,"channel":"","qualifiers":null,"resolved":false,"source_title":"","isrc_source":"","source_kind":"","pipeline_generation":0,"grade":""}`
	oldTrack               = `{"grade": "B", "channel": "Some Channel", "verdict": "soft", "resolved": true, "qualifiers": null, "in_place_at": "2026-11-01T09:00:00.123456+00:00", "source_kind": "official_video", "backfill_run": "2026-10-backfill", "isrc_set_hit": true, "source_title": "Song (Official Video)", "upgrade_tries": 2, "acoustid_score": 0.81, "in_place_basis": "acoustid", "upgrade_tried_at": "2026-11-02T08:15:30.123456+00:00", "best_available_at": "2026-11-03T00:00:00+00:00", "in_place_generation": 1, "pipeline_generation": 2, "best_available_reason": "no source graded above B", "duration_delta_seconds": -0.4, "in_place_bit_error_rate": 0.06, "best_available_generation": 2}`
	oldTrackRewritten      = `{"verdict":"soft","acoustid_score":0.81,"duration_delta_seconds":-0.4,"channel":"Some Channel","qualifiers":null,"resolved":true,"source_title":"Song (Official Video)","isrc_source":"","source_kind":"official_video","pipeline_generation":2,"grade":"B"}`
	libraryVerdictTrack    = `{"grade": "A", "verdict": "preview", "acoustid_score": 0.97, "user_upload_mismatch": true}`
	libraryVerdictRewrite  = `{"verdict":"preview","acoustid_score":0.97,"duration_delta_seconds":null,"channel":"","qualifiers":null,"resolved":false,"source_title":"","isrc_source":"","source_kind":"","pipeline_generation":0,"grade":"A"}`
	fewKeysTrack           = `{"grade": "C", "source_kind": "fan_upload", "pipeline_generation": 1}`
	fewKeysRewritten       = `{"verdict":"","acoustid_score":0,"duration_delta_seconds":null,"channel":"","qualifiers":null,"resolved":false,"source_title":"","isrc_source":"","source_kind":"fan_upload","pipeline_generation":1,"grade":"C"}`
	nullDeltaTrack         = `{"grade": "F", "channel": "x", "verdict": "other_version", "resolved": false, "qualifiers": null, "source_kind": "fan_upload", "source_title": "t", "acoustid_score": 0, "pipeline_generation": 2, "duration_delta_seconds": null}`
	nullDeltaRewritten     = `{"verdict":"other_version","acoustid_score":0,"duration_delta_seconds":null,"channel":"x","qualifiers":null,"resolved":false,"source_title":"t","isrc_source":"","source_kind":"fan_upload","pipeline_generation":2,"grade":"F"}`

	inPlaceState       = `{"in_place_at": "2026-12-01T09:00:00.123456+00:00", "in_place_basis": "acoustid", "in_place_generation": 3, "in_place_bit_error_rate": 0.06}`
	triedState         = `{"upgrade_tries": 2, "upgrade_tried_at": "2026-12-02T08:15:30.123456+00:00", "upgrade_last_outcome": "no_better_source"}`
	bestAvailableState = `{"upgrade_tries": 0, "best_available_at": "2026-12-03T00:00:00+00:00", "best_available_reason": "no source graded above D after 3 tries", "best_available_generation": 3}`
	failingState       = `{"upgrade_tried_at": "2026-12-04T00:00:00+00:00", "in_place_failures": 2}`
)

type storedRead struct {
	acquisition core.AcquisitionEvidence
	unreadable  bool
	inPlace     core.InPlaceEvidence
	history     core.UpgradeHistory
}

func currentAcquisition() core.AcquisitionEvidence {
	delta := 1.5
	return core.AcquisitionEvidence{
		Verdict: "hard", FingerprintScore: 0.93, DurationDeltaSeconds: &delta, Channel: "Artist - Topic", Qualifiers: []string{"live"},
		Resolved: true, SourceTitle: "Song", ISRCSource: core.ProofCatalog, SourceKind: core.OfficialAudio, PipelineGeneration: 3,
		Grade: core.GradeA, SourceFormatID: "251", SourceKbps: 128, CompletedAt: time.Date(2026, 12, 1, 10, 0, 0, 500_000_000, time.UTC),
	}
}

func oldAcquisition() core.AcquisitionEvidence {
	delta := -0.4
	return core.AcquisitionEvidence{
		Verdict: "soft", FingerprintScore: 0.81, DurationDeltaSeconds: &delta, Channel: "Some Channel", Resolved: true,
		SourceTitle: "Song (Official Video)", SourceKind: core.OfficialVideo, PipelineGeneration: 2, Grade: core.GradeB,
	}
}

func TestStoredShapes_EveryShapeFoundInProductionReadsAsBefore(t *testing.T) {
	current := currentAcquisition()
	currentInPlace := core.InPlaceEvidence{Grade: core.GradeA, SourceKind: core.OfficialAudio, SourceFormatID: "251", SourceKbps: 128}
	old := oldAcquisition()
	oldInPlace := core.InPlaceEvidence{Grade: core.GradeB, SourceKind: core.OfficialVideo}
	nothing := core.InPlaceEvidence{Grade: core.Ungraded}
	cases := []struct {
		name         string
		track, state string
		want         storedRead
	}{
		{"current shape, no upgrade state", currentTrack, "", storedRead{acquisition: current, inPlace: currentInPlace}},
		{"current shape as Postgres prints it, checked in place", currentTrackAsPostgres, inPlaceState, storedRead{acquisition: current, inPlace: withGeneration(currentInPlace, 3)}},
		{"every key at its zero value, state reset", zeroTrack, "{}", storedRead{inPlace: nothing}},
		{"old upgrade and unknown keys on the track are ignored without a state row", oldTrack, "", storedRead{acquisition: old, inPlace: oldInPlace}},
		{"old upgrade keys on the track give way to the tried state", oldTrack, triedState, storedRead{acquisition: old, inPlace: oldInPlace, history: core.UpgradeHistory{Tries: 2, Tried: true, LastOutcome: "no_better_source"}}},
		{"old upgrade keys on the track give way to the in-place state", oldTrack, inPlaceState, storedRead{acquisition: old, inPlace: withGeneration(oldInPlace, 3)}},
		{"only the keys the library's verdict writes, best available", libraryVerdictTrack, bestAvailableState, storedRead{acquisition: core.AcquisitionEvidence{Verdict: "preview", FingerprintScore: 0.97, Grade: core.GradeA}, inPlace: core.InPlaceEvidence{Grade: core.GradeA}}},
		{"an older row missing most keys, in-place failures", fewKeysTrack, failingState, storedRead{acquisition: core.AcquisitionEvidence{SourceKind: core.FanUpload, PipelineGeneration: 1, Grade: core.GradeC}, inPlace: core.InPlaceEvidence{Grade: core.GradeC, SourceKind: core.FanUpload}, history: core.UpgradeHistory{Tried: true}}},
		{"a null length gap and null qualifiers", nullDeltaTrack, "", storedRead{acquisition: core.AcquisitionEvidence{Verdict: "other_version", Channel: "x", SourceTitle: "t", SourceKind: core.FanUpload, PipelineGeneration: 2, Grade: core.GradeF}, inPlace: core.InPlaceEvidence{Grade: core.GradeF, SourceKind: core.FanUpload}}},
		{"no track evidence and no state", "", "", storedRead{inPlace: nothing}},
		{"no track evidence but an in-place state", "", inPlaceState, storedRead{inPlace: withGeneration(nothing, 3)}},
		{"an empty object and a reset state", "{}", "{}", storedRead{inPlace: nothing}},
		{"a JSON null and a tried state", "null", triedState, storedRead{inPlace: nothing, history: core.UpgradeHistory{Tries: 2, Tried: true, LastOutcome: "no_better_source"}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := readStored(t, tc.track, tc.state); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("read\n got %+v\nwant %+v", got, tc.want)
			}
		})
	}
}

func withGeneration(e core.InPlaceEvidence, generation int) core.InPlaceEvidence {
	e.InPlaceGeneration = generation
	return e
}

func TestStoredShapes_RewritingWhatWasReadStoresTheBytesStoredToday(t *testing.T) {
	cases := []struct {
		name, track, want string
	}{
		{"the current shape keeps its bytes", currentTrack, currentTrack},
		{"the current shape as Postgres prints it is stored in the encoder's key order", currentTrackAsPostgres, currentTrack},
		{"every key at its zero value keeps its bytes", zeroTrack, zeroTrack},
		{"old upgrade keys and unknown keys are dropped and missing keys written", oldTrack, oldTrackRewritten},
		{"the library's user-upload mismatch key is dropped", libraryVerdictTrack, libraryVerdictRewrite},
		{"an older row missing most keys gets them at their zero value", fewKeysTrack, fewKeysRewritten},
		{"a null length gap stays null", nullDeltaTrack, nullDeltaRewritten},
		{"no evidence is written as every key at its zero value", "", zeroTrack},
		{"an empty object is written as every key at its zero value", "{}", zeroTrack},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := rewrite(t, tc.track); got != tc.want {
				t.Errorf("stored bytes\n got %s\nwant %s", got, tc.want)
			}
		})
	}
}

func readStored(t *testing.T, track, state string) storedRead {
	t.Helper()
	stored := evidence.Read(rawOrNil(track))
	progress, err := evidence.ReadUpgradeProgress(rawOrNil(state))
	if err != nil {
		t.Fatalf("ReadUpgradeProgress: %v", err)
	}
	stored.Upgrade = progress
	inPlace := stored.InPlace()
	if !inPlace.Grade.IsKnown() && !inPlace.Grade.IsBestAvailable() {
		inPlace.Grade = core.Ungraded
	}
	return storedRead{acquisition: stored.Acquisition, unreadable: stored.Unreadable != nil, inPlace: inPlace, history: stored.Upgrade.History()}
}

func rewrite(t *testing.T, track string) string {
	t.Helper()
	read := evidence.Read(rawOrNil(track))
	if read.Unreadable != nil {
		t.Fatalf("Read: %v", read.Unreadable)
	}
	raw, err := evidence.Write(read.Acquisition)
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	return string(raw)
}

func rawOrNil(text string) json.RawMessage {
	if text == "" {
		return nil
	}
	return json.RawMessage(text)
}
