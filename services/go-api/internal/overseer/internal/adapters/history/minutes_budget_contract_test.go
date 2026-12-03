package history_test

import (
	"altune/go-api/internal/overseer/internal/adapters/history"
	"altune/go-api/internal/overseer/internal/domain"
	"context"
	"testing"
	"time"
)

const sevenDayBudget = 200 * time.Millisecond

var fullStoreSeries = []string{"up", "latency_ms", "rps", "p99_ms"}

func openFullStore(t testing.TB) *store {
	t.Helper()
	path := t.TempDir() + "/history.db"
	d := openStoreAt(t, path, fixedClock(rollupNow))
	rawStep := history.RawRetention / history.DefaultCap
	rollupMinutes := int((history.DefaultRetention - history.RawRetention) / time.Minute)
	for _, series := range fullStoreSeries {
		raw := make([]domain.Point, 0, history.DefaultCap)
		for i := range history.DefaultCap {
			raw = append(raw, domain.Point{At: rollupNow.Add(-history.RawRetention + time.Duration(i)*rawStep), Value: float64(i % 97)})
		}
		seedPoints(t, d, series, raw)
		seedRollups(t, d, series, rollupNow.Add(-history.DefaultRetention), rollupMinutes)
	}
	return d
}

func seedRollups(t testing.TB, d *store, series string, from time.Time, minutes int) {
	t.Helper()
	tx, err := d.raw.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatalf("begin seed: %v", err)
	}
	for minute := range minutes {
		at := from.Add(time.Duration(minute) * time.Minute).UnixMilli()
		if _, err := tx.ExecContext(t.Context(), "INSERT INTO rollups (bucket, series, minute, lowest, highest, total, samples) VALUES ('reliability', ?, ?, 1, 3, 6, 3)", series, at); err != nil {
			t.Fatalf("seed rollup: %v", err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit seed: %v", err)
	}
}

func sevenDayMinutes(t testing.TB, d *store) []domain.Minute {
	t.Helper()
	minutes, err := d.Minutes(context.Background(), "reliability", "latency_ms", rollupNow.Add(-history.DefaultRetention), rollupNow)
	if err != nil {
		t.Fatalf("Minutes: %v", err)
	}
	return minutes
}

func BenchmarkSevenDayMinutesOnAFullStoreStayUnderBudget(b *testing.B) {
	d := openFullStore(b)
	var minutes []domain.Minute
	for b.Loop() {
		minutes = sevenDayMinutes(b, d)
	}
	if want := int(history.DefaultRetention / time.Minute); len(minutes) != want {
		b.Fatalf("7d minutes = %d, want one per minute (%d)", len(minutes), want)
	}
	if perRead := b.Elapsed() / time.Duration(b.N); perRead > sevenDayBudget {
		b.Fatalf("7d read on a full store took %v, over the %v budget", perRead, sevenDayBudget)
	}
}
