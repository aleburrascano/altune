package domain_test

import (
	"altune/api/download/internal/domain"
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

var specNow = time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)

func eligibleRow() domain.UpgradeRow {
	return domain.UpgradeRow{Ready: true, HasAudio: true, SourceURL: "https://example.test/a", Grade: domain.GradeC}
}

func specRules() domain.UpgradeRules {
	return domain.UpgradeRules{Generation: 2, RetryAfter: time.Hour, MaxQueued: 5, Now: specNow}
}

func TestUpgradeEligible(t *testing.T) {
	longAgo, justNow := specNow.Add(-2*time.Hour), specNow.Add(-time.Minute)
	cases := []struct {
		name   string
		row    func(*domain.UpgradeRow)
		rules  func(*domain.UpgradeRules)
		wanted bool
	}{
		{"a ready graded file with a source", func(*domain.UpgradeRow) {}, func(*domain.UpgradeRules) {}, true},
		{"not ready", func(r *domain.UpgradeRow) { r.Ready = false }, func(*domain.UpgradeRules) {}, false},
		{"no audio", func(r *domain.UpgradeRow) { r.HasAudio = false }, func(*domain.UpgradeRules) {}, false},
		{"no source", func(r *domain.UpgradeRow) { r.SourceURL = "" }, func(*domain.UpgradeRules) {}, false},
		{"no source but an in place judgement is due", func(r *domain.UpgradeRow) { r.SourceURL = "" }, func(u *domain.UpgradeRules) { u.CheckInPlace = true }, true},
		{"no source and the judgement is done", func(r *domain.UpgradeRow) { r.SourceURL = ""; r.InPlaceGeneration = 2 }, func(u *domain.UpgradeRules) { u.CheckInPlace = true }, false},
		{"a job is queued", func(r *domain.UpgradeRow) { r.JobQueued = true }, func(*domain.UpgradeRules) {}, false},
		{"ungraded counts as the worst gradeable", func(r *domain.UpgradeRow) { r.Grade = "" }, func(*domain.UpgradeRules) {}, true},
		{"the user's own upload", func(r *domain.UpgradeRow) { r.Grade = domain.GradeAUser }, func(*domain.UpgradeRules) {}, false},
		{"best available", func(r *domain.UpgradeRow) { r.Grade = domain.BestAvailable }, func(*domain.UpgradeRules) {}, false},
		{"grade A is left alone", func(r *domain.UpgradeRow) { r.Grade = domain.GradeA }, func(*domain.UpgradeRules) {}, false},
		{"grade A awaiting the in place judgement", func(r *domain.UpgradeRow) { r.Grade = domain.GradeA }, func(u *domain.UpgradeRules) { u.CheckInPlace = true }, true},
		{"grade A muxed under the floor", func(r *domain.UpgradeRow) { r.Grade = domain.GradeA; r.SourceFormatID = "18" }, func(u *domain.UpgradeRules) { u.LowBitrateFloorKbps = 112 }, true},
		{"grade A muxed with the rescue off", func(r *domain.UpgradeRow) { r.Grade = domain.GradeA; r.SourceFormatID = "18" }, func(*domain.UpgradeRules) {}, false},
		{"grade A below the floor", func(r *domain.UpgradeRow) { r.Grade = domain.GradeA; r.SourceKbps = 111 }, func(u *domain.UpgradeRules) { u.LowBitrateFloorKbps = 112 }, true},
		{"grade A at the lowest known bitrate", func(r *domain.UpgradeRow) { r.Grade = domain.GradeA; r.SourceKbps = 1 }, func(u *domain.UpgradeRules) { u.LowBitrateFloorKbps = 112 }, true},
		{"grade A at the floor", func(r *domain.UpgradeRow) { r.Grade = domain.GradeA; r.SourceKbps = 112 }, func(u *domain.UpgradeRules) { u.LowBitrateFloorKbps = 112 }, false},
		{"grade A with an unknown bitrate", func(r *domain.UpgradeRow) { r.Grade = domain.GradeA }, func(u *domain.UpgradeRules) { u.LowBitrateFloorKbps = 112 }, false},
		{"given up this generation", func(r *domain.UpgradeRow) { r.BestAvailableGeneration = 2 }, func(*domain.UpgradeRules) {}, false},
		{"given up an earlier generation", func(r *domain.UpgradeRow) { r.BestAvailableGeneration = 1 }, func(*domain.UpgradeRules) {}, true},
		{"tried long ago", func(r *domain.UpgradeRow) { r.UpgradeTriedAt = &longAgo }, func(*domain.UpgradeRules) {}, true},
		{"tried just now", func(r *domain.UpgradeRow) { r.UpgradeTriedAt = &justNow }, func(*domain.UpgradeRules) {}, false},
		{"the upgrade queue is full", func(*domain.UpgradeRow) {}, func(u *domain.UpgradeRules) { u.QueuedUpgrades = 5 }, false},
		{"one slot left in the upgrade queue", func(*domain.UpgradeRow) {}, func(u *domain.UpgradeRules) { u.QueuedUpgrades = 4 }, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			row, rules := eligibleRow(), specRules()
			tc.row(&row)
			tc.rules(&rules)
			if got := domain.UpgradeEligible(row, rules); got != tc.wanted {
				t.Errorf("UpgradeEligible = %v, want %v", got, tc.wanted)
			}
		})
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

func TestUpgradeHistory_CooldownReasonFollowsTheLastOutcome(t *testing.T) {
	cases := []struct {
		name     string
		evidence json.RawMessage
		want     string
	}{
		{"never tried", upgradeHistoryEvidence(t, map[string]any{"grade": "C"}), "none"},
		{"no evidence yet", nil, "none"},
		{"no better source", upgradeHistoryEvidence(t, map[string]any{"upgrade_tried_at": specNow, "upgrade_last_outcome": "no_better_source"}), "no_better_source"},
		{"kept the current file", upgradeHistoryEvidence(t, map[string]any{"upgrade_tried_at": specNow, "upgrade_last_outcome": "kept_current"}), "recent_attempt"},
		{"failed", upgradeHistoryEvidence(t, map[string]any{"upgrade_tried_at": specNow, "upgrade_last_outcome": "failed"}), "recent_attempt"},
		{"any other outcome", upgradeHistoryEvidence(t, map[string]any{"upgrade_tried_at": specNow, "upgrade_last_outcome": "upgraded"}), "other"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			history, err := domain.ReadUpgradeHistory(tc.evidence)
			if err != nil {
				t.Fatalf("ReadUpgradeHistory: %v", err)
			}
			if got := history.CooldownReason(); got != tc.want {
				t.Errorf("CooldownReason = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestReadUpgradeHistory_RefusesCorruptEvidenceInsteadOfCallingItNeverTried(t *testing.T) {
	cases := map[string]json.RawMessage{
		"not an object":         json.RawMessage(`[]`),
		"not json":              json.RawMessage(`{"upgrade_tried_at":`),
		"tries is not a number": upgradeHistoryEvidence(t, map[string]any{"upgrade_tried_at": specNow, "upgrade_tries": "two"}),
		"outcome is not text":   upgradeHistoryEvidence(t, map[string]any{"upgrade_tried_at": specNow, "upgrade_last_outcome": 7}),
	}
	for name, evidence := range cases {
		t.Run(name, func(t *testing.T) {
			if history, err := domain.ReadUpgradeHistory(evidence); err == nil {
				t.Errorf("ReadUpgradeHistory(%s) = %+v, nil, want an error", evidence, history)
			}
		})
	}
}

func TestReadUpgradeHistory_ReadsTheTriesAndTheLastOutcome(t *testing.T) {
	got, err := domain.ReadUpgradeHistory(upgradeHistoryEvidence(t, map[string]any{"upgrade_tried_at": specNow, "upgrade_tries": 2, "upgrade_last_outcome": "failed"}))
	if err != nil {
		t.Fatalf("ReadUpgradeHistory: %v", err)
	}

	if want := (domain.UpgradeHistory{Tries: 2, Tried: true, LastOutcome: "failed"}); got != want {
		t.Errorf("ReadUpgradeHistory = %+v, want %+v", got, want)
	}
}

func TestAppendRejectedSourceKeys_IsIdempotentIgnoresEmptyAndBounded(t *testing.T) {
	t.Parallel()

	keys := domain.AppendRejectedSourceKeys(nil, []string{"youtube:aaa", "youtube:aaa", ""})
	if !reflect.DeepEqual(keys, []string{"youtube:aaa"}) {
		t.Fatalf("keys = %v, want one key with the duplicate and the empty key ignored", keys)
	}

	var added []string
	for i := range 60 {
		added = append(added, string(rune('a'+i%26))+string(rune('0'+i/26)))
	}
	keys = domain.AppendRejectedSourceKeys(nil, added)
	if want := added[len(added)-domain.MaxRejectedSourceKeys:]; !reflect.DeepEqual(keys, want) {
		t.Errorf("keys = %v, want the %d most recent rejections %v", keys, domain.MaxRejectedSourceKeys, want)
	}
}

func TestMergeUpgradeEvidence_StateOwnsTheUpgradeKeysAndTheTrackOwnsTheRest(t *testing.T) {
	t.Parallel()

	track := json.RawMessage(`{"grade":"B","verdict":"match","upgrade_tries":7,"in_place_failures":2}`)
	state := json.RawMessage(`{"upgrade_tries":1}`)

	merged, err := domain.MergeUpgradeEvidence(track, state)
	if err != nil {
		t.Fatalf("MergeUpgradeEvidence = %v", err)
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

func TestMergeUpgradeEvidence_NoEvidenceStaysNone(t *testing.T) {
	t.Parallel()

	merged, err := domain.MergeUpgradeEvidence(nil, nil)
	if err != nil || len(merged) != 0 {
		t.Errorf("MergeUpgradeEvidence(nil, nil) = %q, %v, want empty and nil", merged, err)
	}
}

func TestMergeUpgradeEvidence_ANullTrackEvidenceTakesTheStateKeysWithoutPanicking(t *testing.T) {
	t.Parallel()

	merged, err := domain.MergeUpgradeEvidence(json.RawMessage(`null`), json.RawMessage(`{"upgrade_tries":1}`))
	if err != nil || string(merged) != `{"upgrade_tries":1}` {
		t.Errorf("MergeUpgradeEvidence = %s, %v, want the state keys", merged, err)
	}
}
