package cache_test

import (
	"altune/api/playback/internal/adapters/cache"
	"altune/api/playback/internal/core"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	goredis "github.com/redis/go-redis/v9"
)

const (
	humbleKey     = "humble kendrick lamar"
	humbleKeyHash = "432522d092e990b60aed5164042056aa"
)

func newRedis(t *testing.T) (*miniredis.Miniredis, *cache.RedisLyricsCache) {
	t.Helper()
	server := miniredis.RunT(t)
	client := goredis.NewClient(&goredis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	return server, cache.NewRedisLyricsCache(client)
}

func TestRedisLyricsCache_WritesUnderTheKeysSearchUsedForNinetyDays(t *testing.T) {
	server, c := newRedis(t)

	if err := c.Set(t.Context(), humbleKey, core.Lyrics{Plain: "x"}); err != nil {
		t.Fatalf("Set: %v", err)
	}
	if err := c.SetNegative(t.Context(), humbleKey); err != nil {
		t.Fatalf("SetNegative: %v", err)
	}

	for key, ttl := range map[string]time.Duration{
		"discovery:dzlyrics:v2:" + humbleKeyHash:     90 * 24 * time.Hour,
		"discovery:dzlyrics:neg:v2:" + humbleKeyHash: 24 * time.Hour,
	} {
		if !server.Exists(key) {
			t.Fatalf("key %q not stored, have %v", key, server.Keys())
		}
		if got := server.TTL(key); got != ttl {
			t.Errorf("TTL of %q = %v, want %v", key, got, ttl)
		}
	}
	if got, _ := server.Get("discovery:dzlyrics:neg:v2:" + humbleKeyHash); got != "1" {
		t.Errorf("negative marker = %q, want 1", got)
	}
}

func TestRedisLyricsCache_ReadsTheLyricsSearchCached(t *testing.T) {
	server, c := newRedis(t)
	written := `{"Plain":"Sit down","SyncedLines":[{"Timecode":"[00:01.00]","Line":"Sit down","Milliseconds":1000,"Duration":500}],"Writers":["K. Duckworth"],"Copyright":"© 2017"}`
	if err := server.Set("discovery:dzlyrics:v2:"+humbleKeyHash, written); err != nil {
		t.Fatalf("seed: %v", err)
	}

	got, found, err := c.Get(t.Context(), humbleKey)

	if err != nil || !found {
		t.Fatalf("Get = (%v, %v), want the entry search wrote", found, err)
	}
	want := core.SyncedLine{Timecode: "[00:01.00]", Line: "Sit down", Milliseconds: 1000, Duration: 500}
	if got.Plain != "Sit down" || got.Copyright != "© 2017" || len(got.Writers) != 1 || len(got.SyncedLines) != 1 || got.SyncedLines[0] != want {
		t.Errorf("Get = %+v, want every field search wrote", got)
	}
}

func TestRedisLyricsCache_RoundTripsAndKeepsNegativesApart(t *testing.T) {
	_, c := newRedis(t)
	ctx := t.Context()

	if _, found, err := c.Get(ctx, "never"); found || err != nil {
		t.Errorf("Get(never set) = (%v, %v), want a clean miss", found, err)
	}
	if neg, err := c.GetNegative(ctx, "never"); neg || err != nil {
		t.Errorf("GetNegative(never set) = (%v, %v), want a clean miss", neg, err)
	}
	if err := c.SetNegative(ctx, "gone"); err != nil {
		t.Fatalf("SetNegative: %v", err)
	}
	if _, found, _ := c.Get(ctx, "gone"); found {
		t.Error("a negative marker reads as lyrics")
	}
	if err := c.Set(ctx, "here", core.Lyrics{Plain: "la", SyncedLines: []core.SyncedLine{}, Writers: []string{}}); err != nil {
		t.Fatalf("Set: %v", err)
	}
	if got, found, err := c.Get(ctx, "here"); !found || err != nil || got.Plain != "la" {
		t.Errorf("Get = (%+v, %v, %v), want the stored lyrics", got, found, err)
	}
}

func TestRedisLyricsCache_WithoutRedisEveryCallIsAQuietMiss(t *testing.T) {
	c := cache.NewRedisLyricsCache(nil)
	ctx := t.Context()

	if _, found, err := c.Get(ctx, humbleKey); found || err != nil {
		t.Errorf("Get = (%v, %v), want a miss", found, err)
	}
	if neg, err := c.GetNegative(ctx, humbleKey); neg || err != nil {
		t.Errorf("GetNegative = (%v, %v), want a miss", neg, err)
	}
	if err := c.Set(ctx, humbleKey, core.Lyrics{}); err != nil {
		t.Errorf("Set = %v, want nil", err)
	}
	if err := c.SetNegative(ctx, humbleKey); err != nil {
		t.Errorf("SetNegative = %v, want nil", err)
	}
}

func TestRedisLyricsCache_AnUnreachableRedisIsAnError(t *testing.T) {
	client := goredis.NewClient(&goredis.Options{Addr: "127.0.0.1:1", MaxRetries: -1, DialTimeout: 50 * time.Millisecond})
	t.Cleanup(func() { _ = client.Close() })
	c := cache.NewRedisLyricsCache(client)

	if _, _, err := c.Get(t.Context(), humbleKey); err == nil {
		t.Error("Get on an unreachable Redis = nil error, want the failure")
	}
}
