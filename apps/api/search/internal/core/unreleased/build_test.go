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

func TestFailed_WaitsAMinuteThenDoublesUpToAnHourSpreadByTheJitter(t *testing.T) {
	b := unreleased.Wanted(buildNow)
	for try, wait := range []time.Duration{time.Minute, 2 * time.Minute, 4 * time.Minute, 8 * time.Minute, 16 * time.Minute, 32 * time.Minute, time.Hour} {
		b = b.Failed(buildNow, 0.5)
		if !b.NextAt.Equal(buildNow.Add(wait)) {
			t.Errorf("try %d: next at %v, want %v later", try+1, b.NextAt.Sub(buildNow), wait)
		}
	}
	low, high := unreleased.Wanted(buildNow).Failed(buildNow, 0), unreleased.Wanted(buildNow).Failed(buildNow, 1)
	if !low.NextAt.Equal(buildNow.Add(30*time.Second)) || !high.NextAt.Equal(buildNow.Add(90*time.Second)) {
		t.Errorf("first try: jitter 0 waits %v and jitter 1 waits %v, want 30s and 90s", low.NextAt.Sub(buildNow), high.NextAt.Sub(buildNow))
	}
}

func TestFailed_AnArtistGivenUpIsNotTriedAgainForSevenDays(t *testing.T) {
	b := unreleased.Wanted(buildNow)
	for range unreleased.MaxTries {
		b = b.Failed(buildNow, 0.5)
	}

	if b.Due(buildNow.Add(unreleased.BuildLasts-time.Second)) || b.Tries != 0 {
		t.Errorf("given up = %+v, want no try left and not due before seven days", b)
	}
}

func TestUnasked_ABuildIsAskedForAgainADayAfterItsLastAsk(t *testing.T) {
	b := unreleased.Wanted(buildNow)

	if b.Unasked(buildNow.Add(unreleased.AskedLasts-time.Second)) || !b.Unasked(buildNow.Add(unreleased.AskedLasts)) {
		t.Errorf("want asked for until %v after the last ask, and unasked from then", unreleased.AskedLasts)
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

func TestAsked_AnArtistGivenUpIsQueuedAgainWithEveryTryBack(t *testing.T) {
	b := unreleased.Wanted(buildNow)
	for range unreleased.MaxTries {
		b = b.Failed(buildNow, 0.5)
	}
	later := buildNow.Add(2 * 24 * time.Hour)

	asked := b.Asked(later)

	if asked.State != unreleased.StateWanted || asked.Tries != 0 || !asked.Due(later) || !asked.Pending(later) || !asked.RequestedAt.Equal(later) {
		t.Errorf("Asked = %+v, want wanted, due and pending at once with no try spent", asked)
	}
}

func TestUndetailed_WaitsAnHourWithATryAndGivesUpAfterTheLast(t *testing.T) {
	b := unreleased.Wanted(buildNow).Undetailed(buildNow)
	if b.Tries != 1 || !b.NextAt.Equal(buildNow.Add(unreleased.NotReadyWait)) || b.State != unreleased.StateWanted {
		t.Errorf("first wait = %+v, want one try and due again in an hour", b)
	}
	for range unreleased.MaxTries - 1 {
		b = b.Undetailed(buildNow)
	}
	if b.State != unreleased.StateGivenUp || b.Tries != 0 || b.Due(buildNow.Add(unreleased.BuildLasts-time.Second)) {
		t.Errorf("after %d waits = %+v, want given up for seven days", unreleased.MaxTries, b)
	}
}
