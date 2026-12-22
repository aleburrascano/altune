package evidence_test

import (
	"altune/api/download/internal/adapters/evidence"
	"altune/api/download/internal/core"
	"cmp"
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

func TestCodec_EncodeKeepsTheStoredJSONBytes(t *testing.T) {
	delta := 1.5
	full := core.AcquisitionEvidence{
		Verdict:              "hard",
		FingerprintScore:     0.93,
		DurationDeltaSeconds: &delta,
		Channel:              "Artist - Topic",
		Qualifiers:           []string{"live"},
		Resolved:             true,
		SourceTitle:          "Song",
		ISRCSource:           core.ProofCatalog,
		SourceKind:           core.OfficialAudio,
		PipelineGeneration:   3,
		Grade:                core.GradeA,
		SourceFormatID:       "251",
		SourceKbps:           128,
	}
	cases := map[string]struct {
		in   core.AcquisitionEvidence
		want string
	}{
		"every key":                        {full, `{"verdict":"hard","acoustid_score":0.93,"duration_delta_seconds":1.5,"channel":"Artist - Topic","qualifiers":["live"],"resolved":true,"source_title":"Song","isrc_source":"catalog","source_kind":"art_track","pipeline_generation":3,"grade":"A","source_format_id":"251","source_kbps":128}`},
		"zero value omits the format keys": {core.AcquisitionEvidence{}, `{"verdict":"","acoustid_score":0,"duration_delta_seconds":null,"channel":"","qualifiers":null,"resolved":false,"source_title":"","isrc_source":"","source_kind":"","pipeline_generation":0,"grade":""}`},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			raw, err := evidence.NewCodec().Encode(tc.in)
			if err != nil {
				t.Fatalf("Encode: %v", err)
			}
			if string(raw) != tc.want {
				t.Fatalf("stored bytes changed\n got %s\nwant %s", raw, tc.want)
			}
		})
	}
}

func TestCodec_DecodeReturnsWhatEncodeStored(t *testing.T) {
	delta := 2.0
	in := core.AcquisitionEvidence{Verdict: "soft", DurationDeltaSeconds: &delta, Qualifiers: []string{"remix"}, Grade: core.GradeB, SourceKbps: 96}
	codec := evidence.NewCodec()
	raw, err := codec.Encode(in)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	got, err := codec.Decode(raw)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if !reflect.DeepEqual(in, got) {
		t.Fatalf("round trip changed the evidence: got %+v want %+v", got, in)
	}
}

func TestCodec_DecodeRefusesBadJSON(t *testing.T) {
	if _, err := evidence.NewCodec().Decode(json.RawMessage(`{"verdict":`)); err == nil {
		t.Fatal("Decode accepted truncated JSON")
	}
}

func TestCodec_DecodeInPlaceReadsTheStoredKeys(t *testing.T) {
	raw := json.RawMessage(`{"grade":"B","source_kind":"art_track","in_place_generation":2,"source_format_id":"139","source_kbps":48,"verdict":"ignored"}`)
	got, err := evidence.NewCodec().DecodeInPlace(raw)
	if err != nil {
		t.Fatalf("DecodeInPlace: %v", err)
	}
	want := core.InPlaceEvidence{Grade: core.GradeB, SourceKind: core.OfficialAudio, InPlaceGeneration: 2, SourceFormatID: "139", SourceKbps: 48}
	if got != want {
		t.Fatalf("got %+v want %+v", got, want)
	}
	if format := got.Format(); format.ID != "139" || format.Kbps != 48 {
		t.Fatalf("Format() = %+v", format)
	}
}

func TestCodec_DecodeInPlaceRefusesBadJSON(t *testing.T) {
	if _, err := evidence.NewCodec().DecodeInPlace(json.RawMessage(`nope`)); err == nil {
		t.Fatal("DecodeInPlace accepted bad JSON")
	}
}

var historyNow = time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)

