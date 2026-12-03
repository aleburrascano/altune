package cache_test

import (
	"altune/go-api/internal/search/internal/adapters/cache"
	"reflect"
	"testing"
	"time"
)

func TestRedisTrackerIndexCache_DisabledClientNeverHits(t *testing.T) {
	c := built(cache.NewRedisTrackerIndexCache(nil, testSignal()))
	ctx := t.Context()
	if err := c.Set(ctx, map[string]string{"a": "b"}, time.Hour); err != nil {
		t.Fatalf("Set: %v", err)
	}
	if _, ok := c.Get(ctx); ok {
		t.Error("Get hit on a disabled cache")
	}
}

func TestRedisTrackerIndexCache_RoundTripsWithTheGivenTTL(t *testing.T) {
	server, client := newRedis(t)
	c := built(cache.NewRedisTrackerIndexCache(client, testSignal()))
	ctx := t.Context()
	want := map[string]string{"ken carson": "1OARID98"}

	if err := c.Set(ctx, want, 24*time.Hour); err != nil {
		t.Fatalf("Set: %v", err)
	}
	got, ok := c.Get(ctx)
	if !ok || !reflect.DeepEqual(got, want) {
		t.Errorf("Get = (%v, %v), want (%v, true)", got, ok, want)
	}
	assertStored(t, server, "trackers:hub:v1", 24*time.Hour)
}

func TestRedisTrackerIndexCache_AnEmptyCacheIsAMiss(t *testing.T) {
	_, client := newRedis(t)
	if got, ok := built(cache.NewRedisTrackerIndexCache(client, testSignal())).Get(t.Context()); ok {
		t.Errorf("Get = (%v, true) on an empty Redis, want a miss", got)
	}
}
