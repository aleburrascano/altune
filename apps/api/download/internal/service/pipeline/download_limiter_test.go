package pipeline_test

import (
	"altune/api/download/internal/service/pipeline"
	"context"
	"errors"
	"testing"
)

func TestDownloadLimiter_AcquireReturnsCtxErrWhenCancelledWhileFull(t *testing.T) {
	limiter := pipeline.MustLimitedTo(1)
	if err := limiter.Acquire(t.Context()); err != nil {
		t.Fatalf("first Acquire: %v", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	if err := limiter.Acquire(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("Acquire on full limiter with cancelled ctx = %v, want context.Canceled", err)
	}
}

func TestDownloadLimiter_ReleaseFreesASlot(t *testing.T) {
	limiter := pipeline.MustLimitedTo(1)
	if err := limiter.Acquire(t.Context()); err != nil {
		t.Fatalf("first Acquire: %v", err)
	}
	limiter.Release()

	if err := limiter.Acquire(t.Context()); err != nil {
		t.Fatalf("Acquire after Release: %v", err)
	}
}

func TestDownloadLimiter_UnlimitedNeverBlocks(t *testing.T) {
	limiter := pipeline.Unlimited()

	for range 100 {
		if err := limiter.Acquire(t.Context()); err != nil {
			t.Fatalf("Acquire on an unlimited limiter: %v", err)
		}
	}
	limiter.Release()
}

func TestDownloadLimiter_ZeroValueRefusesToAcquire(t *testing.T) {
	var limiter pipeline.ConcurrencyLimit

	if err := limiter.Acquire(t.Context()); !errors.Is(err, pipeline.ErrLimitNotConfigured) {
		t.Fatalf("zero limiter Acquire = %v, want ErrLimitNotConfigured", err)
	}
	limiter.Release()
}

func TestLimitedTo_RefusesALimitBelowOne(t *testing.T) {
	for _, n := range []int{0, -3} {
		if _, err := pipeline.LimitedTo(n); !errors.Is(err, pipeline.ErrLimitBelowOne) {
			t.Errorf("LimitedTo(%d) error = %v, want ErrLimitBelowOne", n, err)
		}
	}
}
