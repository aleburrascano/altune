package jobs_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/core"
	"altune/api/download/internal/shell/jobs"
	"altune/api/shared/ids"
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

type scriptedFinder struct {
	found     []core.UnqueuedTrack
	err       error
	gotBefore time.Time
	gotLimit  int
}

func (f *scriptedFinder) FindUnqueued(_ context.Context, startedBefore time.Time, limit int) ([]core.UnqueuedTrack, error) {
	f.gotBefore, f.gotLimit = startedBefore, limit
	return f.found, f.err
}

type requeueScheduler struct {
	calls     int
	scheduled []ids.TrackId
	failed    map[ids.TrackId]error
	refused   map[ids.TrackId]core.ScheduleOutcome
	closed    core.ScheduleOutcome
	err       error
}

func (s *requeueScheduler) ScheduleAll(_ context.Context, tracks []core.UnqueuedTrack) (core.BatchSchedule, error) {
	s.calls++
	if s.err != nil {
		return core.BatchSchedule{}, s.err
	}
	if s.closed != 0 {
		return core.BatchSchedule{Outcome: s.closed}, nil
	}
	for _, track := range tracks {
		if s.failed[track.TrackID] == nil && s.refused[track.TrackID] == 0 {
			s.scheduled = append(s.scheduled, track.TrackID)
		}
	}
	return core.BatchSchedule{Outcome: core.ScheduleAccepted, Refused: s.refused, Failed: s.failed}, nil
}

func unqueuedTrack() core.UnqueuedTrack {
	return core.UnqueuedTrack{TrackID: ids.NewTrackId(), UserID: ids.NewUserId(ids.Real())}
}

func TestRequeueUnqueuedTracks_AsksForTracksStartedBeforeTheGraceAndSchedulesThemInOneCall(t *testing.T) {
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	first, second := unqueuedTrack(), unqueuedTrack()
	finder := &scriptedFinder{found: []core.UnqueuedTrack{first, second}}
	scheduler := &requeueScheduler{}

	err := jobs.RequeueUnqueuedTracks(finder, scheduler, func() time.Time { return now })(t.Context())
	if err != nil {
		t.Fatalf("run = %v, want nil", err)
	}
	if want := now.Add(-core.UnqueuedGrace); !finder.gotBefore.Equal(want) || finder.gotLimit != core.UnqueuedBatch {
		t.Errorf("find asked for before %v limit %d, want before %v limit %d", finder.gotBefore, finder.gotLimit, want, core.UnqueuedBatch)
	}
	if scheduler.calls != 1 {
		t.Errorf("ScheduleAll ran %d times for one tick, want once", scheduler.calls)
	}
	if len(scheduler.scheduled) != 2 || scheduler.scheduled[0] != first.TrackID || scheduler.scheduled[1] != second.TrackID {
		t.Errorf("scheduled = %v, want both tracks in order", scheduler.scheduled)
	}
}

func TestRequeueUnqueuedTracks_AFailedTrackDoesNotStopTheRestAndIsReported(t *testing.T) {
	failed, accepted := unqueuedTrack(), unqueuedTrack()
	boom := errors.New("queue unavailable")
	finder := &scriptedFinder{found: []core.UnqueuedTrack{failed, accepted}}
	scheduler := &requeueScheduler{failed: map[ids.TrackId]error{failed.TrackID: boom}}

	err := jobs.RequeueUnqueuedTracks(finder, scheduler, downloadtest.FixedNow)(t.Context())

	if !errors.Is(err, boom) {
		t.Errorf("run = %v, want the schedule error", err)
	}
	if len(scheduler.scheduled) != 1 || scheduler.scheduled[0] != accepted.TrackID {
		t.Errorf("scheduled = %v, want the second track still scheduled", scheduler.scheduled)
	}
}

func TestRequeueUnqueuedTracks_ATrackWithAJobInFlightIsReportedAndTheRestAreScheduled(t *testing.T) {
	inFlight, accepted := unqueuedTrack(), unqueuedTrack()
	finder := &scriptedFinder{found: []core.UnqueuedTrack{inFlight, accepted}}
	scheduler := &requeueScheduler{refused: map[ids.TrackId]core.ScheduleOutcome{inFlight.TrackID: core.ScheduleJobInFlight}}

	err := jobs.RequeueUnqueuedTracks(finder, scheduler, downloadtest.FixedNow)(t.Context())

	if err == nil || !strings.Contains(err.Error(), inFlight.TrackID.String()) || strings.Contains(err.Error(), accepted.TrackID.String()) {
		t.Errorf("run = %v, want an error naming only track %s", err, inFlight.TrackID)
	}
}

