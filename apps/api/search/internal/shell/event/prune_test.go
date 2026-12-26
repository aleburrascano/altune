package event_test

import (
	shellevent "altune/api/search/internal/shell/event"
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

type scriptedPruner struct {
	seen   []time.Time
	pruned int64
	err    error
}

func (p *scriptedPruner) PruneEvents(_ context.Context, now time.Time) (int64, error) {
	p.seen = append(p.seen, now)
	return p.pruned, p.err
}

func TestPrune_ThePruneIsGivenTheClocksInstantInUTC(t *testing.T) {
	pruner := &scriptedPruner{}

	if err := shellevent.Prune(pruner, atTestNow)(t.Context()); err != nil {
		t.Fatalf("run error = %v, want nil", err)
	}

	if len(pruner.seen) != 1 || !pruner.seen[0].Equal(testNow) || pruner.seen[0].Location() != time.UTC {
		t.Errorf("pruner was given %v, want once %v in UTC", pruner.seen, testNow.UTC())
	}
}

func TestPrune_ReturnsTheFailureNamedAndLogsNothing(t *testing.T) {
	boom := errors.New("boom")
	var err error

	logged := logsOf(t, func() { err = shellevent.Prune(&scriptedPruner{err: boom}, atTestNow)(t.Context()) })

	if !errors.Is(err, boom) || err.Error() != "prune discovery events: boom" {
		t.Errorf("run error = %v, want %q so the job runner logs it once", err, "prune discovery events: boom")
	}
	if logged != "" {
		t.Errorf("logged %q, want nothing: the job runner logs the failure", logged)
	}
}

func TestPrune_LogsTheCountOnlyWhenRowsWereRemoved(t *testing.T) {
	cases := []struct {
		name    string
		pruned  int64
		wantLog string
	}{
		{"rows removed", 2, `level=INFO msg="discovery events pruned" rows=2` + "\n"},
		{"nothing removed", 0, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var err error
			logged := logsOf(t, func() { err = shellevent.Prune(&scriptedPruner{pruned: tc.pruned}, atTestNow)(t.Context()) })

			if err != nil {
				t.Fatalf("run error = %v, want nil", err)
			}
			if logged != tc.wantLog {
				t.Errorf("logged %q, want %q", logged, tc.wantLog)
			}
		})
	}
}
