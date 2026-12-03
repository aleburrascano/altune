package service_test

import (
	"altune/go-api/internal/download/internal/domain"
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/ids"
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/uuid"
)

const acquireTakes = 2 * time.Second

type slowAcquirer struct{ finish chan struct{} }

func (a slowAcquirer) Execute(ctx context.Context, job domain.AcquisitionJob) error {
	select {
	case <-a.finish:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (slowAcquirer) ExecuteReplace(context.Context, domain.AcquisitionJob) error {
	return nil
}

func (slowAcquirer) RefuseQueued(context.Context, domain.AcquisitionJob) {}

func TestStatus_ARunningJobReportsTheTimeSinceItWasScheduled(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		acquirer := &holdingAcquirer{release: make(chan struct{})}
		scheduler := newTestScheduler(acquirer, 1, clock.Now)
		defer scheduler.Shutdown(context.Background())
		defer close(acquirer.release)
		track := ids.NewTrackId()
		if err := scheduler.Schedule(context.Background(), ids.NewUserId(uuid.New()), track, ""); err != nil {
			t.Fatalf("Schedule = %v, want nil", err)
		}
		synctest.Wait()

		time.Sleep(3 * time.Second)

		active := scheduler.Status(t.Context()).ActiveJobs
		if len(active) != 1 || active[0].TrackID != domain.TrackID(track.String()) || active[0].State != domain.JobRunning {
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
		scheduler := newTestScheduler(acquirer, 1, clock.Now)
		defer scheduler.Shutdown(context.Background())
		track := ids.NewTrackId()
		if err := scheduler.Schedule(context.Background(), ids.NewUserId(uuid.New()), track, ""); err != nil {
			t.Fatalf("Schedule = %v, want nil", err)
		}
		synctest.Wait()

		time.Sleep(acquireTakes)
		close(acquirer.finish)
		synctest.Wait()

		status := scheduler.Status(t.Context())
		if len(status.Recent) != 1 || status.Recent[0].TrackID != domain.TrackID(track.String()) || status.Recent[0].State != domain.JobSucceeded {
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
