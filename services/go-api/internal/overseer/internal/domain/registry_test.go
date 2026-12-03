package domain_test

import (
	"altune/go-api/internal/overseer/internal/domain"
	"altune/go-api/internal/shared/timingtest"
	"context"
	"testing"
)

type fakeBucket struct {
	domain.Inert
	id domain.BucketID
}

func (f fakeBucket) Meta() domain.Meta                                { return domain.Meta{ID: f.id, Title: string(f.id)} }
func (f fakeBucket) Collect(context.Context) ([]domain.Signal, error) { return nil, nil }
func (f fakeBucket) Store(context.Context, []domain.Signal)           {}
func (f fakeBucket) Snapshot() domain.Snapshot                        { return domain.Snapshot{ID: f.id} }

func TestRegistryIsAdditive(t *testing.T) {
	r := domain.NewRegistry()
	r.Register(fakeBucket{id: "first"})
	r.Register(fakeBucket{id: "second"})

	got := r.Buckets()
	if len(got) != 2 {
		t.Fatalf("Buckets len = %d, want 2", len(got))
	}
	if got[0].Meta().ID != "first" || got[1].Meta().ID != "second" {
		t.Fatalf("order = %s,%s, want first,second", got[0].Meta().ID, got[1].Meta().ID)
	}
}

func TestRegistryRejectsDuplicateID(t *testing.T) {
	r := domain.NewRegistry()
	r.Register(fakeBucket{id: "dup"})
	timingtest.ExpectPanic(t, "expected panic on duplicate registration", func() {
		r.Register(fakeBucket{id: "dup"})
	})
}

func TestRegistryRejectsEmptyID(t *testing.T) {
	r := domain.NewRegistry()
	timingtest.ExpectPanic(t, "expected panic on empty ID", func() {
		r.Register(fakeBucket{id: ""})
	})
}

func TestRegistryGetReturnsTheRegisteredBucket(t *testing.T) {
	r := domain.NewRegistry()
	r.Register(fakeBucket{id: "reliability"})

	got, ok := r.Get("reliability")
	if !ok {
		t.Fatal("Get(reliability) found nothing, want the registered bucket")
	}
	if got.Meta().ID != "reliability" {
		t.Fatalf("Get(reliability) returned %q", got.Meta().ID)
	}
	if _, ok := r.Get("missing"); ok {
		t.Fatal("Get(missing) reported a bucket that was never registered")
	}
}
