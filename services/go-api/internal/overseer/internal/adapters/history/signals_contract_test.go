package history_test

import (
	"altune/go-api/internal/overseer/internal/domain"
	"context"
	"database/sql"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func tick(i int) domain.Signal {
	return domain.Signal{At: sQLiteBase.Add(time.Duration(i) * time.Second), Kind: "tick", Text: "tick-" + strconv.Itoa(i)}
}

func ticks(from, to int) []domain.Signal {
	signals := make([]domain.Signal, 0, to-from)
	for i := from; i < to; i++ {
		signals = append(signals, tick(i))
	}
	return signals
}

func loadAll(t *testing.T, d *store, bucket domain.BucketID, ring string) []domain.Signal {
	t.Helper()
	signals, err := d.LoadSignals(context.Background(), bucket, ring, 1_000_000)
	if err != nil {
		t.Fatalf("LoadSignals: %v", err)
	}
	return signals
}

func countSignalRows(t *testing.T, d *store, bucket, ring string) int {
	t.Helper()
	var n int
	if err := d.raw.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM signals WHERE bucket = ? AND ring = ?", bucket, ring).Scan(&n); err != nil {
		t.Fatalf("count signal rows: %v", err)
	}
	return n
}

func sameSignals(t *testing.T, label string, got, want []domain.Signal) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: %d signals %+v, want %d %+v", label, len(got), got, len(want), want)
	}
	for i := range want {
		g, w := got[i], want[i]
		if !g.At.Equal(w.At) || g.Kind != w.Kind || g.Text != w.Text || g.CorrID != w.CorrID {
			t.Fatalf("%s[%d] = %+v, want %+v", label, i, g, w)
		}
	}
}

func TestAppendedSignalsLoadBackExactlyOldestFirst(t *testing.T) {
	d, _ := openTemp(t)
	zone := time.FixedZone("CEST", 2*60*60)
	written := []domain.Signal{
		{At: sQLiteBase.Add(1500 * time.Microsecond).In(zone), Kind: "health", Text: "db=up redis=up", CorrID: "req-1"},
		{At: sQLiteBase.Add(-time.Hour), Kind: "poll", Text: "down"},
		{},
	}

	d.AppendSignals(context.Background(), "reliability", "history", 10, written[:1])
	d.AppendSignals(context.Background(), "reliability", "history", 10, written[1:])

	sameSignals(t, "loaded", loadAll(t, d, "reliability", "history"), written)
}

func TestStoredSignalsPerRingNeverExceedItsCapacity(t *testing.T) {
	const capacity = 5
	d, _ := openTemp(t)

	for batch := range 7 {
		d.AppendSignals(context.Background(), "heartbeat", "ticks", capacity, ticks(batch*3, batch*3+3))
		if got := countSignalRows(t, d, "heartbeat", "ticks"); got > capacity {
			t.Fatalf("after batch %d the ring holds %d rows, over its capacity %d", batch, got, capacity)
		}
	}

	sameSignals(t, "kept", loadAll(t, d, "heartbeat", "ticks"), ticks(16, 21))
}

func TestOneBatchLargerThanTheCapacityKeepsOnlyItsNewest(t *testing.T) {
	d, _ := openTemp(t)

	d.AppendSignals(context.Background(), "heartbeat", "ticks", 3, ticks(0, 10))

	sameSignals(t, "kept", loadAll(t, d, "heartbeat", "ticks"), ticks(7, 10))
}

func TestTrimmingOneRingLeavesItsNeighboursAlone(t *testing.T) {
	d, _ := openTemp(t)
	d.AppendSignals(context.Background(), "reliability", "history", 10, ticks(0, 4))

	d.AppendSignals(context.Background(), "reliability", "poll", 1, ticks(10, 14))
	d.AppendSignals(context.Background(), "security", "history", 2, ticks(20, 22))

	sameSignals(t, "reliability history", loadAll(t, d, "reliability", "history"), ticks(0, 4))
}

