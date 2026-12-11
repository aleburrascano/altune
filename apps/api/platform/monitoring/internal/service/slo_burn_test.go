package service_test

import (
	"altune/api/platform/monitoring/internal/adapters/memory"
	"altune/api/platform/monitoring/internal/domain"
	"altune/api/platform/monitoring/internal/service"
	"altune/api/shared/clock/clocktest"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

type burnRig struct {
	store *memory.SLOStore
	clk   *clocktest.Manual
	eval  *service.SLOEvaluator
	byKey map[string]domain.Condition
}

func newBurnRig(t *testing.T) *burnRig {
	t.Helper()
	clk := clocktest.NewManual(testNow)
	store := memory.NewSLOStore()
	e := newEvaluator(t, store, clk)
	s := sources()
	s.Clock = clk.Func()
	s.SLO = e
	return &burnRig{store: store, clk: clk, eval: e, byKey: conditionsByKey(s)}
}

func (r *burnRig) live(t *testing.T) {
	t.Helper()
	_ = r.eval.Live(t.Context())
}

func (r *burnRig) eval1(t *testing.T, key string) *domain.Alert {
	t.Helper()
	r.live(t)
	cond, ok := r.byKey[key]
	if !ok {
		t.Fatalf("no %q condition", key)
	}
	return cond.Eval(t.Context())
}

func (r *burnRig) burst(feature domain.SLOQueryID, total, good int, columns ...string) {
	addMany(r.store, feature, r.clk.Now().UTC().Add(-time.Minute), total, good, columns...)
}

func TestFeatureBurn_OneConditionPerFeatureOfTheEvaluatedHeadlineSLOsOnly(t *testing.T) {
	rig := newBurnRig(t)
	var keys []string
	for key := range rig.byKey {
		if strings.HasPrefix(key, "slo_burn.") {
			keys = append(keys, key)
		}
	}
	slices.Sort(keys)
	if !slices.Equal(keys, []string{"slo_burn.playback", "slo_burn.search"}) {
		t.Errorf("keys = %v, want playback and search only: pending, route and diagnostic SLOs never page", keys)
	}
	without := conditionsByKey(sources())
	for key := range without {
		if strings.HasPrefix(key, "slo_burn.") {
			t.Errorf("condition %q exists with SLO_EVAL off", key)
		}
	}
}

func TestFeatureBurn_AFanOutOutageIsOneAlertListingEachBurningSLOInPlainWords(t *testing.T) {
	rig := newBurnRig(t)
	rig.burst("q1", 100, 10, "good_0")
	rig.burst("q2", 100, 100, "good_0")

	playback := rig.eval1(t, "slo_burn.playback")
	search := rig.eval1(t, "slo_burn.search")

	if playback == nil {
		t.Fatal("playback did not fire")
	}
	if search != nil {
		t.Errorf("a healthy feature fired: %+v", search)
	}
	for _, want := range []string{
		"playback-start-1s", "90 of 100 were bad (18.0x the allowed rate)", "Over the last 1 h", "over the last 5 min",
		"14.4x", "95.00%", "playback-no-stall", "100 of 100", "What to do: open /observe/slos",
	} {
		if !strings.Contains(playback.Message, want) {
			t.Errorf("message = %q, want it to contain %q", playback.Message, want)
		}
	}
	if !strings.Contains(playback.Title, "playback") || playback.Severity != domain.SeverityWatch {
		t.Errorf("alert = %+v, want a signal titled for the playback feature", playback)
	}
	if strings.Index(playback.Message, "playback-no-stall") > strings.Index(playback.Message, "playback-start-1s") {
		t.Error("the SLOs are not listed in a stable order, so the same outage would send different texts")
	}
	if lines := strings.Split(playback.Message, "\n"); len(lines) != 2 {
		t.Errorf("message has %d lines, want one per burning SLO (2)", len(lines))
	}
}

func TestFeatureBurn_TheEvidenceFloorKeepsAFewBadEventsFromPaging(t *testing.T) {
	cases := []struct {
		name        string
		total, good int
		want        bool
	}{
		{"19 events, all bad", 19, 0, false},
		{"20 events, 2 bad", 20, 18, false},
		{"20 events, 3 bad", 20, 17, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rig := newBurnRig(t)
			rig.burst("q2", tc.total, tc.good, "good_0")

			alert := rig.eval1(t, "slo_burn.search")

			if (alert != nil) != tc.want {
				t.Fatalf("alert = %+v, want fires=%v", alert, tc.want)
			}
		})
	}
}

func TestFeatureBurn_StaysLatchedForOneLongWindowThenFiresAgainForANewBurn(t *testing.T) {
	rig := newBurnRig(t)
	rig.burst("q2", 100, 10, "good_0")
	if rig.eval1(t, "slo_burn.search") == nil {
		t.Fatal("did not fire while burning")
	}

	rig.clk.Advance(10 * time.Minute)
	if rig.eval1(t, "slo_burn.search") == nil {
		t.Error("cleared 10 minutes after the burst: with the short window empty, a flicker would page again")
	}
	rig.clk.Advance(49 * time.Minute)
	if rig.eval1(t, "slo_burn.search") == nil {
		t.Error("cleared before one long window passed since the last burning pass")
	}
	rig.clk.Advance(2 * time.Minute)
	if rig.eval1(t, "slo_burn.search") != nil {
		t.Error("still firing more than one long window after the last burning pass")
	}

	rig.clk.Advance(time.Minute)
	rig.burst("q2", 100, 10, "good_0")
	if rig.eval1(t, "slo_burn.search") == nil {
		t.Error("did not fire again for a new burn after the latch ended")
	}
}

func TestFeatureBurn_AReadFailureStaysQuietWhenNothingFiredAndKeepsAFiringAlert(t *testing.T) {
	rig := newBurnRig(t)
	rig.store.FailQueries(errors.New("db down"))
	if rig.eval1(t, "slo_burn.search") != nil {
		t.Fatal("fired on a failed read with nothing firing before")
	}

	rig.store.FailQueries(nil)
	rig.clk.Advance(2 * time.Minute)
	rig.burst("q2", 100, 10, "good_0")
	if rig.eval1(t, "slo_burn.search") == nil {
		t.Fatal("did not fire on a burn")
	}
	rig.store.FailQueries(errors.New("db down"))
	rig.clk.Advance(3 * time.Hour)
	alert := rig.eval1(t, "slo_burn.search")
	if alert == nil {
		t.Fatal("a failed read cleared a firing alert, so its recovery would page again")
	}
}

func TestFeatureBurn_OnlyTheFeatureWhoseSLOBurnsFires(t *testing.T) {
	rig := newBurnRig(t)
	rig.burst("q1", 100, 100, "good_0", "good_1")
	rig.burst("q2", 100, 10, "good_0")
	rig.live(t)

	var fired []string
	for key, cond := range rig.byKey {
		if strings.HasPrefix(key, "slo_burn.") && cond.Eval(t.Context()) != nil {
			fired = append(fired, key)
		}
	}

	if !slices.Equal(fired, []string{"slo_burn.search"}) {
		t.Errorf("fired = %v, want only slo_burn.search", fired)
	}
}
