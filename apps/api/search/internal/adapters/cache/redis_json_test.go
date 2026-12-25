package cache_test

import (
	"altune/api/search/internal/adapters/cache"
	"altune/api/search/internal/core"
	"errors"
	"testing"
)

func TestCaches_RefuseAMissingSignal(t *testing.T) {
	if c, err := cache.NewRedisArtworkCache(nil, nil); c != nil || !errors.Is(err, cache.ErrSignalRequired) {
		t.Errorf("artwork cache = (%v, %v), want a refusal wrapping ErrSignalRequired", c, err)
	}
	if c, err := cache.NewRedisResultCache(nil, nil); c != nil || !errors.Is(err, cache.ErrSignalRequired) {
		t.Errorf("result cache = (%v, %v), want a refusal wrapping ErrSignalRequired", c, err)
	}
}

func TestCaches_UnreachableRedis_ArtworkGetIsACleanMiss(t *testing.T) {
	c := built(cache.NewRedisArtworkCache(unreachableRedisClient(t), testSignal()))
	if _, _, hit, err := c.Get(t.Context(), core.ResultKindTrack, "t", "s", ""); hit || err != nil {
		t.Errorf("Get = (hit=%v, err=%v), want clean miss", hit, err)
	}
}

func TestCaches_UnreachableRedis_EnrichmentReadsAreCleanMisses(t *testing.T) {
	c := built(cache.NewRedisEnrichmentCache(unreachableRedisClient(t), testSignal()))
	ctx := t.Context()
	if _, hit, err := c.Get(ctx, core.ResultKindAlbum, "mbid"); hit || err != nil {
		t.Errorf("Get = (hit=%v, err=%v), want clean miss", hit, err)
	}
	if neg, err := c.GetNegative(ctx, core.ResultKindAlbum, "name"); neg || err == nil {
		t.Errorf("GetNegative = (%v,%v), want (false, non-nil error)", neg, err)
	}
	if _, ok := c.LookupMBID(ctx, core.ResultKindAlbum, "name"); ok {
		t.Error("LookupMBID hit on unreachable Redis, want miss")
	}
}

func TestCaches_UnreachableRedis_ResultCacheGetIsACleanMiss(t *testing.T) {
	c := built(cache.NewRedisResultCache(unreachableRedisClient(t), testSignal()))
	if got, hit := c.Get(t.Context(), "key"); hit || got != nil {
		t.Errorf("Get = (%v,%v), want clean miss", got, hit)
	}
}

func TestCaches_UnreachableRedis_NameKeyedReadsAreCleanMisses(t *testing.T) {
	c := built(cache.NewRedisDeezerEnrichmentCache(unreachableRedisClient(t), testSignal()))
	ctx := t.Context()
	if _, hit, err := c.Get(ctx, "name"); hit || err != nil {
		t.Errorf("Get = (hit=%v, err=%v), want clean miss", hit, err)
	}
	if neg, err := c.GetNegative(ctx, "name"); neg || err == nil {
		t.Errorf("GetNegative = (%v,%v), want (false, non-nil error)", neg, err)
	}
}
