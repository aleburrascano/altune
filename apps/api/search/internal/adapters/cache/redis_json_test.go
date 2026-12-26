package cache_test

import (
	"altune/api/search/internal/adapters/cache"
	"errors"
	"testing"
)

func TestCaches_RefuseAMissingSignal(t *testing.T) {
	if c, err := cache.NewRedisTrackerIndexCache(nil, nil); c != nil || !errors.Is(err, cache.ErrSignalRequired) {
		t.Errorf("tracker index cache = (%v, %v), want a refusal wrapping ErrSignalRequired", c, err)
	}
}

func TestCaches_UnreachableRedis_GetIsACleanMiss(t *testing.T) {
	c := built(cache.NewRedisTrackerIndexCache(unreachableRedisClient(t), testSignal()))
	if got, hit := c.Get(t.Context()); hit || got != nil {
		t.Errorf("Get = (%v, %v), want clean miss", got, hit)
	}
}
