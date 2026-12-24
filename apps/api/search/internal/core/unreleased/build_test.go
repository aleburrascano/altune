package unreleased_test

import (
	"altune/api/search/internal/core/unreleased"
	"testing"
	"time"
)

var buildNow = time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)

func TestWanted_IsDueAndPendingAtOnce(t *testing.T) {
	b := unreleased.Wanted(buildNow)

	if b.State != unreleased.StateWanted || !b.Due(buildNow) || !b.Pending(buildNow) || !b.RequestedAt.Equal(buildNow) {
		t.Errorf("Wanted = %+v, want a wanted build, due and pending now", b)
	}
}

func TestBuilt_ACompleteBuildLastsSevenDaysAndAPartialOneAnHour(t *testing.T) {
	tried := unreleased.Wanted(buildNow).Failed(buildNow, 0.5)
	for complete, lasts := range map[bool]time.Duration{true: 7 * 24 * time.Hour, false: time.Hour} {
		b := tried.Built("Radiohead", complete, buildNow)
		if b.State != unreleased.StateBuilt || b.Name != "Radiohead" || b.Complete != complete || !b.BuiltAt.Equal(buildNow) || b.Tries != 0 {
			t.Errorf("complete %v: Built = %+v, want a built Radiohead with no tries", complete, b)
		}
		before, at := buildNow.Add(lasts-time.Second), buildNow.Add(lasts)
		if b.Due(before) || b.Pending(before) {
			t.Errorf("complete %v: due or pending %v after the build, want fresh until %v", complete, lasts-time.Second, lasts)
		}
		if !b.Due(at) || !b.Pending(at) {
			t.Errorf("complete %v: want due and pending %v after the build", complete, lasts)
		}
	}
}

func TestFailed_PostponesWithATryAndGivesUpAfterEightTries(t *testing.T) {
	b := unreleased.Wanted(buildNow)
	for try := 1; try < unreleased.MaxTries; try++ {
		b = b.Failed(buildNow, 0.5)
		if b.State != unreleased.StateWanted || b.Tries != try || !b.NextAt.After(buildNow) || b.Due(buildNow) || !b.Pending(buildNow) {
			t.Fatalf("try %d: Failed = %+v, want still wanted, pending and due later", try, b)
		}
	}
	b = b.Failed(buildNow, 0.5)
	if b.State != unreleased.StateGivenUp || b.Pending(buildNow) || b.Due(buildNow) {
		t.Errorf("try 8: Failed = %+v, want given up and not pending", b)
	}
	if !b.Due(buildNow.Add(unreleased.BuildLasts)) {
		t.Errorf("given up: want due again %v later", unreleased.BuildLasts)
	}
}

func TestFailed_AFailedRebuildKeepsTheLastBuildAndItsName(t *testing.T) {
	built := unreleased.Wanted(buildNow).Built("Radiohead", true, buildNow)
	later := buildNow.Add(8 * 24 * time.Hour)

	b := built.Failed(later, 0.5)

	if b.State != unreleased.StateBuilt || b.Name != "Radiohead" || !b.BuiltAt.Equal(buildNow) || b.Tries != 1 || b.Due(later) {
		t.Errorf("Failed = %+v, want the last build kept with one try and due later", b)
	}
}

func TestDue_AnArtistNobodyAskedForInThirtyDaysIsNotRebuiltUntilAskedAgain(t *testing.T) {
	b := unreleased.Wanted(buildNow).Built("Radiohead", true, buildNow)
	late := buildNow.Add(31 * 24 * time.Hour)

	if b.Due(late) {
		t.Error("asked 31 days ago: want not due")
	}
	if !b.Pending(late) {
		t.Error("asked 31 days ago: want still pending, its list is stale")
	}
	if asked := b.Asked(late); !asked.Due(late) || !asked.RequestedAt.Equal(late) || asked.State != unreleased.StateBuilt {
		t.Errorf("Asked = %+v, want due now with the build kept", asked)
	}
}

func TestLater_WaitsWithoutChargingATry(t *testing.T) {
	at := buildNow.Add(time.Hour)

	b := unreleased.Wanted(buildNow).Later(at)

	if b.Tries != 0 || !b.NextAt.Equal(at) || b.Due(buildNow) || !b.Due(at) || b.State != unreleased.StateWanted {
		t.Errorf("Later = %+v, want wanted, no try, due at %v", b, at)
	}
}
