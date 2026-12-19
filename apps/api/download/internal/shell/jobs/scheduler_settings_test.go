package jobs_test

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/shell/jobs"
	"altune/api/shared/clock"
	"altune/api/shared/errtest"
	"altune/api/shared/logging"
	"altune/api/shared/timingtest"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func startVerifiedScheduler(t *testing.T, v core.Verification) {
	t.Helper()
	scheduler := newTestScheduler(t, outcomeAcquirer{}, withTestToolsPresent(v))
	t.Cleanup(func() { scheduler.Shutdown(timingtest.CleanupContext(t)) })
}

func TestNewBackgroundAcquisitionScheduler_LogsVerificationDegradedOrArmed(t *testing.T) {
	cases := []struct {
		name         string
		verification core.Verification
		wantLevel    string
		wantMsg      string
	}{
		{"not fully armed warns", core.Verification{Ffprobe: true}, "WARN", "acquisition.verification_degraded"},
		{"fully armed informs", core.Verification{Ffprobe: true, Ffmpeg: true, Fpcalc: true, Downloader: true}, "INFO", "acquisition.verification_armed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				logs := logging.CaptureJSON(t, slog.LevelDebug)

				startVerifiedScheduler(t, tc.verification)

				var record struct {
					Level string `json:"level"`
					Msg   string `json:"msg"`
				}
				if err := json.Unmarshal([]byte(logs.String()), &record); err != nil {
					t.Fatalf("expected exactly one JSON log line, got %q: %v", logs.String(), err)
				}
				if record.Level != tc.wantLevel || record.Msg != tc.wantMsg {
					t.Errorf("log = %s %s, want %s %s", record.Level, record.Msg, tc.wantLevel, tc.wantMsg)
				}
			})
		})
	}
}

func TestNewBackgroundAcquisitionScheduler_TheDegradedLogNamesEachTool(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		logs := logging.CaptureJSON(t, slog.LevelDebug)

		startVerifiedScheduler(t, core.Verification{Downloader: true})

		var record map[string]any
		if err := json.Unmarshal([]byte(logs.String()), &record); err != nil {
			t.Fatalf("expected exactly one JSON log line, got %q: %v", logs.String(), err)
		}
		for tool, want := range map[string]bool{"ffprobe": false, "ffmpeg": false, "fpcalc": false, "yt_dlp": true} {
			if record[tool] != want {
				t.Errorf("%s = %v, want %v", tool, record[tool], want)
			}
		}
	})
}

func TestNewBackgroundAcquisitionScheduler_NamesFingerprintLookupsUnverified(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		logs := logging.CaptureJSON(t, slog.LevelDebug)

		startVerifiedScheduler(t, core.Verification{Ffprobe: true, Ffmpeg: true, Fpcalc: true, Downloader: true})

		var record struct {
			FingerprintLookup string `json:"fingerprint_lookup"`
		}
		if err := json.Unmarshal([]byte(logs.String()), &record); err != nil {
			t.Fatalf("expected exactly one JSON log line, got %q: %v", logs.String(), err)
		}
		if !strings.Contains(record.FingerprintLookup, "unverified") {
			t.Errorf("fingerprint_lookup = %q, want it to say unverified", record.FingerprintLookup)
		}
	})
}

func TestNewBackgroundAcquisitionScheduler_RefusesSettingsWithoutAWorker(t *testing.T) {
	for _, workers := range []int{0, -1} {
		scheduler, err := jobs.NewBackgroundAcquisitionScheduler(t.Context(), outcomeAcquirer{}, testSchedulerPorts(), jobs.SchedulerSettings{Workers: workers})

		if scheduler != nil {
			scheduler.Shutdown(timingtest.CleanupContext(t))
		}
		if !errors.Is(err, jobs.ErrWorkersBelowOne) {
			t.Errorf("workers %d: error = %v, want ErrWorkersBelowOne", workers, err)
		}
	}
}

type leaseNotingQueue struct {
	*memJobQueue
	lease atomic.Int64
}

func (q *leaseNotingQueue) Claim(ctx context.Context, lease time.Duration) (core.Job, error) {
	q.lease.Store(int64(lease))
	return errtest.SurfaceValue(q.memJobQueue.Claim(ctx, lease))
}

func TestNewBackgroundAcquisitionScheduler_ASettingThatIsNotPositiveTakesItsDefault(t *testing.T) {
	for name, given := range map[string]time.Duration{"unset": 0, "negative": -time.Second} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var drain, beat, poll atomic.Int64
				queue := &leaseNotingQueue{memJobQueue: newMemJobQueue(make(chan struct{}, 1))}
				noting := schedulerPortsOption(func(wiring *jobs.SchedulerPorts) {
					wiring.Timer = func(d time.Duration) (<-chan time.Time, func() bool) { poll.Store(int64(d)); return clock.NewTimer(d) }
					wiring.Ticker = func(d time.Duration) (<-chan time.Time, func()) { beat.Store(int64(d)); return clock.NewTicker(d) }
					wiring.Timeout = func(ctx context.Context, d time.Duration, cause error) (context.Context, context.CancelFunc) {
						drain.Store(int64(d))
						return clock.NewTimeout(ctx, d, cause)
					}
				})
				scheduler := newTestScheduler(t, outcomeAcquirer{}, withTestQueue(queue), noting,
					withTestDrainBudget(given), withTestLeaseDuration(given), withTestHeartbeatInterval(given), withTestPollInterval(given))

				finishOneJob(t, scheduler, time.Sleep)
				synctest.Wait()
				scheduler.Shutdown(t.Context())

				got := []time.Duration{time.Duration(drain.Load()), time.Duration(queue.lease.Load()), time.Duration(beat.Load()), time.Duration(poll.Load())}
				if want := []time.Duration{time.Minute, 2 * time.Minute, 30 * time.Second, 5 * time.Second}; !slices.Equal(got, want) {
					t.Errorf("drain, lease, heartbeat and poll = %v, want %v", got, want)
				}
			})
		})
	}
}