func TestRequeueUnqueuedTracks_ASchedulerThatIsShuttingDownIsReported(t *testing.T) {
	finder := &scriptedFinder{found: []core.UnqueuedTrack{unqueuedTrack()}}

	err := jobs.RequeueUnqueuedTracks(finder, &requeueScheduler{closed: core.ScheduleShuttingDown}, downloadtest.FixedNow)(t.Context())

	if err == nil || !strings.Contains(err.Error(), "shutting down") {
		t.Errorf("run = %v, want an error that says the scheduler is shutting down", err)
	}
}

func TestRequeueUnqueuedTracks_APausedSchedulerEndsTheTickWithoutAnError(t *testing.T) {
	first, second := unqueuedTrack(), unqueuedTrack()
	finder := &scriptedFinder{found: []core.UnqueuedTrack{first, second}}
	scheduler := &requeueScheduler{closed: core.SchedulePaused}

	err := jobs.RequeueUnqueuedTracks(finder, scheduler, downloadtest.FixedNow)(t.Context())

	if err != nil || len(scheduler.scheduled) != 0 {
		t.Errorf("run = %v, scheduled = %v, want no error and nothing scheduled while paused", err, scheduler.scheduled)
	}
}

func TestRequeueUnqueuedTracks_AFailedBatchIsReported(t *testing.T) {
	boom := errors.New("queue unavailable")
	finder := &scriptedFinder{found: []core.UnqueuedTrack{unqueuedTrack()}}

	err := jobs.RequeueUnqueuedTracks(finder, &requeueScheduler{err: boom}, downloadtest.FixedNow)(t.Context())

	if !errors.Is(err, boom) {
		t.Errorf("run = %v, want the batch error so the next tick is seen to retry", err)
	}
}

func TestRequeueUnqueuedTracks_AnEmptyFindSchedulesNothing(t *testing.T) {
	scheduler := &requeueScheduler{}

	err := jobs.RequeueUnqueuedTracks(&scriptedFinder{}, scheduler, downloadtest.FixedNow)(t.Context())

	if err != nil || scheduler.calls != 0 {
		t.Errorf("run = %v with %d ScheduleAll calls, want neither an error nor a call", err, scheduler.calls)
	}
}

func TestRequeueUnqueuedTracks_AFindFailureIsReportedAndSchedulesNothing(t *testing.T) {
	boom := errors.New("database down")
	scheduler := &requeueScheduler{}

	err := jobs.RequeueUnqueuedTracks(&scriptedFinder{err: boom}, scheduler, downloadtest.FixedNow)(t.Context())

	if !errors.Is(err, boom) || len(scheduler.scheduled) != 0 {
		t.Errorf("run = %v, scheduled = %v, want the find error and nothing scheduled", err, scheduler.scheduled)
	}
}

func TestRequeueUnqueuedTracks_ADeletedTrackIsSkippedAndCountedAndTheRestAreScheduled(t *testing.T) {
	gone, accepted := unqueuedTrack(), unqueuedTrack()
	finder := &scriptedFinder{found: []core.UnqueuedTrack{gone, accepted}}
	scheduler := &requeueScheduler{refused: map[ids.TrackId]core.ScheduleOutcome{gone.TrackID: core.ScheduleTrackMissing}}

	var err error
	logged := pruneLogs(t, func() { err = jobs.RequeueUnqueuedTracks(finder, scheduler, downloadtest.FixedNow)(t.Context()) })

	if err != nil || len(scheduler.scheduled) != 1 || scheduler.scheduled[0] != accepted.TrackID {
		t.Errorf("run = %v, scheduled = %v, want no error and track %s scheduled", err, scheduler.scheduled, accepted.TrackID)
	}
	for _, want := range []string{"level=INFO msg=acquisition.unqueued_tracks_requeued count=1\n", "level=INFO msg=acquisition.unqueued_tracks_missing count=1\n"} {
		if !strings.Contains(logged, want) {
			t.Errorf("logged %q, want %q", logged, want)
		}
	}
}
