package core_test

import (
	"altune/api/download/internal/core"
	"reflect"
	"testing"
	"time"
)

var specNow = time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)

func eligibleRow() core.UpgradeRow {
	return core.UpgradeRow{Ready: true, HasAudio: true, SourceURL: "https://example.test/a", Grade: core.GradeC}
}

func specRules() core.UpgradeRules {
	return core.UpgradeRules{Generation: 2, RetryAfter: time.Hour, MaxQueued: 5, Now: specNow}
}

func TestUpgradeEligible_OnlyAnImprovableTrackThatIsDueAndHasRoom(t *testing.T) {
	longAgo, justNow := specNow.Add(-2*time.Hour), specNow.Add(-time.Minute)
	cases := []struct {
		name   string
		row    func(*core.UpgradeRow)
		rules  func(*core.UpgradeRules)
		wanted bool
	}{
		{"a ready graded file with a source", func(*core.UpgradeRow) {}, func(*core.UpgradeRules) {}, true},
		{"not ready", func(r *core.UpgradeRow) { r.Ready = false }, func(*core.UpgradeRules) {}, false},
		{"no audio", func(r *core.UpgradeRow) { r.HasAudio = false }, func(*core.UpgradeRules) {}, false},
		{"no source", func(r *core.UpgradeRow) { r.SourceURL = "" }, func(*core.UpgradeRules) {}, false},
		{"no source but an in place judgement is due", func(r *core.UpgradeRow) { r.SourceURL = "" }, func(u *core.UpgradeRules) { u.CheckInPlace = true }, true},
		{"no source and the judgement is done", func(r *core.UpgradeRow) { r.SourceURL = ""; r.InPlaceGeneration = 2 }, func(u *core.UpgradeRules) { u.CheckInPlace = true }, false},
		{"a job is queued", func(r *core.UpgradeRow) { r.JobQueued = true }, func(*core.UpgradeRules) {}, false},
		{"ungraded counts as the worst gradeable", func(r *core.UpgradeRow) { r.Grade = "" }, func(*core.UpgradeRules) {}, true},
		{"the user's own upload", func(r *core.UpgradeRow) { r.Grade = core.GradeAUser }, func(*core.UpgradeRules) {}, false},
		{"best available", func(r *core.UpgradeRow) { r.Grade = core.BestAvailable }, func(*core.UpgradeRules) {}, false},
		{"grade A is left alone", func(r *core.UpgradeRow) { r.Grade = core.GradeA }, func(*core.UpgradeRules) {}, false},
		{"grade A awaiting the in place judgement", func(r *core.UpgradeRow) { r.Grade = core.GradeA }, func(u *core.UpgradeRules) { u.CheckInPlace = true }, true},
		{"grade A muxed under the floor", func(r *core.UpgradeRow) { r.Grade = core.GradeA; r.SourceFormatID = "18" }, func(u *core.UpgradeRules) { u.LowBitrateFloorKbps = 112 }, true},
		{"grade A muxed with the rescue off", func(r *core.UpgradeRow) { r.Grade = core.GradeA; r.SourceFormatID = "18" }, func(*core.UpgradeRules) {}, false},
		{"grade A below the floor", func(r *core.UpgradeRow) { r.Grade = core.GradeA; r.SourceKbps = 111 }, func(u *core.UpgradeRules) { u.LowBitrateFloorKbps = 112 }, true},
		{"grade A at the lowest known bitrate", func(r *core.UpgradeRow) { r.Grade = core.GradeA; r.SourceKbps = 1 }, func(u *core.UpgradeRules) { u.LowBitrateFloorKbps = 112 }, true},
		{"grade A at the floor", func(r *core.UpgradeRow) { r.Grade = core.GradeA; r.SourceKbps = 112 }, func(u *core.UpgradeRules) { u.LowBitrateFloorKbps = 112 }, false},
		{"grade A with an unknown bitrate", func(r *core.UpgradeRow) { r.Grade = core.GradeA }, func(u *core.UpgradeRules) { u.LowBitrateFloorKbps = 112 }, false},
		{"given up this generation", func(r *core.UpgradeRow) { r.BestAvailableGeneration = 2 }, func(*core.UpgradeRules) {}, false},
		{"given up an earlier generation", func(r *core.UpgradeRow) { r.BestAvailableGeneration = 1 }, func(*core.UpgradeRules) {}, true},
		{"tried long ago", func(r *core.UpgradeRow) { r.UpgradeTriedAt = &longAgo }, func(*core.UpgradeRules) {}, true},
		{"tried just now", func(r *core.UpgradeRow) { r.UpgradeTriedAt = &justNow }, func(*core.UpgradeRules) {}, false},
		{"the upgrade queue is full", func(*core.UpgradeRow) {}, func(u *core.UpgradeRules) { u.QueuedUpgrades = 5 }, false},
		{"one slot left in the upgrade queue", func(*core.UpgradeRow) {}, func(u *core.UpgradeRules) { u.QueuedUpgrades = 4 }, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			row, rules := eligibleRow(), specRules()
			tc.row(&row)
			tc.rules(&rules)
			if got := core.UpgradeEligible(row, rules); got != tc.wanted {
				t.Errorf("UpgradeEligible = %v, want %v", got, tc.wanted)
			}
		})
	}
}

func TestUpgradeHistory_CooldownReasonFollowsTheLastOutcome(t *testing.T) {
	cases := []struct {
		name    string
		history core.UpgradeHistory
		want    string
	}{
		{"never tried", core.UpgradeHistory{}, "none"},
		{"no better source", core.UpgradeHistory{Tried: true, LastOutcome: "no_better_source"}, "no_better_source"},
		{"kept the current file", core.UpgradeHistory{Tried: true, LastOutcome: "kept_current"}, "recent_attempt"},
		{"failed", core.UpgradeHistory{Tried: true, LastOutcome: "failed"}, "recent_attempt"},
		{"any other outcome", core.UpgradeHistory{Tried: true, LastOutcome: "upgraded"}, "other"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.history.CooldownReason(); got != tc.want {
				t.Errorf("CooldownReason = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestAppendRejectedSourceKeys_IsIdempotentIgnoresEmptyAndBounded(t *testing.T) {
	t.Parallel()

	keys := core.AppendRejectedSourceKeys(nil, []core.SourceKey{"youtube:aaa", "youtube:aaa", ""})
	if !reflect.DeepEqual(keys, []core.SourceKey{"youtube:aaa"}) {
		t.Fatalf("keys = %v, want one key with the duplicate and the empty key ignored", keys)
	}

	var added []core.SourceKey
	for i := range 60 {
		added = append(added, core.SourceKey(string(rune('a'+i%26))+string(rune('0'+i/26))))
	}
	keys = core.AppendRejectedSourceKeys(nil, added)
	if want := added[len(added)-core.MaxRejectedSourceKeys:]; !reflect.DeepEqual(keys, want) {
		t.Errorf("keys = %v, want the %d most recent rejections %v", keys, core.MaxRejectedSourceKeys, want)
	}
}
