package jobs_test

import (
	"altune/api/download/internal/shell/jobs"
	"altune/api/shared/logging"
	"context"
	"errors"
	"log/slog"
	"slices"
	"testing"
	"time"
)

func pruneLogs(t *testing.T, run func()) string {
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

var pruneNow = time.Date(2026, 11, 25, 10, 30, 0, 0, time.FixedZone("UTC+2", 2*3600))

func atPruneNow() time.Time { return pruneNow }

type recordingRetentionPruner struct {
	seen []time.Time
}

func (r *recordingRetentionPruner) Prune(_ context.Context, now time.Time) (int64, error) {
	r.seen = append(r.seen, now)
	return 0, nil
}

func TestPruneAcquisitionRows_EveryPruneIsGivenTheClocksInstantInUTC(t *testing.T) {
	outcomes, rejections, events := &recordingRetentionPruner{}, &recordingRetentionPruner{}, &recordingRetentionPruner{}

	if err := jobs.PruneAcquisitionRows(jobs.AcquisitionRows{Outcomes: outcomes, Rejections: rejections, SentEvents: events}, atPruneNow)(t.Context()); err != nil {
		t.Fatalf("run error = %v, want nil", err)
	}

	seen := slices.Concat(outcomes.seen, rejections.seen, events.seen)
	if len(seen) != 3 {
		t.Fatalf("pruners were called %d times, want 3", len(seen))
	}
	for _, got := range seen {
		if !got.Equal(pruneNow) || got.Location() != time.UTC {
			t.Errorf("pruner was given %v, want %v in UTC", got, pruneNow.UTC())
		}
	}
}

type stubRetentionPruner struct {
	pruned int64
	err    error
}

func (s stubRetentionPruner) Prune(context.Context, time.Time) (int64, error) { return s.pruned, s.err }

func TestPruneAcquisitionRows_LogsACountOnlyWhenRowsWereRemoved(t *testing.T) {
	cases := []struct {
		name                         string
		outcomes, rejections, events int64
		wantLog                      string
	}{
		{name: "rows removed", outcomes: 3, rejections: 2, events: 4, wantLog: `level=INFO msg="acquisition rows pruned" outcome_rows=3 rejection_rows=2 event_rows=4` + "\n"},
		{name: "only rejections removed", rejections: 2, wantLog: `level=INFO msg="acquisition rows pruned" outcome_rows=0 rejection_rows=2 event_rows=0` + "\n"},
		{name: "only sent events removed", events: 5, wantLog: `level=INFO msg="acquisition rows pruned" outcome_rows=0 rejection_rows=0 event_rows=5` + "\n"},
		{name: "nothing removed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var err error
			logged := pruneLogs(t, func() {
				err = jobs.PruneAcquisitionRows(jobs.AcquisitionRows{
					Outcomes: stubRetentionPruner{pruned: tc.outcomes}, Rejections: stubRetentionPruner{pruned: tc.rejections}, SentEvents: stubRetentionPruner{pruned: tc.events},
				}, atPruneNow)(t.Context())
			})

			if err != nil {
				t.Fatalf("run error = %v, want nil", err)
			}
			if logged != tc.wantLog {
				t.Errorf("logged %q, want %q", logged, tc.wantLog)
			}
		})
	}
}

func TestPruneAcquisitionRows_EachFailingPruneIsReturnedNamedAndNotLogged(t *testing.T) {
	boom := errors.New("boom")
	cases := []struct {
		name                         string
		outcomes, rejections, events stubRetentionPruner
		want                         string
	}{
		{"outcomes", stubRetentionPruner{err: boom}, stubRetentionPruner{}, stubRetentionPruner{}, "prune acquisition outcomes: boom"},
		{"rejections", stubRetentionPruner{}, stubRetentionPruner{err: boom}, stubRetentionPruner{}, "prune acquisition rejections: boom"},
		{"sent events", stubRetentionPruner{}, stubRetentionPruner{}, stubRetentionPruner{err: boom}, "prune sent pipeline events: boom"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var err error
			logged := pruneLogs(t, func() {
				err = jobs.PruneAcquisitionRows(jobs.AcquisitionRows{Outcomes: tc.outcomes, Rejections: tc.rejections, SentEvents: tc.events}, atPruneNow)(t.Context())
			})

			if !errors.Is(err, boom) || err.Error() != tc.want {
				t.Errorf("run error = %v, want %q so the job runner logs it once", err, tc.want)
			}
			if logged != "" {
				t.Errorf("logged %q, want nothing: the job runner logs the failure", logged)
			}
		})
	}
}
