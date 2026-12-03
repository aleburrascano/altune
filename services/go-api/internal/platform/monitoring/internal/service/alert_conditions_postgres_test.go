package service_test

import (
	"altune/go-api/internal/platform/monitoring/internal/domain"
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

type fakePostgresHealth struct {
	health domain.PostgresHealth
	err    error
	reads  int
}

func (f *fakePostgresHealth) PostgresHealth(context.Context) (domain.PostgresHealth, error) {
	f.reads++
	return f.health, f.err
}

func postgresCondition(t *testing.T, reader *fakePostgresHealth, key string) domain.Condition {
	t.Helper()
	s := sources()
	s.PostgresHealth = reader
	return condition(t, s, key)
}

func TestPostgresAlerts_FireAtTheThresholdAndNotBelowIt(t *testing.T) {
	const mib = 1 << 20
	cases := []struct {
		name      string
		key       string
		health    domain.PostgresHealth
		wantFires bool
	}{
		{"pg_wal at the 512 MiB ceiling", "postgres_wal_size", domain.PostgresHealth{WALBytes: 512 * mib}, false},
		{"pg_wal one byte over", "postgres_wal_size", domain.PostgresHealth{WALBytes: 512*mib + 1}, true},
		{"pg_wal small", "postgres_wal_size", domain.PostgresHealth{WALBytes: 16 * mib}, false},
		{"3 segments waiting", "postgres_archive_backlog", domain.PostgresHealth{ArchiveReady: 3}, false},
		{"4 segments waiting", "postgres_archive_backlog", domain.PostgresHealth{ArchiveReady: 4}, true},
		{"nothing waiting", "postgres_archive_backlog", domain.PostgresHealth{}, false},
		{"archiver last attempt succeeded", "postgres_archiver_failing", domain.PostgresHealth{}, false},
		{"archiver last attempt failed", "postgres_archiver_failing", domain.PostgresHealth{ArchiverFailing: true}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cond := postgresCondition(t, &fakePostgresHealth{health: tc.health}, tc.key)

			alert := cond.Eval(context.Background())

			if (alert != nil) != tc.wantFires {
				t.Fatalf("fires = %v, want %v (alert %+v)", alert != nil, tc.wantFires, alert)
			}
			if alert != nil && alert.Severity != domain.SeverityWatch {
				t.Errorf("severity = %v, want watch like the other page conditions", alert.Severity)
			}
		})
	}
}

func TestPostgresAlerts_OneBreachFiresOnlyItsOwnCondition(t *testing.T) {
	reader := &fakePostgresHealth{health: domain.PostgresHealth{ArchiveReady: 9}}
	s := sources()
	s.PostgresHealth = reader
	byKey := conditionsByKey(s)

	fired := evalTick(context.Background(), byKey["postgres_wal_size"], byKey["postgres_archive_backlog"], byKey["postgres_archiver_failing"], byKey["postgres_unreadable"])

	if len(fired) != 1 || fired["postgres_archive_backlog"] == nil {
		t.Fatalf("fired = %v, want only postgres_archive_backlog", fired)
	}
	if msg := fired["postgres_archive_backlog"].Message; !strings.Contains(msg, "9") || !strings.Contains(msg, "3") {
		t.Errorf("message = %q, want the count and the limit", msg)
	}
	if reader.reads != 1 {
		t.Errorf("reads = %d, want one shared read for all four conditions in a pass", reader.reads)
	}
}

func TestPostgresAlerts_AreAbsentWithoutASource(t *testing.T) {
	byKey := conditionsByKey(sources())

	for _, key := range []string{"postgres_wal_size", "postgres_archive_backlog", "postgres_archiver_failing", "postgres_unreadable"} {
		if _, ok := byKey[key]; ok {
			t.Errorf("condition %q exists without a postgres health source", key)
		}
	}
}

func TestPostgresAlerts_UnreadableFiresOnTheThirdConsecutiveFailureAndNotBefore(t *testing.T) {
	now := testNow
	reader := &fakePostgresHealth{err: errors.New("permission denied for function pg_ls_waldir")}
	s := sources()
	s.PostgresHealth = reader
	s.Clock = func() time.Time { return now }
	unreadable := condition(t, s, "postgres_unreadable")
	ctx := context.Background()

	for pass := 1; pass <= 2; pass++ {
		if alert := unreadable.Eval(ctx); alert != nil {
			t.Fatalf("fired after %d failures: %+v", pass, alert)
		}
		now = now.Add(30 * time.Second)
	}
	alert := unreadable.Eval(ctx)

	if alert == nil {
		t.Fatal("did not fire after 3 consecutive failures")
	}
	if !strings.Contains(alert.Message, "3 consecutive") {
		t.Errorf("message = %q, want the failure count", alert.Message)
	}

	reader.err = nil
	now = now.Add(30 * time.Second)
	if alert := unreadable.Eval(ctx); alert != nil {
		t.Errorf("still firing after a good read: %+v", alert)
	}
}

func TestPostgresAlerts_AFailedReadKeepsTheLastVerdictAndNeverClearsAFiringAlert(t *testing.T) {
	now := testNow
	reader := &fakePostgresHealth{health: domain.PostgresHealth{ArchiverFailing: true}}
	s := sources()
	s.PostgresHealth = reader
	s.Clock = func() time.Time { return now }
	failing := condition(t, s, "postgres_archiver_failing")
	ctx := context.Background()
	if failing.Eval(ctx) == nil {
		t.Fatal("did not fire on a failing archiver")
	}

	reader.err = errors.New("db down")
	now = now.Add(30 * time.Second)

	if failing.Eval(ctx) == nil {
		t.Error("a failed read cleared the alert, so recovery would page again")
	}
}

func TestPostgresAlerts_AConditionBeforeAnyReadSucceedsStaysSilent(t *testing.T) {
	reader := &fakePostgresHealth{err: errors.New("db down")}
	cond := postgresCondition(t, reader, "postgres_wal_size")

	if alert := cond.Eval(context.Background()); alert != nil {
		t.Errorf("fired with no reading: %+v", alert)
	}
}

func TestPostgresAlerts_ReadOncePerTenSeconds(t *testing.T) {
	now := testNow
	reader := &fakePostgresHealth{}
	s := sources()
	s.PostgresHealth = reader
	s.Clock = func() time.Time { return now }
	cond := condition(t, s, "postgres_wal_size")
	ctx := context.Background()

	cond.Eval(ctx)
	cond.Eval(ctx)
	now = now.Add(11 * time.Second)
	cond.Eval(ctx)

	if reader.reads != 2 {
		t.Errorf("reads = %d, want 2", reader.reads)
	}
}
