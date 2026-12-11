package service_test

import (
	"altune/api/platform/monitoring/internal/domain"
	"altune/api/platform/monitoring/internal/service"
	"altune/api/shared/clock/clocktest"
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

type fakeSLOCounts struct {
	byWindow map[string]map[time.Duration]domain.WindowCounts
	err      error
	errFor   map[string]error
}

func newFakeSLOCounts() *fakeSLOCounts {
	return &fakeSLOCounts{byWindow: map[string]map[time.Duration]domain.WindowCounts{}}
}

func (f *fakeSLOCounts) set(slo string, long, short domain.WindowCounts) {
	policy := domain.SpecBurnPolicy()
	f.byWindow[slo] = map[time.Duration]domain.WindowCounts{policy.Long: long, policy.Short: short}
}

func (f *fakeSLOCounts) SLOCounts(_ context.Context, slo string, since, until time.Time) (domain.WindowCounts, error) {
	if f.err != nil {
		return domain.WindowCounts{}, f.err
	}
	if err := f.errFor[slo]; err != nil {
		return domain.WindowCounts{}, err
	}
	return f.byWindow[slo][until.Sub(since)], nil
}

func burnCounts(total, bad uint64) domain.WindowCounts {
	return domain.WindowCounts{Good: total - bad, Total: total}
}

var sloDefinitions = []domain.SLODefinition{
	{Name: "playback-start-1s", Feature: "playback", Title: "A tapped song is heard within 1 s", Target: 0.95},
	{Name: "playback-no-stall", Feature: "playback", Title: "A song plays without a stall", Target: 0.99},
	{Name: "search-results-1s", Feature: "search", Title: "A search shows results within 1 s", Target: 0.95},
}

func featureConditions(t *testing.T, counts *fakeSLOCounts, clk *clocktest.Manual) map[string]domain.Condition {
	t.Helper()
	s := sources()
	s.Clock = clk.Func()
	s.SLODefinitions = sloDefinitions
	s.SLOCounts = counts
	byKey := map[string]domain.Condition{}
	for _, c := range mustConditions(s) {
		byKey[c.Key] = c
	}
	return byKey
}

func TestFeatureBurn_OneConditionPerFeatureAndNoneWithoutDefinitions(t *testing.T) {
	clk := clocktest.NewManual(testNow)
	byKey := featureConditions(t, newFakeSLOCounts(), clk)

	for _, key := range []string{domain.FeatureBurnKey("playback"), domain.FeatureBurnKey("search")} {
		if _, ok := byKey[key]; !ok {
			t.Errorf("no %q condition", key)
		}
	}
	if got := domain.FeatureBurnKey("playback"); got != "slo_burn.playback" {
		t.Errorf("key = %q, want slo_burn.playback", got)
	}
	without := conditionsByKey(sources())
	for key := range without {
		if strings.HasPrefix(key, "slo_burn.") {
			t.Errorf("condition %q exists with no definitions", key)
		}
	}
}

func TestFeatureBurn_DefinitionsWithoutACountReaderAreRefused(t *testing.T) {
	s := sources()
	s.SLODefinitions = sloDefinitions

	_, err := service.AlertConditions(s)

	if !errors.Is(err, service.ErrSLOCountsRequired) {
		t.Fatalf("error = %v, want ErrSLOCountsRequired", err)
	}
}

func TestFeatureBurn_AFanOutOutageIsOneAlertListingEachBurningSLO(t *testing.T) {
	clk := clocktest.NewManual(testNow)
	counts := newFakeSLOCounts()
	counts.set("playback-start-1s", burnCounts(100, 90), burnCounts(10, 9))
	counts.set("playback-no-stall", burnCounts(100, 80), burnCounts(10, 8))
	counts.set("search-results-1s", burnCounts(100, 1), burnCounts(10, 0))
	byKey := featureConditions(t, counts, clk)

	playback := byKey["slo_burn.playback"].Eval(t.Context())
	search := byKey["slo_burn.search"].Eval(t.Context())

	if playback == nil {
		t.Fatal("playback did not fire")
	}
	if search != nil {
		t.Errorf("a healthy feature fired: %+v", search)
	}
	for _, want := range []string{
		"A tapped song is heard within 1 s", "playback-start-1s", "18.0x over 1h0m0s", "90 of 100", "18.0x over 5m0s", "9 of 10", "14.4x", "95.00%",
		"A song plays without a stall", "playback-no-stall", "80 of 100",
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
}

func TestFeatureBurn_TheEvidenceFloorKeepsAFewBadEventsFromPaging(t *testing.T) {
	cases := []struct {
		name        string
		long, short domain.WindowCounts
		want        bool
	}{
		{"19 events, all bad", burnCounts(19, 19), burnCounts(5, 5), false},
		{"20 events, 2 bad", burnCounts(20, 2), burnCounts(2, 2), false},
		{"20 events, 3 bad", burnCounts(20, 3), burnCounts(3, 3), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			clk := clocktest.NewManual(testNow)
			counts := newFakeSLOCounts()
			counts.set("search-results-1s", tc.long, tc.short)
			counts.set("playback-start-1s", burnCounts(100, 0), burnCounts(10, 0))
			counts.set("playback-no-stall", burnCounts(100, 0), burnCounts(10, 0))
			s := sources()
			s.Clock = clk.Func()
			s.SLODefinitions = []domain.SLODefinition{{Name: "search-results-1s", Feature: "search", Title: "search", Target: 0.995}}
			s.SLOCounts = counts
			cond := condition(t, s, "slo_burn.search")

			alert := cond.Eval(t.Context())

			if (alert != nil) != tc.want {
				t.Fatalf("alert = %+v, want fires=%v", alert, tc.want)
			}
		})
	}
}

func TestFeatureBurn_StaysLatchedForOneLongWindowAfterTheLastBurningPass(t *testing.T) {
	clk := clocktest.NewManual(testNow)
	counts := newFakeSLOCounts()
	counts.set("search-results-1s", burnCounts(100, 90), burnCounts(10, 9))
	cond := featureConditions(t, counts, clk)["slo_burn.search"]
	if cond.Eval(t.Context()) == nil {
		t.Fatal("did not fire while burning")
	}

	counts.set("search-results-1s", burnCounts(100, 0), burnCounts(10, 0))
	clk.Advance(10 * time.Minute)
	if cond.Eval(t.Context()) == nil {
		t.Error("cleared 10 minutes after the burn stopped, so a flickering burn would page again")
	}
	clk.Advance(49 * time.Minute)
	if cond.Eval(t.Context()) == nil {
		t.Error("cleared before one long window passed since the last burning pass")
	}
	clk.Advance(2 * time.Minute)
	if cond.Eval(t.Context()) != nil {
		t.Error("still firing more than one long window after the last burning pass")
	}

	counts.set("search-results-1s", burnCounts(100, 90), burnCounts(10, 9))
	if cond.Eval(t.Context()) == nil {
		t.Error("did not fire again for a new burn after the latch ended")
	}
}

func TestFeatureBurn_ABurningPassInsideTheLatchExtendsIt(t *testing.T) {
	clk := clocktest.NewManual(testNow)
	counts := newFakeSLOCounts()
	counts.set("search-results-1s", burnCounts(100, 90), burnCounts(10, 9))
	cond := featureConditions(t, counts, clk)["slo_burn.search"]
	cond.Eval(t.Context())
	clk.Advance(40 * time.Minute)
	cond.Eval(t.Context())

	counts.set("search-results-1s", burnCounts(100, 0), burnCounts(10, 0))
	clk.Advance(40 * time.Minute)

	if cond.Eval(t.Context()) == nil {
		t.Error("the latch did not restart from the later burning pass")
	}
}

func TestFeatureBurn_AReadFailureKeepsTheStateAndStaysQuietWhenNothingWasFiring(t *testing.T) {
	clk := clocktest.NewManual(testNow)
	counts := newFakeSLOCounts()
	counts.set("search-results-1s", burnCounts(100, 90), burnCounts(10, 9))
	cond := featureConditions(t, counts, clk)["slo_burn.search"]
	counts.err = errors.New("db down")
	if cond.Eval(t.Context()) != nil {
		t.Fatal("fired on a failed read with nothing firing before")
	}

	counts.err = nil
	if cond.Eval(t.Context()) == nil {
		t.Fatal("did not fire on a burn")
	}
	counts.err = errors.New("db down")
	clk.Advance(3 * time.Hour)
	if cond.Eval(t.Context()) == nil {
		t.Error("a failed read cleared a firing alert, so its recovery would page again")
	}
}

func TestFeatureBurn_ABurningSLOPagesWhateverTheOrderOfAFailingSibling(t *testing.T) {
	for _, failing := range []string{"playback-no-stall", "playback-start-1s"} {
		burning := "playback-start-1s"
		if failing == burning {
			burning = "playback-no-stall"
		}
		t.Run("failing "+failing, func(t *testing.T) {
			clk := clocktest.NewManual(testNow)
			counts := newFakeSLOCounts()
			counts.set(burning, burnCounts(100, 90), burnCounts(10, 9))
			counts.errFor = map[string]error{failing: errors.New("query timed out")}
			cond := featureConditions(t, counts, clk)["slo_burn.playback"]

			alert := cond.Eval(t.Context())

			if alert == nil {
				t.Fatal("one unreadable SLO silenced a burning sibling")
			}
			if !strings.Contains(alert.Message, burning) || !strings.Contains(alert.Message, "Could not read: "+failing) {
				t.Errorf("message = %q, want the burning SLO and the unreadable one named", alert.Message)
			}
		})
	}
}

func TestFeatureBurn_AnUnreadableSLOKeepsTheLatchInsteadOfClearingIt(t *testing.T) {
	clk := clocktest.NewManual(testNow)
	counts := newFakeSLOCounts()
	counts.set("playback-start-1s", burnCounts(100, 90), burnCounts(10, 9))
	counts.set("playback-no-stall", burnCounts(100, 0), burnCounts(10, 0))
	cond := featureConditions(t, counts, clk)["slo_burn.playback"]
	cond.Eval(t.Context())

	counts.set("playback-start-1s", burnCounts(100, 0), burnCounts(10, 0))
	counts.errFor = map[string]error{"playback-no-stall": errors.New("query timed out")}
	clk.Advance(3 * time.Hour)
	if cond.Eval(t.Context()) == nil {
		t.Error("an unreadable SLO let the feature clear, so its recovery could not be trusted")
	}

	counts.errFor = nil
	if cond.Eval(t.Context()) != nil {
		t.Error("still firing after every SLO read healthy past the latch")
	}
}

func TestFeatureBurn_TheTargetIsPrintedWithTwoDecimalsAndEachSLOGetsItsOwnLine(t *testing.T) {
	clk := clocktest.NewManual(testNow)
	counts := newFakeSLOCounts()
	counts.set("playback-start-1s", burnCounts(100, 90), burnCounts(10, 9))
	counts.set("playback-no-stall", burnCounts(100, 80), burnCounts(10, 8))
	alert := featureConditions(t, counts, clk)["slo_burn.playback"].Eval(t.Context())

	if alert == nil {
		t.Fatal("did not fire")
	}
	if !strings.Contains(alert.Message, "99.00% target") {
		t.Errorf("message = %q, want the 99 percent target written as 99.00%%", alert.Message)
	}
	if lines := strings.Split(alert.Message, "\n"); len(lines) != 2 {
		t.Errorf("message has %d lines, want one per burning SLO (2)", len(lines))
	}
}

func TestFeatureBurn_OnlyTheFeatureWhoseSLOBurnsFires(t *testing.T) {
	clk := clocktest.NewManual(testNow)
	counts := newFakeSLOCounts()
	counts.set("playback-start-1s", burnCounts(100, 0), burnCounts(10, 0))
	counts.set("playback-no-stall", burnCounts(100, 0), burnCounts(10, 0))
	counts.set("search-results-1s", burnCounts(100, 90), burnCounts(10, 9))
	byKey := featureConditions(t, counts, clk)

	var fired []string
	for key, cond := range byKey {
		if strings.HasPrefix(key, "slo_burn.") && cond.Eval(t.Context()) != nil {
			fired = append(fired, key)
		}
	}
	slices.Sort(fired)

	if !slices.Equal(fired, []string{"slo_burn.search"}) {
		t.Errorf("fired = %v, want only slo_burn.search", fired)
	}
}
