package jobs_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/core"
	"altune/api/download/internal/shell/jobs"
	"altune/api/shared/clock"
	"altune/api/shared/clock/clocktest"
	"altune/api/shared/ids"
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

func blindingLights() *core.TrackSnapshot {
	return &core.TrackSnapshot{
		ID:     ids.NewTrackId(),
		UserId: ids.NewUserId(ids.Real()),
		Title:  "Blinding Lights",
		Artist: "The Weeknd",
		Album:  "After Hours",
	}
}

func failedTrack() *core.TrackSnapshot {
	track := blindingLights()
	track.Status = core.TrackFailed
	return track
}

func readyTrack() *core.TrackSnapshot {
	track := blindingLights()
	track.Status, track.Streamable = core.TrackReady, true
	return track
}

func pendingTrack() *core.TrackSnapshot {
	track := blindingLights()
	track.Status = core.TrackPending
	return track
}

func scheduleQueued() (core.ScheduleOutcome, error) { return core.ScheduleAccepted, nil }

var errNotQueued = errors.New("not queued")

func scheduleFails() (core.ScheduleOutcome, error) { return 0, errNotQueued }

type scheduleSpy struct{ calls int }

func (s *scheduleSpy) schedule() (core.ScheduleOutcome, error) {
	s.calls++
	return core.ScheduleAccepted, nil
}

func TestRetryAdmission_AdmitsTheFirstRetryOfAFailedTrack(t *testing.T) {
	spy := &scheduleSpy{}

	track := failedTrack()
	got, err := jobs.NewRetryAdmission(memory.MustNewCooldownStore(downloadtest.FixedNow, track.ID), clock.NewTimeout).Admit(t.Context(), track, spy.schedule)

	if err != nil || got.Outcome != core.AdmissionGranted || spy.calls != 1 {
		t.Fatalf("Admit = %+v, %v with %d schedules, want it granted and one schedule", got, err, spy.calls)
	}
}

func TestRetryAdmission_RefusesASecondRetryInsideTheCooldownWithoutScheduling(t *testing.T) {
	track := failedTrack()
	admission := jobs.NewRetryAdmission(memory.MustNewCooldownStore(downloadtest.FixedNow, track.ID), clock.NewTimeout)
	if got, err := admission.Admit(t.Context(), track, scheduleQueued); err != nil || got.Outcome != core.AdmissionGranted {
		t.Fatalf("first Admit = %+v, %v, want it granted", got, err)
	}
	spy := &scheduleSpy{}

	got, err := admission.Admit(t.Context(), track, spy.schedule)

	if err != nil || got.Outcome != core.AdmissionCoolingDown {
		t.Errorf("second Admit = %+v, %v, want AdmissionCoolingDown", got, err)
	}
	if spy.calls != 0 {
		t.Error("schedule ran for a retry the cooldown refused")
	}
}

func TestRetryAdmission_AdmitsAgainOnceTheOneMinuteCooldownElapsed(t *testing.T) {
	manual := clocktest.NewManual(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC))
	track := failedTrack()
	store := memory.MustNewCooldownStore(manual.Func(), track.ID)
	admission := jobs.NewRetryAdmission(store, clock.NewTimeout)
	if got, err := admission.Admit(t.Context(), track, scheduleQueued); err != nil || got.Outcome != core.AdmissionGranted {
		t.Fatalf("first Admit = %+v, %v, want it granted", got, err)
	}
	manual.Advance(time.Minute + time.Second)

	if got, err := admission.Admit(t.Context(), track, scheduleQueued); err != nil || got.Outcome != core.AdmissionGranted {
		t.Errorf("Admit after the cooldown elapsed = %+v, %v, want it granted", got, err)
	}
}

func TestRetryAdmission_AdmitsDistinctTracksIndependently(t *testing.T) {
	first, second := failedTrack(), failedTrack()
	admission := jobs.NewRetryAdmission(memory.MustNewCooldownStore(downloadtest.FixedNow, first.ID, second.ID), clock.NewTimeout)

	if got, err := admission.Admit(t.Context(), first, scheduleQueued); err != nil || got.Outcome != core.AdmissionGranted {
		t.Errorf("first track Admit = %+v, %v, want it granted", got, err)
	}
	if got, err := admission.Admit(t.Context(), second, scheduleQueued); err != nil || got.Outcome != core.AdmissionGranted {
		t.Errorf("second track Admit = %+v, %v, want it granted", got, err)
	}
}

func TestRetryAdmission_RefusesATrackThatHasNotFailed(t *testing.T) {
	cases := map[string]*core.TrackSnapshot{"pending": pendingTrack(), "ready": readyTrack(), "nil": nil}
	for name, track := range cases {
		t.Run(name, func(t *testing.T) {
			spy := &scheduleSpy{}

			got, err := jobs.NewRetryAdmission(memory.MustNewCooldownStore(downloadtest.FixedNow), clock.NewTimeout).Admit(t.Context(), track, spy.schedule)

			if err != nil || got.Outcome != core.AdmissionTrackNotFailed || spy.calls != 0 {
				t.Errorf("Admit = %+v, %v with %d schedules, want AdmissionTrackNotFailed and none", got, err, spy.calls)
			}
		})
	}
}

