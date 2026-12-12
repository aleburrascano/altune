package service_test

import (
	"altune/api/platform/monitoring/internal/domain"
	"altune/api/platform/monitoring/internal/service"
	"altune/api/shared/clock/clocktest"
	"context"
	"errors"
	"testing"
	"time"
)

type fakeRefusalStore struct {
	added   [][]domain.RefusalDelta
	addErr  error
	pruneAt []time.Time
	pruned  int64
	pruneEr error
}

func (f *fakeRefusalStore) Add(_ context.Context, deltas []domain.RefusalDelta) error {
	if f.addErr != nil {
		return f.addErr
	}
	f.added = append(f.added, deltas)
	return nil
}

func (f *fakeRefusalStore) Prune(_ context.Context, now time.Time) (int64, error) {
	f.pruneAt = append(f.pruneAt, now)
	return f.pruned, f.pruneEr
}

func newFlusher(t *testing.T, store *fakeRefusalStore) (*service.RefusalCounter, *service.RefusalFlusher) {
	t.Helper()
	counter := service.NewRefusalCounter(clocktest.NewManual(testNow).Now)
	flusher, err := service.NewRefusalFlusher(counter, store)
	if err != nil {
		t.Fatalf("NewRefusalFlusher: %v", err)
	}
	return counter, flusher
}

func TestRefusalFlusher_NeedsItsCounterAndItsStore(t *testing.T) {
	if _, err := service.NewRefusalFlusher(nil, &fakeRefusalStore{}); err == nil {
		t.Error("no counter was accepted")
	}
	if _, err := service.NewRefusalFlusher(service.NewRefusalCounter(clocktest.NewManual(testNow).Now), nil); err == nil {
		t.Error("no store was accepted")
	}
}

func TestRefusalFlusher_WritesWhatWasCountedOnceAndNothingWhenQuiet(t *testing.T) {
	store := &fakeRefusalStore{}
	counter, flusher := newFlusher(t, store)
	if err := flusher.Flush(t.Context()); err != nil || len(store.added) != 0 {
		t.Fatalf("a quiet flush wrote %v (err %v), want nothing", store.added, err)
	}
	counter.Record(domain.RefusalChannelOpen, "web", 429)

	if err := flusher.Flush(t.Context()); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	if err := flusher.Flush(t.Context()); err != nil {
		t.Fatalf("second Flush: %v", err)
	}

	if len(store.added) != 1 || len(store.added[0]) != 1 || store.added[0][0].Count != 1 {
		t.Errorf("writes = %+v, want one write of one cell", store.added)
	}
}

func TestRefusalFlusher_AFailedWriteKeepsTheCountsForTheNextPass(t *testing.T) {
	store := &fakeRefusalStore{addErr: errors.New("db down")}
	counter, flusher := newFlusher(t, store)
	counter.Record(domain.RefusalChannelOpen, "web", 429)
	if err := flusher.Flush(t.Context()); err == nil {
		t.Fatal("a failed write returned no error")
	}

	store.addErr = nil
	if err := flusher.Flush(t.Context()); err != nil {
		t.Fatalf("Flush: %v", err)
	}

	if len(store.added) != 1 || store.added[0][0].Count != 1 {
		t.Errorf("writes = %+v, want the kept count written once", store.added)
	}
}

func TestPruneTelemetryRefusals_PrunesFromTheCurrentHourAndWrapsAFailure(t *testing.T) {
	store := &fakeRefusalStore{pruned: 3}
	clk := clocktest.NewManual(testNow)
	if err := service.PruneTelemetryRefusals(store, clk.Now)(t.Context()); err != nil {
		t.Fatalf("prune: %v", err)
	}
	if len(store.pruneAt) != 1 || store.pruneAt[0].Minute() != 0 || store.pruneAt[0].Location() != time.UTC {
		t.Errorf("prune was given %v, want a UTC hour", store.pruneAt)
	}
	store.pruneEr = errors.New("db down")
	if err := service.PruneTelemetryRefusals(store, clk.Now)(t.Context()); !errors.Is(err, store.pruneEr) {
		t.Errorf("prune error = %v, want it to wrap the store's error", err)
	}
}
