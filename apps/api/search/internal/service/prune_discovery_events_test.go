package service_test

import (
	"altune/api/search/internal/service"
	"altune/api/shared/logging"
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"
)

func logsOf(t *testing.T, run func()) string {
	t.Helper()
	buf := &logging.Capture{}
	logging.UseHandler(t, slog.NewTextHandler(buf, &slog.HandlerOptions{Level: slog.LevelInfo, ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
		if len(groups) == 0 && a.Key == slog.TimeKey {
			return slog.Attr{}
		}
		return a
	}}))
	run()
	return buf.String()
}

var testNow = time.Date(2026, 11, 25, 10, 30, 0, 0, time.FixedZone("UTC+2", 2*3600))

func atTestNow() time.Time { return testNow }

type timeRecordingPruner struct {
	seen []time.Time
}

func (r *timeRecordingPruner) PruneDiscographyObserved(_ context.Context, now time.Time) (int64, error) {
	r.seen = append(r.seen, now)
	return 0, nil
}

func (r *timeRecordingPruner) PruneEvents(_ context.Context, now time.Time) (int64, error) {
	r.seen = append(r.seen, now)
	return 0, nil
}

func TestPruneDiscoveryEvents_BothPrunesAreGivenTheClocksInstantInUTC(t *testing.T) {
	pruner := &timeRecordingPruner{}

	if err := service.PruneDiscoveryEvents(pruner, atTestNow)(t.Context()); err != nil {
		t.Fatalf("run error = %v, want nil", err)
	}

	if len(pruner.seen) != 2 {
		t.Fatalf("pruners were called %d times, want 2", len(pruner.seen))
	}
	for _, got := range pruner.seen {
		if !got.Equal(testNow) || got.Location() != time.UTC {
			t.Errorf("pruner was given %v, want %v in UTC", got, testNow.UTC())
		}
	}
}

type failingPruner struct {
	discographyErr, evtErr error
}

func (f failingPruner) PruneDiscographyObserved(context.Context, time.Time) (int64, error) {
	return 0, f.discographyErr
}

func (f failingPruner) PruneEvents(context.Context, time.Time) (int64, error) {
	return 0, f.evtErr
}

func TestPruneDiscoveryEvents_ReturnsTheFailureNamedAndLogsNothingOnEachFailurePath(t *testing.T) {
	boom := errors.New("boom")
	cases := []struct {
		name    string
		pruner  failingPruner
		wantErr string
	}{
		{name: "discography prune fails", pruner: failingPruner{discographyErr: boom}, wantErr: "prune discography events: boom"},
		{name: "event prune fails", pruner: failingPruner{evtErr: boom}, wantErr: "prune discovery events: boom"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var err error
			logged := logsOf(t, func() { err = service.PruneDiscoveryEvents(tc.pruner, atTestNow)(t.Context()) })

			if !errors.Is(err, boom) || err.Error() != tc.wantErr {
				t.Errorf("run error = %v, want %q so the job runner logs it once", err, tc.wantErr)
			}
			if logged != "" {
				t.Errorf("logged %q, want nothing: the job runner logs the failure", logged)
			}
		})
	}
}

type countedPruner struct {
	discography, other int64
}

func (c countedPruner) PruneDiscographyObserved(context.Context, time.Time) (int64, error) {
	return c.discography, nil
}

func (c countedPruner) PruneEvents(context.Context, time.Time) (int64, error) {
	return c.other, nil
}

func TestPruneDiscoveryEvents_LogsBothCountsOnlyWhenRowsWereRemoved(t *testing.T) {
	cases := []struct {
		name    string
		pruner  countedPruner
		wantLog string
	}{
		{"both kinds removed", countedPruner{discography: 3, other: 2}, `level=INFO msg="discovery events pruned" discography_rows=3 other_rows=2` + "\n"},
		{"only other events removed", countedPruner{other: 2}, `level=INFO msg="discovery events pruned" discography_rows=0 other_rows=2` + "\n"},
		{"nothing removed", countedPruner{}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var err error
			logged := logsOf(t, func() { err = service.PruneDiscoveryEvents(tc.pruner, atTestNow)(t.Context()) })

			if err != nil {
				t.Fatalf("run error = %v, want nil", err)
			}
			if logged != tc.wantLog {
				t.Errorf("logged %q, want %q", logged, tc.wantLog)
			}
		})
	}
}