func TestReacquireAdmission_RefusesATrackThatIsNotStreamable(t *testing.T) {
	cases := map[string]*core.TrackSnapshot{"pending": pendingTrack(), "failed": failedTrack(), "nil": nil}
	for name, track := range cases {
		t.Run(name, func(t *testing.T) {
			spy := &scheduleSpy{}

			got, err := jobs.NewReacquireAdmission(memory.MustNewCooldownStore(downloadtest.FixedNow), clock.NewTimeout).Admit(t.Context(), track, spy.schedule)

			if err != nil || got.Outcome != core.AdmissionTrackHasNoAudio || spy.calls != 0 {
				t.Errorf("Admit = %+v, %v with %d schedules, want AdmissionTrackHasNoAudio and none", got, err, spy.calls)
			}
		})
	}
}

func TestReacquireAdmission_AdmitsAStreamableTrackOnceThenHoldsTheCooldown(t *testing.T) {
	track := readyTrack()
	admission := jobs.NewReacquireAdmission(memory.MustNewCooldownStore(downloadtest.FixedNow, track.ID), clock.NewTimeout)

	if got, err := admission.Admit(t.Context(), track, scheduleQueued); err != nil || got.Outcome != core.AdmissionGranted {
		t.Fatalf("first Admit = %+v, %v, want it granted", got, err)
	}
	if got, err := admission.Admit(t.Context(), track, scheduleQueued); err != nil || got.Outcome != core.AdmissionCoolingDown {
		t.Errorf("second Admit = %+v, %v, want AdmissionCoolingDown", got, err)
	}
}

func TestAdmission_RetryAndReacquireWindowsAreIndependent(t *testing.T) {
	track := failedTrack()
	store := memory.MustNewCooldownStore(downloadtest.FixedNow, track.ID)
	if got, err := jobs.NewRetryAdmission(store, clock.NewTimeout).Admit(t.Context(), track, scheduleQueued); err != nil || got.Outcome != core.AdmissionGranted {
		t.Fatalf("retry Admit = %+v, %v, want it granted", got, err)
	}
	track.Status, track.Streamable = core.TrackReady, true

	if got, err := jobs.NewReacquireAdmission(store, clock.NewTimeout).Admit(t.Context(), track, scheduleQueued); err != nil || got.Outcome != core.AdmissionGranted {
		t.Errorf("reacquire Admit after retry = %+v, %v, want it granted (separate kinds)", got, err)
	}
}

func TestAdmission_TheCooldownLivesInTheStoreAndSurvivesARestart(t *testing.T) {
	retryTrack, reacquireTrack := failedTrack(), readyTrack()
	store := memory.MustNewCooldownStore(downloadtest.FixedNow, retryTrack.ID, reacquireTrack.ID)
	if got, err := jobs.NewRetryAdmission(store, clock.NewTimeout).Admit(t.Context(), retryTrack, scheduleQueued); err != nil || got.Outcome != core.AdmissionGranted {
		t.Fatalf("first retry Admit = %+v, %v, want it granted", got, err)
	}
	if got, err := jobs.NewReacquireAdmission(store, clock.NewTimeout).Admit(t.Context(), reacquireTrack, scheduleQueued); err != nil || got.Outcome != core.AdmissionGranted {
		t.Fatalf("first reacquire Admit = %+v, %v, want it granted", got, err)
	}

	if got, err := jobs.NewRetryAdmission(store, clock.NewTimeout).Admit(t.Context(), retryTrack, scheduleQueued); err != nil || got.Outcome != core.AdmissionCoolingDown {
		t.Errorf("retry Admit after restart = %+v, %v, want AdmissionCoolingDown", got, err)
	}
	if got, err := jobs.NewReacquireAdmission(store, clock.NewTimeout).Admit(t.Context(), reacquireTrack, scheduleQueued); err != nil || got.Outcome != core.AdmissionCoolingDown {
		t.Errorf("reacquire Admit after restart = %+v, %v, want AdmissionCoolingDown", got, err)
	}
}

func TestRetryAdmission_AStoreErrorRefusesWithoutSchedulingAndKeepsTheCause(t *testing.T) {
	track := failedTrack()
	store := memory.MustNewCooldownStore(downloadtest.FixedNow, track.ID)
	reserveErr := fmt.Errorf("reserve cooldown: %w", &pgconn.PgError{
		Code:    "42P01",
		Message: `relation "download_cooldowns" does not exist`,
	})
	store.FailReserve(reserveErr)
	spy := &scheduleSpy{}

	_, err := jobs.NewRetryAdmission(store, clock.NewTimeout).Admit(t.Context(), track, spy.schedule)

	var pgErr *pgconn.PgError
	if !errors.Is(err, reserveErr) || !errors.As(err, &pgErr) || pgErr.Code != "42P01" {
		t.Errorf("Admit = %v, want the store error carrying SQLSTATE 42P01", err)
	}
	if spy.calls != 0 {
		t.Error("retry was scheduled although the cooldown store failed")
	}
}

