package evidence_test

import (
	"altune/api/download/internal/adapters/evidence"
	"altune/api/download/internal/domain"
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

func TestCodec_EncodeKeepsTheStoredJSONBytes(t *testing.T) {
	delta := 1.5
	full := domain.AcquisitionEvidence{
		Verdict:              "hard",
		AcoustIDScore:        0.93,
		DurationDeltaSeconds: &delta,
		Channel:              "Artist - Topic",
		Qualifiers:           []string{"live"},
		Resolved:             true,
		SourceTitle:          "Song",
		ISRCSource:           domain.ProofCatalog,
		SourceKind:           domain.ArtTrack,
		PipelineGeneration:   3,
		Grade:                domain.GradeA,
		SourceFormatID:       "251",
		SourceKbps:           128,
	}
	cases := map[string]struct {
		in   domain.AcquisitionEvidence
		want string
	}{
		"every key":                        {full, `{"verdict":"hard","acoustid_score":0.93,"duration_delta_seconds":1.5,"channel":"Artist - Topic","qualifiers":["live"],"resolved":true,"source_title":"Song","isrc_source":"catalog","source_kind":"art_track","pipeline_generation":3,"grade":"A","source_format_id":"251","source_kbps":128}`},
		"zero value omits the format keys": {domain.AcquisitionEvidence{}, `{"verdict":"","acoustid_score":0,"duration_delta_seconds":null,"channel":"","qualifiers":null,"resolved":false,"source_title":"","isrc_source":"","source_kind":"","pipeline_generation":0,"grade":""}`},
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
	in := domain.AcquisitionEvidence{Verdict: "soft", DurationDeltaSeconds: &delta, Qualifiers: []string{"remix"}, Grade: domain.GradeB, SourceKbps: 96}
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
	want := domain.InPlaceEvidence{Grade: domain.GradeB, SourceKind: domain.ArtTrack, InPlaceGeneration: 2, SourceFormatID: "139", SourceKbps: 48}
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

	if want := (domain.UpgradeHistory{Tries: 2, Tried: true, LastOutcome: "failed"}); got != want {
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
