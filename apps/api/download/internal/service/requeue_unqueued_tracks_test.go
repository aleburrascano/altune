package service_test

import (
	"altune/api/download/internal/domain"
	"altune/api/download/internal/service"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"context"
	"errors"
	"testing"
	"time"
)

type scriptedFinder struct {
	found     []domain.UnqueuedTrack
	err       error
	gotBefore time.Time
	gotLimit  int
}

func (f *scriptedFinder) FindUnqueued(_ context.Context, startedBefore time.Time, limit int) ([]domain.UnqueuedTrack, error) {
	f.gotBefore, f.gotLimit = startedBefore, limit
	return f.found, f.err
}

type requeueScheduler struct {
	calls     int
	scheduled []ids.TrackId
	refuse    map[ids.TrackId]error
	err       error
}

func (s *requeueScheduler) ScheduleAll(_ context.Context, tracks []domain.UnqueuedTrack) (map[ids.TrackId]error, error) {
	s.calls++
	if s.err != nil {
		return nil, s.err
	}
	for _, track := range tracks {
		if s.refuse[track.TrackID] == nil {
			s.scheduled = append(s.scheduled, track.TrackID)
		}
	}
	return s.refuse, nil
}

func unqueuedTrack() domain.UnqueuedTrack {
	return domain.UnqueuedTrack{TrackID: ids.NewTrackId(), UserID: ids.NewUserId(ids.Real())}
}

func TestRequeueUnqueuedTracks_AsksForTracksStartedBeforeTheGraceAndSchedulesThemInOneCall(t *testing.T) {
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	first, second := unqueuedTrack(), unqueuedTrack()
	finder := &scriptedFinder{found: []domain.UnqueuedTrack{first, second}}
	scheduler := &requeueScheduler{}

	err := service.RequeueUnqueuedTracks(finder, scheduler, func() time.Time { return now })(t.Context())
	if err != nil {
		t.Fatalf("run = %v, want nil", err)
	}
	if want := now.Add(-domain.UnqueuedGrace); !finder.gotBefore.Equal(want) || finder.gotLimit != domain.UnqueuedBatch {
		t.Errorf("find asked for before %v limit %d, want before %v limit %d", finder.gotBefore, finder.gotLimit, want, domain.UnqueuedBatch)
	}
	if scheduler.calls != 1 {
		t.Errorf("ScheduleAll ran %d times for one tick, want once", scheduler.calls)
	}
	if len(scheduler.scheduled) != 2 || scheduler.scheduled[0] != first.TrackID || scheduler.scheduled[1] != second.TrackID {
		t.Errorf("scheduled = %v, want both tracks in order", scheduler.scheduled)
	}
}

func TestRequeueUnqueuedTracks_ARefusedTrackDoesNotStopTheRestAndIsReported(t *testing.T) {
	refused, accepted := unqueuedTrack(), unqueuedTrack()
	boom := errors.New("queue unavailable")
	finder := &scriptedFinder{found: []domain.UnqueuedTrack{refused, accepted}}
	scheduler := &requeueScheduler{refuse: map[ids.TrackId]error{refused.TrackID: boom}}

	err := service.RequeueUnqueuedTracks(finder, scheduler, clock.Now)(t.Context())

	if !errors.Is(err, boom) {
		t.Errorf("run = %v, want the schedule failure", err)
	}
	if len(scheduler.scheduled) != 1 || scheduler.scheduled[0] != accepted.TrackID {
		t.Errorf("scheduled = %v, want the second track still scheduled", scheduler.scheduled)
	}
}

func TestRequeueUnqueuedTracks_APausedSchedulerEndsTheTickWithoutAnError(t *testing.T) {
	first, second := unqueuedTrack(), unqueuedTrack()
	finder := &scriptedFinder{found: []domain.UnqueuedTrack{first, second}}
	scheduler := &requeueScheduler{err: domain.ErrAcquisitionPaused}

	err := service.RequeueUnqueuedTracks(finder, scheduler, clock.Now)(t.Context())

	if err != nil || len(scheduler.scheduled) != 0 {
		t.Errorf("run = %v, scheduled = %v, want no error and nothing scheduled while paused", err, scheduler.scheduled)
	}
}

func TestRequeueUnqueuedTracks_AFailedBatchIsReported(t *testing.T) {
	boom := errors.New("queue unavailable")
	finder := &scriptedFinder{found: []domain.UnqueuedTrack{unqueuedTrack()}}

	err := service.RequeueUnqueuedTracks(finder, &requeueScheduler{err: boom}, clock.Now)(t.Context())

	if !errors.Is(err, boom) {
		t.Errorf("run = %v, want the batch failure so the next tick is seen to retry", err)
	}
}

func TestRequeueUnqueuedTracks_AnEmptyFindSchedulesNothing(t *testing.T) {
	scheduler := &requeueScheduler{}

	err := service.RequeueUnqueuedTracks(&scriptedFinder{}, scheduler, clock.Now)(t.Context())

	if err != nil || scheduler.calls != 0 {
		t.Errorf("run = %v with %d ScheduleAll calls, want neither an error nor a call", err, scheduler.calls)
	}
}

func TestRequeueUnqueuedTracks_AFindFailureIsReportedAndSchedulesNothing(t *testing.T) {
	boom := errors.New("database down")
	scheduler := &requeueScheduler{}

	err := service.RequeueUnqueuedTracks(&scriptedFinder{err: boom}, scheduler, clock.Now)(t.Context())

	if !errors.Is(err, boom) || len(scheduler.scheduled) != 0 {
		t.Errorf("run = %v, scheduled = %v, want the find failure and nothing scheduled", err, scheduler.scheduled)
	}
}
