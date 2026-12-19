package shell_test

import (
	"altune/api/overseer/internal/core"
	"altune/api/overseer/internal/shell"
	"altune/api/shared/clock"
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakePostgresReader struct {
	mu     sync.Mutex
	health core.PostgresHealth
	err    error
}

func (f *fakePostgresReader) AdminPgHealth(context.Context) (core.PostgresHealth, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.health, f.err
}

func (f *fakePostgresReader) set(h core.PostgresHealth, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.health, f.err = h, err
}

type pointLog struct {
	mu     sync.Mutex
	points map[string][]float64
}

func (p *pointLog) Record(_ context.Context, bucket, series string, pt core.Point) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.points == nil {
		p.points = map[string][]float64{}
	}
	p.points[bucket+"/"+series] = append(p.points[bucket+"/"+series], pt.Value)
}

func (p *pointLog) Query(context.Context, string, string, time.Time, time.Time) ([]core.Point, error) {
	return nil, nil
}

func postgresHealthyReading() core.PostgresHealth {
	return core.PostgresHealth{
		Enabled:   true,
		CheckedAt: time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC),
		WALBytes:  48 << 20,
		Limits:    core.PostgresLimits{WALBytes: 512 << 20, ArchiveReady: 3},
		Breaches:  []string{},
	}
}

func postgresBucketOver(reader *fakePostgresReader) *shell.PostgresBucket {
	return shell.NewPostgresBucket(shell.PostgresDeps{Reader: reader, Now: clock.Now})
}

func postgresSnapData(t *testing.T, snap core.Snapshot) shell.PostgresData {
	t.Helper()
	data, ok := snap.Data.(shell.PostgresData)
	if !ok {
		t.Fatalf("snapshot data is %T, want service.PostgresData", snap.Data)
	}
	return data
}

func TestPostgresBucket_HealthyReadingIsLiveAndOK(t *testing.T) {
	reader := &fakePostgresReader{}
	reader.set(postgresHealthyReading(), nil)
	b := postgresBucketOver(reader)

	if _, err := b.Collect(t.Context()); err != nil {
		t.Fatalf("Collect: %v", err)
	}

	snap := b.Snapshot()
	if snap.State != core.StateLive || snap.Severity != core.SeverityOK {
		t.Errorf("state = %q severity = %q, want live and ok", snap.State, snap.Severity)
	}
	if !strings.Contains(snap.Headline, "48 MiB") || !strings.Contains(snap.Headline, "archiver ok") {
		t.Errorf("headline = %q, want the WAL size and the archiver state", snap.Headline)
	}
	if data := postgresSnapData(t, snap); data.Health == nil || data.Stale {
		t.Errorf("data = %+v, want a fresh reading", data)
	}
}

func TestPostgresBucket_AMonitorThatIsOffIsLiveAndOKAndRecordsNothing(t *testing.T) {
	reader := &fakePostgresReader{}
	reader.set(core.PostgresHealth{Enabled: false, Breaches: []string{}}, nil)
	b := postgresBucketOver(reader)
	log := &pointLog{}
	b.UseSeries(log)

	if _, err := b.Collect(t.Context()); err != nil {
		t.Fatalf("Collect: %v", err)
	}

	snap := b.Snapshot()
	if snap.State != core.StateLive || snap.Severity != core.SeverityOK || snap.Reason != "" {
		t.Errorf("state = %q severity = %q reason = %q, want live, ok and no reason", snap.State, snap.Severity, snap.Reason)
	}
	if !strings.Contains(snap.Headline, "monitor off") {
		t.Errorf("headline = %q, want it to say the monitor is off", snap.Headline)
	}
	if len(log.points) != 0 {
		t.Errorf("recorded %v for a monitor that is off, want no series points", log.points)
	}
}

func TestPostgresBucket_NoReadingYetIsStale(t *testing.T) {
	b := postgresBucketOver(&fakePostgresReader{})

	snap := b.Snapshot()

	if snap.State != core.StateStale || snap.Severity != core.SeverityOK {
		t.Errorf("state = %q severity = %q, want stale and ok before the first read", snap.State, snap.Severity)
	}
}

