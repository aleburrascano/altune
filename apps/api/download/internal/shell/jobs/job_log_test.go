package jobs_test

import (
	"altune/api/download/internal/core"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"context"
	"testing"
	"testing/synctest"
	"time"
)

const acquireTakes = 2 * time.Second

type slowAcquirer struct{ finish chan struct{} }

func (a slowAcquirer) Execute(ctx context.Context, job core.AcquisitionJob) error {
	select {
	case <-a.finish:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (slowAcquirer) ExecuteReplace(context.Context, core.AcquisitionJob) error {
	return nil
}

func (slowAcquirer) RefuseQueued(context.Context, core.AcquisitionJob) {}

func TestStatus_ARunningJobReportsTheTimeSinceItWasScheduled(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		acquirer := &holdingAcquirer{release: make(chan struct{})}
		scheduler := newTestScheduler(t, acquirer, 1, clock.Now)
		defer scheduler.Shutdown(t.Context())
		defer close(acquirer.release)
		track := ids.NewTrackId()
		if outcome, err := scheduler.Schedule(t.Context(), ids.NewUserId(ids.Real()), track); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("Schedule = %v, %v, want ScheduleAccepted", outcome, err)
		}
		synctest.Wait()

		time.Sleep(3 * time.Second)

		active := scheduler.Status(t.Context()).ActiveJobs
		if len(active) != 1 || active[0].TrackID != track || active[0].State != core.JobRunning {
			t.Fatalf("ActiveJobs = %+v, want the running job of %s", active, track)
		}
		if got := active[0].ElapsedMs; got != 3000 {
			t.Errorf("ElapsedMs = %d, want 3000: the time since the job was scheduled", got)
		}
	})
}

func TestStatus_AFinishedJobReportsHowLongItRan(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		acquirer := slowAcquirer{finish: make(chan struct{})}
		scheduler := newTestScheduler(t, acquirer, 1, clock.Now)
		defer scheduler.Shutdown(t.Context())
		track := ids.NewTrackId()
		if outcome, err := scheduler.Schedule(t.Context(), ids.NewUserId(ids.Real()), track); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("Schedule = %v, %v, want ScheduleAccepted", outcome, err)
		}
		synctest.Wait()

		time.Sleep(acquireTakes)
		close(acquirer.finish)
		synctest.Wait()

		status := scheduler.Status(t.Context())
		if len(status.Recent) != 1 || status.Recent[0].TrackID != track || status.Recent[0].State != core.JobSucceeded {
			t.Fatalf("Recent = %+v, want the succeeded job of %s", status.Recent, track)
		}
		if got := status.Recent[0].ElapsedMs; got != acquireTakes.Milliseconds() {
			t.Errorf("ElapsedMs = %d, want %d: how long the acquire ran", got, acquireTakes.Milliseconds())
		}
		if status.Succeeded != 1 || len(status.ActiveJobs) != 0 {
			t.Errorf("Succeeded = %d, ActiveJobs = %+v, want 1 and none", status.Succeeded, status.ActiveJobs)
		}
	})
}
