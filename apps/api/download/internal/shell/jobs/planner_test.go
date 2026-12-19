package jobs_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/shell/jobs"
	"altune/api/shared/ids"
	"cmp"
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
)

func picking(picks ...core.UpgradeCandidate) *memory.UpgradeState {
	store := memory.NewUpgradeState(downloadtest.FixedNow)
	store.PickCandidates(picks, nil)
	return store
}

type recordingScheduler struct {
	scheduled []ids.TrackId
	refuse    core.ScheduleOutcome
	missing   ids.TrackId
	err       error
}

func (r *recordingScheduler) ScheduleUpgrade(_ context.Context, _ ids.UserId, trackId ids.TrackId) (core.ScheduleOutcome, error) {
	r.scheduled = append(r.scheduled, trackId)
	if !r.missing.IsZero() && trackId == r.missing {
		return core.ScheduleTrackMissing, nil
	}
	return cmp.Or(r.refuse, core.ScheduleAccepted), r.err
}

func mustPlan(t *testing.T) func(*jobs.ReplacementPlanner, error) *jobs.ReplacementPlanner {
	t.Helper()
	return func(planner *jobs.ReplacementPlanner, err error) *jobs.ReplacementPlanner {
		t.Helper()
		if err != nil {
			t.Fatalf("NewReplacementPlanner: %v", err)
		}
		return planner
	}
}

func TestNewReplacementPlanner_RefusesSettingsThatWouldPlanNothingOrRepeatAtOnce(t *testing.T) {
	for name, tc := range map[string]struct {
		settings jobs.PlannerSettings
		want     error
	}{
		"no room for a job":     {jobs.PlannerSettings{RetryAfter: time.Hour}, jobs.ErrMaxQueuedBelowOne},
		"room below zero":       {jobs.PlannerSettings{MaxQueued: -1, RetryAfter: time.Hour}, jobs.ErrMaxQueuedBelowOne},
		"no wait for a retry":   {jobs.PlannerSettings{MaxQueued: 1}, jobs.ErrRetryAfterNotPositive},
		"a wait that runs back": {jobs.PlannerSettings{MaxQueued: 1, RetryAfter: -time.Hour}, jobs.ErrRetryAfterNotPositive},
	} {
		t.Run(name, func(t *testing.T) {
			if planner, err := jobs.NewReplacementPlanner(picking(), &recordingScheduler{}, tc.settings); planner != nil || !errors.Is(err, tc.want) {
				t.Errorf("NewReplacementPlanner(%+v) = %v, %v, want %v", tc.settings, planner, err, tc.want)
			}
		})
	}
}

func TestPlanner_SchedulesThePickedTrackForTheCurrentGeneration(t *testing.T) {
	trackId := ids.NewTrackId()
	store := picking(core.UpgradeCandidate{TrackID: trackId, UserID: ids.NewUserId(ids.Real()), Grade: "F"})
	scheduler := &recordingScheduler{}

	if err := mustPlan(t)(jobs.NewReplacementPlanner(store, scheduler, jobs.PlannerSettings{MaxQueued: 2, RetryAfter: 6 * time.Hour})).PlanNext(t.Context()); err != nil {
		t.Fatalf("PlanNext: %v", err)
	}

	if len(scheduler.scheduled) != 1 || scheduler.scheduled[0] != trackId {
		t.Errorf("scheduled = %v, want the picked track", scheduler.scheduled)
	}
	want := core.UpgradeSelection{Limit: 1, Generation: core.PipelineGeneration, RetryAfter: 6 * time.Hour, MaxQueued: 2}
	if !reflect.DeepEqual(store.LastSelection(), want) {
		t.Errorf("selection = %+v, want %+v", store.LastSelection(), want)
	}
}

type upgradableOnly struct{ ports.StatusRules }

func (upgradableOnly) Upgradable() []core.TrackStatus {
	return []core.TrackStatus{core.TrackReady}
}

func TestPlanner_AsksTheStoreForTheStatusesTheRulesCallUpgradable(t *testing.T) {
	store := picking()

	if err := mustPlan(t)(jobs.NewReplacementPlanner(store, &recordingScheduler{}, jobs.PlannerSettings{MaxQueued: 2, RetryAfter: time.Hour})).UpgradingFrom(upgradableOnly{}).PlanNext(t.Context()); err != nil {
		t.Fatalf("PlanNext: %v", err)
	}

	if want := []core.TrackStatus{core.TrackReady}; !reflect.DeepEqual(store.LastSelection().Upgradable, want) {
		t.Errorf("Upgradable = %v, want %v", store.LastSelection().Upgradable, want)
	}
}

func TestPlanner_CheckingUploadsAsksTheStoreForUnverifiedUserUploadsToo(t *testing.T) {
	store := picking()

	if err := mustPlan(t)(jobs.NewReplacementPlanner(store, &recordingScheduler{}, jobs.PlannerSettings{MaxQueued: 2, RetryAfter: 6 * time.Hour, CheckUploads: true})).PlanNext(t.Context()); err != nil {
		t.Fatalf("PlanNext: %v", err)
	}

	want := core.UpgradeSelection{Limit: 1, Generation: core.PipelineGeneration, RetryAfter: 6 * time.Hour, MaxQueued: 2, CheckInPlace: true}
	if !reflect.DeepEqual(store.LastSelection(), want) {
		t.Errorf("selection = %+v, want %+v", store.LastSelection(), want)
	}
}

func TestPlanner_SchedulesNothingWhenNothingIsPicked(t *testing.T) {
	scheduler := &recordingScheduler{}

	if err := mustPlan(t)(jobs.NewReplacementPlanner(picking(), scheduler, jobs.PlannerSettings{MaxQueued: 1, RetryAfter: time.Hour})).PlanNext(t.Context()); err != nil {
		t.Fatalf("PlanNext: %v", err)
	}

	if len(scheduler.scheduled) != 0 {
		t.Errorf("scheduled = %v, want none", scheduler.scheduled)
	}
}

