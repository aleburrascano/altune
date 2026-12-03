package cache_test

import (
	"altune/go-api/internal/search/internal/adapters/cache"
	"altune/go-api/internal/search/internal/domain"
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
	if _, _, hit, err := c.Get(t.Context(), domain.ResultKindTrack, "t", "s", ""); hit || err != nil {
		t.Errorf("Get = (hit=%v, err=%v), want clean miss", hit, err)
	}
}

func TestCaches_UnreachableRedis_EnrichmentReadsAreCleanMisses(t *testing.T) {
	c := built(cache.NewRedisEnrichmentCache(unreachableRedisClient(t), testSignal()))
	ctx := t.Context()
	if _, hit, err := c.Get(ctx, domain.ResultKindAlbum, "mbid"); hit || err != nil {
		t.Errorf("Get = (hit=%v, err=%v), want clean miss", hit, err)
	}
	if neg, err := c.GetNegative(ctx, domain.ResultKindAlbum, "name"); neg || err == nil {
		t.Errorf("GetNegative = (%v,%v), want (false, non-nil error)", neg, err)
	}
	if _, ok := c.LookupMBID(ctx, domain.ResultKindAlbum, "name"); ok {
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
	c := built(cache.NewRedisDeezerLyricsCache(unreachableRedisClient(t), testSignal()))
	ctx := t.Context()
	if _, hit, err := c.Get(ctx, "name"); hit || err != nil {
		t.Errorf("Get = (hit=%v, err=%v), want clean miss", hit, err)
	}
	if neg, err := c.GetNegative(ctx, "name"); neg || err == nil {
		t.Errorf("GetNegative = (%v,%v), want (false, non-nil error)", neg, err)
	}
}

func TestCaches_UnreachableRedis_IdentityLookupFallsThroughToTheDurableStore(t *testing.T) {
	inner := &recordingIdentityStore{
		mbid: "mbid-2", xref: map[domain.ProviderKey]string{"spotify": "s1"}, found: true,
	}
	store := built(cache.NewRedisIdentityStore(inner, unreachableRedisClient(t), testSignal()))
	mbid, _, ok := store.LookupByProviderID(t.Context(), domain.ResultKindAlbum, "spotify", "s1")
	if !ok || mbid != "mbid-2" {
		t.Errorf("lookup = (%q,%v), want durable-store fallthrough", mbid, ok)
	}
	if inner.calls() != 1 {
		t.Errorf("durable lookup calls = %d, want 1", inner.calls())
	}
}
