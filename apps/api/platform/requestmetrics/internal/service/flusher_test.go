package service_test

import (
	"altune/api/platform/requestmetrics/internal/adapters/memory"
	"altune/api/platform/requestmetrics/internal/domain"
	"altune/api/platform/requestmetrics/internal/service"
	"errors"
	"testing"
	"time"
)

var flushAt = time.Date(2026, 12, 11, 10, 30, 0, 0, time.UTC)

func fixedNow() time.Time { return flushAt }

func newFlusher(t *testing.T, reg *service.Registry, store *memory.OutcomeStore) *service.Flusher {
	t.Helper()
	f, err := service.NewFlusher(reg, store, fixedNow)
	if err != nil {
		t.Fatalf("NewFlusher: %v", err)
	}
	return f
}

func countsOf(t *testing.T, store *memory.OutcomeStore, route string) domain.OutcomeCounts {
	t.Helper()
	got, err := store.Counts(t.Context(), domain.OutcomeQuery{Route: route, NotStatus: 429, Since: flushAt.Truncate(time.Hour), Until: flushAt.Add(time.Hour)})
	if err != nil {
		t.Fatalf("Counts: %v", err)
	}
	return got
}

func TestFlusher_WritesWhatWasObservedIntoTheCurrentHourOnce(t *testing.T) {
	reg := service.New()
	store := memory.NewOutcomeStore()
	reg.Record(service.Request{Method: "POST", Route: "/auth/v1/token", Status: 200})
	reg.Record(service.Request{Method: "POST", Route: "/auth/v1/token", Status: 429})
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
	reg := service.New()
	store := memory.NewOutcomeStore()
	reg.Record(service.Request{Method: "GET", Route: "/r", Status: 200})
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
	if _, err := service.NewFlusher(nil, memory.NewOutcomeStore(), fixedNow); !errors.Is(err, service.ErrFlusherConfig) {
		t.Errorf("NewFlusher without a source = %v, want ErrFlusherConfig", err)
	}
}
