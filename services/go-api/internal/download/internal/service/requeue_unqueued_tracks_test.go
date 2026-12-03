package service_test

import (
	"altune/go-api/internal/download/internal/domain"
	"altune/go-api/internal/download/internal/service"
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/ids"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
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
	scheduled []ids.TrackId
	refuse    map[ids.TrackId]error
}

func (s *requeueScheduler) Schedule(_ context.Context, _ ids.UserId, trackID ids.TrackId, _ string) error {
	if err := s.refuse[trackID]; err != nil {
		return err
	}
	s.scheduled = append(s.scheduled, trackID)
	return nil
}

func unqueuedTrack() domain.UnqueuedTrack {
	return domain.UnqueuedTrack{TrackID: ids.NewTrackId(), UserID: ids.NewUserId(uuid.New())}
}

func TestRequeueUnqueuedTracks_AsksForTracksStartedBeforeTheGraceAndSchedulesEach(t *testing.T) {
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	first, second := unqueuedTrack(), unqueuedTrack()
	finder := &scriptedFinder{found: []domain.UnqueuedTrack{first, second}}
	scheduler := &requeueScheduler{}

	err := service.RequeueUnqueuedTracks(finder, scheduler, func() time.Time { return now })(context.Background())
	if err != nil {
		t.Fatalf("run = %v, want nil", err)
	}
	if want := now.Add(-domain.UnqueuedGrace); !finder.gotBefore.Equal(want) || finder.gotLimit != domain.UnqueuedBatch {
		t.Errorf("find asked for before %v limit %d, want before %v limit %d", finder.gotBefore, finder.gotLimit, want, domain.UnqueuedBatch)
	}
	if len(scheduler.scheduled) != 2 || scheduler.scheduled[0] != first.TrackID || scheduler.scheduled[1] != second.TrackID {
		t.Errorf("scheduled = %v, want both tracks in order", scheduler.scheduled)
	}
}

func TestRequeueUnqueuedTracks_AFailedScheduleDoesNotStopTheRestAndIsReported(t *testing.T) {
	refused, accepted := unqueuedTrack(), unqueuedTrack()
	boom := errors.New("queue unavailable")
	finder := &scriptedFinder{found: []domain.UnqueuedTrack{refused, accepted}}
	scheduler := &requeueScheduler{refuse: map[ids.TrackId]error{refused.TrackID: boom}}

	err := service.RequeueUnqueuedTracks(finder, scheduler, clock.Now)(context.Background())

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
	scheduler := &requeueScheduler{refuse: map[ids.TrackId]error{first.TrackID: domain.ErrAcquisitionPaused, second.TrackID: domain.ErrAcquisitionPaused}}

	err := service.RequeueUnqueuedTracks(finder, scheduler, clock.Now)(context.Background())

	if err != nil || len(scheduler.scheduled) != 0 {
		t.Errorf("run = %v, scheduled = %v, want no error and nothing scheduled while paused", err, scheduler.scheduled)
	}
}

func TestRequeueUnqueuedTracks_AFindFailureIsReportedAndSchedulesNothing(t *testing.T) {
	boom := errors.New("database down")
	scheduler := &requeueScheduler{}

	err := service.RequeueUnqueuedTracks(&scriptedFinder{err: boom}, scheduler, clock.Now)(context.Background())

	if !errors.Is(err, boom) || len(scheduler.scheduled) != 0 {
		t.Errorf("run = %v, scheduled = %v, want the find failure and nothing scheduled", err, scheduler.scheduled)
	}
}
