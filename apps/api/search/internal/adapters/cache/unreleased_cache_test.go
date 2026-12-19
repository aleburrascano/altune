package cache_test

import (
	"altune/api/search/internal/adapters/cache"
	"altune/api/search/internal/core"
	"reflect"
	"testing"
	"time"
)

func TestRedisUnreleasedCache_DisabledClientNeverHits(t *testing.T) {
	c := built(cache.NewRedisUnreleasedCache(nil, testSignal()))
	ctx := t.Context()

	if err := c.Set(ctx, core.ProviderDeezer, "1", "artist", []core.UnreleasedSong{{GeniusID: 1}}, time.Hour); err != nil {
		t.Fatalf("Set: %v", err)
	}
	if _, ok := c.Get(ctx, core.ProviderDeezer, "1", "artist"); ok {
		t.Error("Get hit on a disabled cache")
	}
}

func TestRedisUnreleasedCache_RoundTripsUnderTheV9KeyWithTheGivenTTL(t *testing.T) {
	server, client := newRedis(t)
	c := built(cache.NewRedisUnreleasedCache(client, testSignal()))
	ctx := t.Context()
	want := []core.UnreleasedSong{{GeniusID: 5, Title: "Cancun", GeniusURL: "https://genius.com/c", HasMedia: new(true), AudioLinks: []core.AudioLink{{Provider: "youtube", URL: "https://www.youtube.com/watch?v=dQw4w9WgXcQ"}}}}

	if err := c.Set(ctx, core.ProviderDeezer, "13631667", "don toliver", want, time.Hour); err != nil {
		t.Fatalf("Set: %v", err)
	}

	got, ok := c.Get(ctx, core.ProviderDeezer, "13631667", "don toliver")
	if !ok || !reflect.DeepEqual(got, want) {
		t.Errorf("Get = (%v, %v), want (%v, true)", got, ok, want)
	}
	assertStored(t, server, "unreleased:songs:v9:deezer:13631667:don toliver", time.Hour)
}

func TestRedisUnreleasedCache_KeyDependsOnProviderIDAndArtistName(t *testing.T) {
	_, client := newRedis(t)
	c := built(cache.NewRedisUnreleasedCache(client, testSignal()))
	ctx := t.Context()
	if err := c.Set(ctx, core.ProviderDeezer, "1", "right name", []core.UnreleasedSong{{GeniusID: 1}}, time.Hour); err != nil {
		t.Fatalf("Set: %v", err)
	}

	if _, ok := c.Get(ctx, core.ProviderDeezer, "1", "wrong name"); ok {
		t.Error("a different artist name hit the entry")
	}
	if _, ok := c.Get(ctx, core.ProviderDeezer, "2", "right name"); ok {
		t.Error("a different external id hit the entry")
	}
	if _, ok := c.Get(ctx, core.ProviderSpotify, "1", "right name"); ok {
		t.Error("a different provider hit the entry")
	}
}

func TestRedisUnreleasedCache_IgnoresEntriesWrittenUnderTheUnversionedKey(t *testing.T) {
	server, client := newRedis(t)
	c := built(cache.NewRedisUnreleasedCache(client, testSignal()))
	if err := server.Set("unreleased:songs:deezer:13631667:don toliver", `[{"genius_id":9,"title":"Released Single"}]`); err != nil {
		t.Fatalf("seed legacy entry: %v", err)
	}

	if songs, ok := c.Get(t.Context(), core.ProviderDeezer, "13631667", "don toliver"); ok {
		t.Errorf("Get served the legacy entry %v", songs)
	}
}
