package handler_test

import (
	"altune/go-api/internal/overseer/internal/adapters/handler"
	"altune/go-api/internal/overseer/internal/domain"
	"altune/go-api/internal/shared/timingtest"
	"sync/atomic"
	"testing"
	"time"
)

func TestSparkCacheReadsTheStoreAtMostOncePerMinute(t *testing.T) {
	var reads atomic.Int64
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	c := handler.NewSparkCache(func() time.Time { return now })
	read := func() ([]domain.SparkPoint, error) {
		reads.Add(1)
		return []domain.SparkPoint{{At: now, V: 1}}, nil
	}

	const callers = 50
	wg := timingtest.NewGroup(t)
	for range callers {
		wg.Go(t.Context(), func() {
			c.Load(t.Context(), "reliability", read)
		})
	}
	wg.Wait()

	for i := 0; i < 29; i++ {
		c.Load(t.Context(), "reliability", read)
	}

	if got := reads.Load(); got != 1 {
		t.Fatalf("store reads = %d, want 1 for many calls inside one refresh window", got)
	}

	now = now.Add(time.Minute)
	c.Load(t.Context(), "reliability", read)
	if got := reads.Load(); got != 2 {
		t.Fatalf("store reads = %d, want 2 after the refresh window elapses", got)
	}
}

func TestSparkCacheServesLastGoodSparkOnAFailedRead(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	c := handler.NewSparkCache(func() time.Time { return now })
	good := []domain.SparkPoint{{At: now, V: 42}}
	c.Load(t.Context(), "cost", func() ([]domain.SparkPoint, error) { return good, nil })

	now = now.Add(time.Minute)
	var failReads int
	failing := func() ([]domain.SparkPoint, error) {
		failReads++
		return nil, errBoom
	}
	got := c.Load(t.Context(), "cost", failing)
	if len(got) != 1 || got[0].V != 42 {
		t.Fatalf("spark = %+v, want the last good spark preserved on a failed read", got)
	}

	now = now.Add(time.Minute)
	_ = c.Load(t.Context(), "cost", failing)
	if failReads != 2 {
		t.Fatalf("failing read ran %d times across two refresh windows, want 2 (one per window)", failReads)
	}
}

type sparkCacheError struct{ msg string }

func (e sparkCacheError) Error() string { return e.msg }

var errBoom = sparkCacheError{"store unreachable"}
