package cache_test

import (
	"altune/go-api/internal/search/internal/adapters/cache"
	"altune/go-api/internal/search/internal/domain"
	"context"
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

func TestCaches_UnreachableRedis_ReadsDegrade(t *testing.T) {
	client := unreachableRedisClient(t)
	ctx := context.Background()

	t.Run("artwork Get is a clean miss", func(t *testing.T) {
		c := built(cache.NewRedisArtworkCache(client, testSignal()))
		if _, _, hit, err := c.Get(ctx, domain.ResultKindTrack, "t", "s", ""); hit || err != nil {
			t.Errorf("Get = (hit=%v, err=%v), want clean miss", hit, err)
		}
	})

	t.Run("enrichment Get and GetNegative are clean misses", func(t *testing.T) {
		c := built(cache.NewRedisEnrichmentCache(client, testSignal()))
		if _, hit, err := c.Get(ctx, domain.ResultKindAlbum, "mbid"); hit || err != nil {
			t.Errorf("Get = (hit=%v, err=%v), want clean miss", hit, err)
		}
		if neg, err := c.GetNegative(ctx, domain.ResultKindAlbum, "name"); neg || err == nil {
			t.Errorf("GetNegative = (%v,%v), want (false, non-nil error)", neg, err)
		}
		if _, ok := c.LookupMBID(ctx, domain.ResultKindAlbum, "name"); ok {
			t.Error("LookupMBID hit on unreachable Redis, want miss")
		}
	})

	t.Run("result cache Get is a clean miss", func(t *testing.T) {
		c := built(cache.NewRedisResultCache(client, testSignal()))
		if got, hit := c.Get(ctx, "key"); hit || got != nil {
			t.Errorf("Get = (%v,%v), want clean miss", got, hit)
		}
	})

	t.Run("name-keyed Get and GetNegative are clean misses", func(t *testing.T) {
		c := built(cache.NewRedisDeezerLyricsCache(client, testSignal()))
		if _, hit, err := c.Get(ctx, "name"); hit || err != nil {
			t.Errorf("Get = (hit=%v, err=%v), want clean miss", hit, err)
		}
		if neg, err := c.GetNegative(ctx, "name"); neg || err == nil {
			t.Errorf("GetNegative = (%v,%v), want (false, non-nil error)", neg, err)
		}
	})

	t.Run("identity lookup falls through to the durable store", func(t *testing.T) {
		inner := &recordingIdentityStore{
			mbid: "mbid-2", xref: map[domain.ProviderKey]string{"spotify": "s1"}, found: true,
		}
		store := built(cache.NewRedisIdentityStore(inner, client, testSignal()))
		mbid, _, ok := store.LookupByProviderID(ctx, domain.ResultKindAlbum, "spotify", "s1")
		if !ok || mbid != "mbid-2" {
			t.Errorf("lookup = (%q,%v), want durable-store fallthrough", mbid, ok)
		}
		if inner.calls() != 1 {
			t.Errorf("durable lookup calls = %d, want 1", inner.calls())
		}
	})
}
