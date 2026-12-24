package shell_test

import (
	"altune/api/platform/requestmetrics/internal/adapters/memory"
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/platform/requestmetrics/internal/ports"
	"altune/api/platform/requestmetrics/internal/shell"
	"altune/api/shared/clock"
	"errors"
	"testing"
	"time"
)

var flushAt = time.Date(2026, 12, 11, 10, 30, 0, 0, time.UTC)

func fixedNow() time.Time { return flushAt }

func newFlusher(t *testing.T, reg *shell.Registry, store *memory.OutcomeStore) *shell.Flusher {
	t.Helper()
	f, err := shell.NewFlusher(reg, store, fixedNow)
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
	reg := shell.New()
	store := memory.NewOutcomeStore()
	reg.Record(shell.Request{Method: "POST", Route: "/auth/v1/token", Status: 200})
	reg.Record(shell.Request{Method: "POST", Route: "/auth/v1/token", Status: 429})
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
	reg := shell.New()
	store := memory.NewOutcomeStore()
	reg.Record(shell.Request{Method: "GET", Route: "/r", Status: 200})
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

func TestNewFlusher_RefusesAMissingCollaborator(t *testing.T) {
	cases := map[string]struct {
		source ports.OutcomeSource
		store  ports.OutcomeStore
		now    clock.Func
	}{
		"no source": {store: memory.NewOutcomeStore(), now: fixedNow},
		"no store":  {source: shell.New(), now: fixedNow},
		"no clock":  {source: shell.New(), store: memory.NewOutcomeStore()},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := shell.NewFlusher(c.source, c.store, c.now); !errors.Is(err, core.ErrFlusherConfig) {
				t.Errorf("NewFlusher with %s = %v, want ErrFlusherConfig", name, err)
			}
		})
	}
}