func TestCodec_UpgradeHistoryRefusesCorruptEvidenceInsteadOfCallingItNeverTried(t *testing.T) {
	cases := map[string]json.RawMessage{
		"not an object":         json.RawMessage(`[]`),
		"not json":              json.RawMessage(`{"upgrade_tried_at":`),
		"tries is not a number": upgradeHistoryEvidence(t, map[string]any{"upgrade_tried_at": historyNow, "upgrade_tries": "two"}),
		"outcome is not text":   upgradeHistoryEvidence(t, map[string]any{"upgrade_tried_at": historyNow, "upgrade_last_outcome": 7}),
	}
	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			if history, err := evidence.NewCodec().UpgradeHistory(raw); err == nil {
				t.Errorf("UpgradeHistory(%s) = %+v, nil, want an error", raw, history)
			}
		})
	}
}

func TestCodec_UpgradeHistoryReadsTheTriesAndTheLastOutcome(t *testing.T) {
	got, err := evidence.NewCodec().UpgradeHistory(upgradeHistoryEvidence(t, map[string]any{"upgrade_tried_at": historyNow, "upgrade_tries": 2, "upgrade_last_outcome": "failed"}))
	if err != nil {
		t.Fatalf("UpgradeHistory: %v", err)
	}

	if want := (core.UpgradeHistory{Tries: 2, Tried: true, LastOutcome: "failed"}); got != want {
		t.Errorf("UpgradeHistory = %+v, want %+v", got, want)
	}
}

func TestCodec_MergeUpgradeStateStateOwnsTheUpgradeKeysAndTheTrackOwnsTheRest(t *testing.T) {
	t.Parallel()

	track := json.RawMessage(`{"grade":"B","verdict":"match","upgrade_tries":7,"in_place_failures":2}`)
	state := json.RawMessage(`{"upgrade_tries":1}`)

	merged, err := evidence.NewCodec().MergeUpgradeState(track, state)
	if err != nil {
		t.Fatalf("MergeUpgradeState = %v", err)
	}
	var got map[string]any
	if err := json.Unmarshal(merged, &got); err != nil {
		t.Fatalf("merged evidence is not JSON: %v", err)
	}
	want := map[string]any{"grade": "B", "verdict": "match", "upgrade_tries": float64(1)}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("merged = %v, want %v (a stale upgrade key on the track must not leak through)", got, want)
	}
}

func TestCodec_MergeUpgradeStateNoEvidenceStaysNone(t *testing.T) {
	t.Parallel()

	merged, err := evidence.NewCodec().MergeUpgradeState(nil, nil)
	if err != nil || len(merged) != 0 {
		t.Errorf("MergeUpgradeState(nil, nil) = %q, %v, want empty and nil", merged, err)
	}
}

func TestCodec_MergeUpgradeStateANullTrackEvidenceTakesTheStateKeysWithoutPanicking(t *testing.T) {
	t.Parallel()

	merged, err := evidence.NewCodec().MergeUpgradeState(json.RawMessage(`null`), json.RawMessage(`{"upgrade_tries":1}`))
	if err != nil || string(merged) != `{"upgrade_tries":1}` {
		t.Errorf("MergeUpgradeState = %s, %v, want the state keys", merged, err)
	}
}

func upgradeHistoryEvidence(t *testing.T, fields map[string]any) json.RawMessage {
	t.Helper()
	raw, err := json.Marshal(fields)
	if err != nil {
		t.Fatalf("marshal evidence: %v", err)
	}
	return raw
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
	codec := evidence.NewCodec()
	merged, err := codec.MergeUpgradeState(rawOrNil(track), rawOrNil(state))
	if err != nil {
		t.Fatalf("MergeUpgradeState: %v", err)
	}
	var read storedRead
	if len(merged) > 0 {
		acquisition, err := codec.Decode(merged)
		read.acquisition, read.unreadable = acquisition, err != nil
	}
	inPlace, err := codec.DecodeInPlace(merged)
	if err != nil || (!inPlace.Grade.IsKnown() && !inPlace.Grade.IsBestAvailable()) {
		inPlace.Grade = core.Ungraded
	}
	read.inPlace = inPlace
	if read.history, err = codec.UpgradeHistory(merged); err != nil {
		t.Fatalf("UpgradeHistory: %v", err)
	}
	return read
}

func rewrite(t *testing.T, track string) string {
	t.Helper()
	codec := evidence.NewCodec()
	read, err := codec.Decode(json.RawMessage(cmp.Or(track, "{}")))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	raw, err := codec.Encode(read)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	return string(raw)
}

func rawOrNil(text string) json.RawMessage {
	if text == "" {
		return nil
	}
	return json.RawMessage(text)
}