func TestLoadReadsNoMoreThanTheLimitAndKeepsTheNewest(t *testing.T) {
	d, _ := openTemp(t)
	d.AppendSignals(context.Background(), "heartbeat", "ticks", 100, ticks(0, 10))

	loaded, err := d.LoadSignals(context.Background(), "heartbeat", "ticks", 3)
	if err != nil {
		t.Fatalf("LoadSignals: %v", err)
	}
	sameSignals(t, "loaded", loaded, ticks(7, 10))
}

func TestANegativeLimitLoadsNothingRatherThanEverything(t *testing.T) {
	d, _ := openTemp(t)
	d.AppendSignals(context.Background(), "heartbeat", "ticks", 100, ticks(0, 10))

	loaded, err := d.LoadSignals(context.Background(), "heartbeat", "ticks", -1)

	if err != nil || len(loaded) != 0 {
		t.Fatalf("LoadSignals(limit -1) = %d signals, %v; want none", len(loaded), err)
	}
}

func TestARowWithAnUnreadableTimeFailsTheLoadOfItsRing(t *testing.T) {
	d, _ := openTemp(t)
	d.AppendSignals(context.Background(), "heartbeat", "ticks", 10, ticks(0, 2))
	if _, err := d.raw.ExecContext(t.Context(), "UPDATE signals SET at = 'yesterday-ish' WHERE bucket = 'heartbeat'"); err != nil {
		t.Fatalf("corrupt row: %v", err)
	}

	loaded, err := d.LoadSignals(context.Background(), "heartbeat", "ticks", 10)

	if err == nil {
		t.Fatalf("LoadSignals over a corrupt row = %+v, want an error", loaded)
	}
}

const pointsAndRollupsSchema = `
CREATE TABLE points (bucket TEXT NOT NULL, series TEXT NOT NULL, at INTEGER NOT NULL, value REAL NOT NULL);
CREATE INDEX points_bucket_series_at ON points (bucket, series, at);
CREATE INDEX points_at ON points (at);
CREATE TABLE rollups (
	bucket TEXT NOT NULL,
	series TEXT NOT NULL,
	minute INTEGER NOT NULL,
	lowest REAL NOT NULL,
	highest REAL NOT NULL,
	total REAL NOT NULL,
	samples INTEGER NOT NULL CHECK (samples > 0)
);
CREATE UNIQUE INDEX rollups_bucket_series_minute ON rollups (bucket, series, minute);
CREATE INDEX rollups_minute ON rollups (minute);
`

func TestAHistoryFileFromBeforeSignalsGainsTheTableOnOpen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.db")
	old, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatalf("open old file: %v", err)
	}
	if _, err := old.ExecContext(t.Context(), pointsAndRollupsSchema); err != nil {
		t.Fatalf("write old schema: %v", err)
	}
	if err := old.Close(); err != nil {
		t.Fatalf("close old file: %v", err)
	}

	d := openStore(t, path)
	d.AppendSignals(context.Background(), "heartbeat", "ticks", 10, ticks(0, 2))

	sameSignals(t, "loaded", loadAll(t, d, "heartbeat", "ticks"), ticks(0, 2))
}

func TestAFailedSignalWriteIsLoggedOnce(t *testing.T) {
	d, _ := openTemp(t)
	logs := sQLiteCaptureLog(t)
	if _, err := d.raw.ExecContext(t.Context(), "DROP TABLE signals"); err != nil {
		t.Fatalf("drop signals: %v", err)
	}

	d.AppendSignals(context.Background(), "heartbeat", "ticks", 10, ticks(0, 1))
	d.AppendSignals(context.Background(), "heartbeat", "ticks", 10, ticks(1, 2))

	if got := strings.Count(logs.String(), "history.write_failed"); got != 1 {
		t.Fatalf("write_failed logged %d times, want once: %s", got, logs.String())
	}
}