func TestPlanner_ReportsAFailedPickOrSchedule(t *testing.T) {
	pickErr := errors.New("db down")
	pickFails := memory.NewUpgradeState(downloadtest.FixedNow)
	pickFails.PickCandidates(nil, pickErr)
	if err := mustPlan(t)(jobs.NewReplacementPlanner(pickFails, &recordingScheduler{}, jobs.PlannerSettings{MaxQueued: 1, RetryAfter: time.Hour})).PlanNext(t.Context()); !errors.Is(err, pickErr) {
		t.Errorf("PlanNext with a failing pick = %v, want the pick error", err)
	}

	scheduleErr := errors.New("paused")
	picks := picking(core.UpgradeCandidate{TrackID: ids.NewTrackId()})
	if err := mustPlan(t)(jobs.NewReplacementPlanner(picks, &recordingScheduler{err: scheduleErr}, jobs.PlannerSettings{MaxQueued: 1, RetryAfter: time.Hour})).PlanNext(t.Context()); !errors.Is(err, scheduleErr) {
		t.Errorf("PlanNext with a failing schedule = %v, want the schedule error", err)
	}
}

func TestPlanner_ASchedulerThatIsPausedIsNotAnError(t *testing.T) {
	picks := picking(core.UpgradeCandidate{TrackID: ids.NewTrackId()})
	scheduler := &recordingScheduler{refuse: core.SchedulePaused}

	if err := mustPlan(t)(jobs.NewReplacementPlanner(picks, scheduler, jobs.PlannerSettings{MaxQueued: 1, RetryAfter: time.Hour})).PlanNext(t.Context()); err != nil {
		t.Errorf("PlanNext while paused = %v, want nil: a paused lane is not a failing job", err)
	}
}

func TestInterval_SpreadsTheHourlyBudgetEvenly(t *testing.T) {
	cases := map[int]time.Duration{1: time.Hour, 30: 2 * time.Minute, 3600: time.Second, 0: time.Hour}
	for perHour, want := range cases {
		if got := jobs.PlanInterval(perHour); got != want {
			t.Errorf("Interval(%d) = %s, want %s", perHour, got, want)
		}
	}
}

func TestPlanner_ATrackWithAJobInFlightIsSkippedNotAFailure(t *testing.T) {
	picks := picking(core.UpgradeCandidate{TrackID: ids.NewTrackId()})
	scheduler := &recordingScheduler{refuse: core.ScheduleJobInFlight}

	if err := mustPlan(t)(jobs.NewReplacementPlanner(picks, scheduler, jobs.PlannerSettings{MaxQueued: 1, RetryAfter: time.Hour})).PlanNext(t.Context()); err != nil {
		t.Errorf("PlanNext with a job in flight = %v, want nil: the batch goes on", err)
	}
}

func TestPlanner_RescuingLowBitrateAsksTheStoreForTheFloor(t *testing.T) {
	store := picking()

	if err := mustPlan(t)(jobs.NewReplacementPlanner(store, &recordingScheduler{}, jobs.PlannerSettings{MaxQueued: 2, RetryAfter: 6 * time.Hour, LowBitrateFloorKbps: 112})).PlanNext(t.Context()); err != nil {
		t.Fatalf("PlanNext: %v", err)
	}

	want := core.UpgradeSelection{Limit: 1, Generation: core.PipelineGeneration, RetryAfter: 6 * time.Hour, MaxQueued: 2, LowBitrateFloorKbps: 112}
	if !reflect.DeepEqual(store.LastSelection(), want) {
		t.Errorf("selection = %+v, want %+v", store.LastSelection(), want)
	}
}

func TestPlanner_ASchedulerThatIsShuttingDownIsReportedWithItsTrack(t *testing.T) {
	track := ids.NewTrackId()
	picks := picking(core.UpgradeCandidate{TrackID: track})
	scheduler := &recordingScheduler{refuse: core.ScheduleShuttingDown}

	err := mustPlan(t)(jobs.NewReplacementPlanner(picks, scheduler, jobs.PlannerSettings{MaxQueued: 1, RetryAfter: time.Hour})).PlanNext(t.Context())

	if err == nil || !strings.Contains(err.Error(), track.String()) || !strings.Contains(err.Error(), "shutting down") {
		t.Errorf("PlanNext while shutting down = %v, want an error naming track %s and the shutdown", err, track)
	}
}

func TestPlanner_ADeletedTrackIsSkippedAndTheRestAreScheduled(t *testing.T) {
	gone, kept := ids.NewTrackId(), ids.NewTrackId()
	picks := picking(core.UpgradeCandidate{TrackID: gone}, core.UpgradeCandidate{TrackID: kept})
	scheduler := &recordingScheduler{missing: gone}

	var err error
	logged := pruneLogs(t, func() {
		err = mustPlan(t)(jobs.NewReplacementPlanner(picks, scheduler, jobs.PlannerSettings{MaxQueued: 1, RetryAfter: time.Hour})).PlanNext(t.Context())
	})

	if err != nil || len(scheduler.scheduled) != 2 || scheduler.scheduled[1] != kept {
		t.Errorf("PlanNext = %v after asking for %v, want nil and the kept track %s asked for too", err, scheduler.scheduled, kept)
	}
	if !strings.Contains(logged, "level=INFO msg=acquisition.upgrade_skipped_track_missing track_id="+gone.String()) {
		t.Errorf("logged %q, want the skipped track %s at info", logged, gone)
	}
}
