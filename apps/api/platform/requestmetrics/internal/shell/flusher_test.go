package shell_test

import (
	"altune/api/platform/requestmetrics/internal/adapters/memory"
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/platform/requestmetrics/internal/ports"
	"altune/api/platform/requestmetrics/internal/shell"
	"errors"
	"testing"
	"time"
)

var flushAt = time.Date(2026, 12, 11, 10, 30, 0, 0, time.UTC)

func fixedNow() time.Time { return flushAt }

func newFlusher(t *testing.T, reg *shell.Registry, store *memory.OutcomeStore) *shell.Flusher {
	t.Helper()
	f, err := shell.NewFlusher(reg, store)
	if err != nil {
		t.Fatalf("NewFlusher: %v", err)
	}
	return f
}

func countsOf(t *testing.T, store *memory.OutcomeStore, route string) core.OutcomeCounts {
	t.Helper()
	got, err := store.Counts(t.Context(), core.OutcomeQuery{Route: route, NotStatus: 429, Since: flushAt.Truncate(time.Hour), Until: flushAt.Truncate(time.Hour).Add(time.Hour)})
	if err != nil {
		t.Fatalf("Counts: %v", err)
	}
	return got
}

func TestFlusher_WritesWhatWasObservedIntoTheCurrentHourOnce(t *testing.T) {
	reg := shell.New(fixedNow)
	store := memory.NewOutcomeStore()
	reg.Record(core.Request{Method: "POST", Route: "/auth/v1/token", Status: 200})
	reg.Record(core.Request{Method: "POST", Route: "/auth/v1/token", Status: 429})
	f := newFlusher(t, reg, store)

	for range 2 {
		if err := f.Flush(t.Context()); err != nil {
			t.Fatalf("Flush: %v", err)
		}
	}

	if got := countsOf(t, store, "POST /auth/v1/token"); got.Total != 2 || got.Bad != 1 {
		t.Errorf("counts after two flushes = %+v, want 2 total and 1 throttled, counted once", got)
	}
}

func TestFlusher_AFailedWriteKeepsTheCountsForTheNextFlush(t *testing.T) {
	reg := shell.New(fixedNow)
	store := memory.NewOutcomeStore()
	reg.Record(core.Request{Method: "GET", Route: "/r", Status: 200})
	f := newFlusher(t, reg, store)
	boom := errors.New("database down")
	store.FailWith(boom)

	if err := f.Flush(t.Context()); !errors.Is(err, boom) {
		t.Fatalf("Flush error = %v, want the store's error", err)
	}
	store.FailWith(nil)
	if err := f.Flush(t.Context()); err != nil {
		t.Fatalf("Flush after recovery: %v", err)
	}

	if got := countsOf(t, store, "GET /r"); got.Total != 1 {
		t.Errorf("total after a failed then a good flush = %d, want the one request kept", got.Total)
	}
}

func totalIn(t *testing.T, store *memory.OutcomeStore, route string, hour time.Time) uint64 {
	t.Helper()
	got, err := store.Counts(t.Context(), core.OutcomeQuery{Route: route, NotStatus: 429, Since: hour, Until: hour.Add(time.Hour)})
	if err != nil {
		t.Fatalf("Counts: %v", err)
	}
	return got.Total
}

func flushWithTheStoreDown(t *testing.T, f *shell.Flusher, store *memory.OutcomeStore) {
	t.Helper()
	store.FailWith(errors.New("database down"))
	defer store.FailWith(nil)
	if err := f.Flush(t.Context()); err == nil {
		t.Fatal("Flush with the store down = nil, want its error")
	}
}

func TestFlusher_WritesEachCountIntoTheHourItWasRecordedIn(t *testing.T) {
	ten := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	eleven := ten.Add(time.Hour)
	cases := map[string]struct {
		recordedAt    []time.Time
		failedFlushAt time.Time
		flushAt       time.Time
		wantTen       uint64
		wantEleven    uint64
	}{
		"recorded in the last instant of an hour and flushed in the next": {
			recordedAt: []time.Time{eleven.Add(-time.Nanosecond)}, flushAt: eleven.Add(30 * time.Second), wantTen: 1, wantEleven: 0,
		},
		"carried through a failed flush into the next hour": {
			recordedAt: []time.Time{ten.Add(30 * time.Minute)}, failedFlushAt: ten.Add(31 * time.Minute), flushAt: eleven.Add(time.Minute), wantTen: 1, wantEleven: 0,
		},
		"recorded on both sides of the hour and flushed once": {
			recordedAt: []time.Time{eleven.Add(-time.Second), eleven}, flushAt: eleven.Add(time.Second), wantTen: 1, wantEleven: 1,
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			var now time.Time
			reg := shell.New(func() time.Time { return now })
			store := memory.NewOutcomeStore()
			f := newFlusher(t, reg, store)
			for _, at := range c.recordedAt {
				now = at
				reg.Record(core.Request{Method: "GET", Route: "/r", Status: 200})
			}
			if !c.failedFlushAt.IsZero() {
				now = c.failedFlushAt
				flushWithTheStoreDown(t, f, store)
			}

			now = c.flushAt
			if err := f.Flush(t.Context()); err != nil {
				t.Fatalf("Flush: %v", err)
			}

			gotTen, gotEleven := totalIn(t, store, "GET /r", ten), totalIn(t, store, "GET /r", eleven)
			if gotTen != c.wantTen || gotEleven != c.wantEleven {
				t.Errorf("totals of 10:00 and 11:00 = %d and %d, want %d and %d: each count in the hour it was recorded in", gotTen, gotEleven, c.wantTen, c.wantEleven)
			}
		})
	}
}

func TestNewFlusher_RefusesAMissingCollaborator(t *testing.T) {
	cases := map[string]struct {
		source ports.OutcomeSource
		store  ports.OutcomeStore
	}{
		"no source": {store: memory.NewOutcomeStore()},
		"no store":  {source: shell.New(fixedNow)},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := shell.NewFlusher(c.source, c.store); !errors.Is(err, core.ErrFlusherConfig) {
				t.Errorf("NewFlusher with %s = %v, want ErrFlusherConfig", name, err)
			}
		})
	}
}