func TestPostgresBucket_BreachesGradeTheSnapshot(t *testing.T) {
	cases := []struct {
		name     string
		breaches []string
		want     core.Severity
	}{
		{"WAL over its ceiling", []string{core.PostgresBreachWALSize}, core.SeverityCritical},
		{"archiver failing", []string{core.PostgresBreachArchiverFailing}, core.SeverityCritical},
		{"archive backlog only", []string{core.PostgresBreachArchiveBacklog}, core.SeverityWarn},
		{"no breach", nil, core.SeverityOK},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			reading := postgresHealthyReading()
			reading.Breaches = tc.breaches
			reader := &fakePostgresReader{}
			reader.set(reading, nil)
			b := postgresBucketOver(reader)

			if _, err := b.Collect(t.Context()); err != nil {
				t.Fatalf("Collect: %v", err)
			}

			if got := b.Snapshot().Severity; got != tc.want {
				t.Errorf("severity = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestPostgresBucket_ASourceThatNeverAnsweredIsSourceDown(t *testing.T) {
	reader := &fakePostgresReader{}
	reader.set(core.PostgresHealth{}, &core.SourceDownError{Op: "GET /observe/postgres", Err: errors.New("dial refused")})
	b := postgresBucketOver(reader)

	if _, err := b.Collect(t.Context()); err == nil {
		t.Fatal("Collect succeeded against an unreachable source")
	}

	snap := b.Snapshot()
	if snap.State != core.StateSourceDown || snap.Reason != core.ReasonDown {
		t.Errorf("state = %q reason = %q, want source_down and down", snap.State, snap.Reason)
	}
}

func TestPostgresBucket_ALostSourceKeepsTheLastReadingAndRecovers(t *testing.T) {
	reader := &fakePostgresReader{}
	reader.set(postgresHealthyReading(), nil)
	b := postgresBucketOver(reader)
	if _, err := b.Collect(t.Context()); err != nil {
		t.Fatalf("Collect: %v", err)
	}

	reader.set(core.PostgresHealth{}, &core.APIError{Op: "GET /observe/postgres", StatusCode: 500})
	if _, err := b.Collect(t.Context()); err == nil {
		t.Fatal("Collect succeeded against a failing source")
	}
	lost := b.Snapshot()
	if data := postgresSnapData(t, lost); data.Health == nil || !data.Stale {
		t.Errorf("data = %+v, want the last reading marked stale", data)
	}
	if lost.State != core.StateSourceDown || lost.Reason != core.ReasonDown {
		t.Errorf("state = %q reason = %q, want source_down with the reason down", lost.State, lost.Reason)
	}

	reader.set(postgresHealthyReading(), nil)
	if _, err := b.Collect(t.Context()); err != nil {
		t.Fatalf("Collect after recovery: %v", err)
	}
	if data := postgresSnapData(t, b.Snapshot()); data.Stale {
		t.Error("still stale after a good read")
	}
}

func TestPostgresBucket_UnconfiguredIsSourceDown(t *testing.T) {
	b := shell.NewPostgresBucket(shell.PostgresDeps{Now: clock.Now})

	_, err := b.Collect(t.Context())

	if !core.IsSourceDown(err) {
		t.Errorf("err = %v, want a source-down error", err)
	}
	if got := b.Snapshot().State; got != core.StateSourceDown {
		t.Errorf("state = %q, want source_down", got)
	}
}

func TestPostgresCollectRecordsTheWALSizeUnderItsKeySeries(t *testing.T) {
	reader := &fakePostgresReader{}
	reader.set(postgresHealthyReading(), nil)
	b := postgresBucketOver(reader)
	log := &pointLog{}
	b.UseSeries(log)

	if _, err := b.Collect(t.Context()); err != nil {
		t.Fatalf("Collect: %v", err)
	}

	if b.KeySeries() != "wal_bytes" {
		t.Errorf("KeySeries = %q, want wal_bytes", b.KeySeries())
	}
	if got := log.points["postgres/wal_bytes"]; len(got) != 1 || got[0] != float64(48<<20) {
		t.Errorf("wal_bytes points = %v, want one at 48 MiB", got)
	}
	if got := log.points["postgres/archive_ready"]; len(got) != 1 || got[0] != 0 {
		t.Errorf("archive_ready points = %v, want one at 0", got)
	}
}