func TestRetryAdmission_AFailedScheduleRefundsTheCooldownAfterTheCallerHasGone(t *testing.T) {
	track := failedTrack()
	admission := jobs.NewRetryAdmission(memory.MustNewCooldownStore(downloadtest.FixedNow, track.ID), clock.NewTimeout)
	gone, cancel := context.WithCancel(t.Context())
	cancel()

	if _, err := admission.Admit(gone, track, scheduleFails); !errors.Is(err, errNotQueued) {
		t.Fatalf("Admit with a failed schedule = %v, want the schedule error", err)
	}
	if got, err := admission.Admit(t.Context(), track, scheduleQueued); err != nil || got.Outcome != core.AdmissionGranted {
		t.Errorf("Admit after the failed schedule = %+v, %v, want it granted (cooldown refunded)", got, err)
	}
}

func TestRetryAdmission_AFailedRefundStillReturnsTheScheduleError(t *testing.T) {
	track := failedTrack()
	store := memory.MustNewCooldownStore(downloadtest.FixedNow, track.ID)
	releaseErr := errors.New("db down")
	store.FailRelease(releaseErr)

	_, err := jobs.NewRetryAdmission(store, clock.NewTimeout).Admit(t.Context(), track, scheduleFails)

	if !errors.Is(err, errNotQueued) || errors.Is(err, releaseErr) {
		t.Errorf("Admit = %v, want the schedule error, not the release error", err)
	}
	if got := store.Releases(); got != 1 {
		t.Errorf("release attempts = %d, want 1", got)
	}
}

func TestAdmission_AScheduleThatIsRefusedSaysWhyAndGivesTheCooldownBack(t *testing.T) {
	for refused, want := range map[core.ScheduleOutcome]core.AdmissionOutcome{
		core.ScheduleJobInFlight:  core.AdmissionJobInFlight,
		core.ScheduleShuttingDown: core.AdmissionShuttingDown,
		core.SchedulePaused:       core.AdmissionPaused,
	} {
		t.Run(refused.String(), func(t *testing.T) {
			track := readyTrack()
			admission := jobs.NewReacquireAdmission(memory.MustNewCooldownStore(downloadtest.FixedNow, track.ID), clock.NewTimeout)

			got, err := admission.Admit(t.Context(), track, func() (core.ScheduleOutcome, error) { return refused, nil })

			if err != nil || got != (core.Admission{Outcome: want}) {
				t.Errorf("Admit = %+v, %v, want outcome %d alone", got, err, want)
			}
			if again, err := admission.Admit(t.Context(), track, scheduleQueued); err != nil || again.Outcome != core.AdmissionGranted {
				t.Errorf("Admit after the refusal = %+v, %v, want it granted: the cooldown was given back", again, err)
			}
		})
	}
}

func TestAdmission_AnOutcomeNobodyListedIsAnError(t *testing.T) {
	track := failedTrack()
	got, err := jobs.NewRetryAdmission(memory.MustNewCooldownStore(downloadtest.FixedNow, track.ID), clock.NewTimeout).Admit(t.Context(), track, func() (core.ScheduleOutcome, error) { return 0, nil })

	if err == nil {
		t.Errorf("Admit = %+v, nil for an unlisted outcome, want an error", got)
	}
}

func TestRetryAdmission_AWaitUnderASecondIsToldAsOneSecond(t *testing.T) {
	manual := clocktest.NewManual(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC))
	track := failedTrack()
	admission := jobs.NewRetryAdmission(memory.MustNewCooldownStore(manual.Func(), track.ID), clock.NewTimeout)
	if got, err := admission.Admit(t.Context(), track, scheduleQueued); err != nil || got.Outcome != core.AdmissionGranted {
		t.Fatalf("first Admit = %+v, %v, want it granted", got, err)
	}
	manual.Advance(time.Minute - 200*time.Millisecond)

	got, err := admission.Admit(t.Context(), track, scheduleQueued)

	if want := (core.Admission{Outcome: core.AdmissionCoolingDown, RetryAfter: time.Second}); err != nil || got != want {
		t.Errorf("Admit with 200ms left = %+v, %v, want %+v", got, err, want)
	}
}

func TestRetryAdmission_ATrackDeletedBeforeEitherWriteIsAnsweredAsMissing(t *testing.T) {
	cases := map[string]struct {
		deleteFirst bool
		schedule    func() (core.ScheduleOutcome, error)
	}{
		"before the cooldown": {true, scheduleQueued},
		"before the job":      {false, func() (core.ScheduleOutcome, error) { return core.ScheduleTrackMissing, nil }},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			track := failedTrack()
			store := memory.MustNewCooldownStore(downloadtest.FixedNow, track.ID)
			if tc.deleteFirst {
				store.DeleteTrack(track.ID)
			}

			got, err := jobs.NewRetryAdmission(store, clock.NewTimeout).Admit(t.Context(), track, tc.schedule)

			if want := (core.Admission{Outcome: core.AdmissionTrackMissing}); err != nil || got != want {
				t.Errorf("Admit = %+v, %v, want %+v and no error", got, err, want)
			}
		})
	}
}
