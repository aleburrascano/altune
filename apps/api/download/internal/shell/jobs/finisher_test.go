package jobs_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/core"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/ids"
	"context"
	"testing"
	"testing/synctest"
	"time"
)

type retryingAcquirer struct{}

func (retryingAcquirer) Execute(context.Context, core.AcquisitionJob) error {
	return pipeline.ErrAcquisitionRetryable
}

func (retryingAcquirer) ExecuteReplace(context.Context, core.AcquisitionJob) error {
	return pipeline.ErrAcquisitionRetryable
}

func (retryingAcquirer) RefuseQueued(context.Context, core.AcquisitionJob) error {
	return pipeline.ErrAcquisitionRetryable
}

func backoffAfterRun(t *testing.T, run int) time.Duration {
	t.Helper()
	var delay time.Duration
	synctest.Test(t, func(t *testing.T) {
		track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: ids.NewUserId(ids.Real()), Title: "Song", Artist: "Artist", Album: "Album"})
		outcome := oneJob{acquirer: retryingAcquirer{}, track: track, run: &run}.outcome(t)
		if !outcome.released {
			t.Fatalf("run %d: outcome = %+v, want a retryable job released", run, outcome)
		}
		delay = outcome.delay
	})
	return delay
}

func TestRetryBackoff_IsClampedAtTheAttemptCap(t *testing.T) {
	const ceiling = 8 * time.Minute
	for run := 1; run <= 100; run++ {
		got := backoffAfterRun(t, run)
		if got <= 0 || got > ceiling {
			t.Fatalf("backoff after run %d = %v, want within (0, %v]", run, got, ceiling)
		}
	}
	want := []time.Duration{30 * time.Second, 2 * time.Minute, 8 * time.Minute}
	for i, w := range want {
		if got := backoffAfterRun(t, i+1); got != w {
			t.Errorf("backoff after run %d = %v, want %v", i+1, got, w)
		}
	}
}

func TestRetryBackoff_PastTheCapWaitsExactlyAsLongAsAtTheCap(t *testing.T) {
	for _, run := range []int{4, 15, 16, 17, 33, 64, 65, 100, 1 << 20, int(^uint(0) >> 1)} {
		if got := backoffAfterRun(t, run); got != 8*time.Minute {
			t.Errorf("backoff after run %d = %v, want 8m0s", run, got)
		}
	}
}

func TestRetryBackoff_ANonPositiveRunWaitsThePositiveFirstDelay(t *testing.T) {
	for _, run := range []int{0, -1, -64, -int(^uint(0)>>1) - 1} {
		if got := backoffAfterRun(t, run); got != 30*time.Second {
			t.Errorf("backoff after run %d = %v, want 30s", run, got)
		}
	}
}
