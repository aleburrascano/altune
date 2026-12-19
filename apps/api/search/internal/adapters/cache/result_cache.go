package cache

import (
	"altune/api/search/internal/core"
	"altune/api/shared/logging"
	"context"
	"log/slog"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

const (
	resultCachePrefix = "discovery:results:v5:"
	resultCacheTTL    = 45 * time.Second

	heldSlatePrefix = "discovery:heldslate:v5:"
	heldSlateTTL    = 30 * time.Minute
)

type RedisResultCache struct {
	base RedisNameKeyedCache[[]core.SearchResult]
}

func newRedisResultCache(
	client *goredis.Client,
	prefix string,
	ttl time.Duration,
	signal *Signal,
) (*RedisResultCache, error) {
	base, err := newRedisJSON(client, signal)
	if err != nil {
		return nil, err
	}
	return &RedisResultCache{
		base: RedisNameKeyedCache[[]core.SearchResult]{
			redisJSON: base,
			posPrefix: prefix,
			posTTL:    ttl,
			empty:     func() []core.SearchResult { return nil },
		},
	}, nil
}

func NewRedisResultCache(client *goredis.Client, signal *Signal) (*RedisResultCache, error) {
	return newRedisResultCache(client, resultCachePrefix, resultCacheTTL, signal)
}

func NewRedisHeldSlateCache(client *goredis.Client, signal *Signal) (*RedisResultCache, error) {
	return newRedisResultCache(client, heldSlatePrefix, heldSlateTTL, signal)
}

func (c *RedisResultCache) Get(ctx context.Context, key string) ([]core.SearchResult, bool) {
	results, hit, _ := c.base.Get(ctx, key)
	return results, hit
}

func (c *RedisResultCache) Set(ctx context.Context, key string, results []core.SearchResult) {
	if err := c.base.Set(ctx, key, results); err != nil {
		slog.WarnContext(ctx, "search.result_cache_set_failed", logging.KeyError, err)
	}
}

const providerResultPrefix = "discovery:provider:v4:"

type RedisProviderResultCache struct {
	redisJSON
	ttl time.Duration
}

func NewRedisProviderResultCache(client *goredis.Client, signal *Signal, ttl time.Duration) (*RedisProviderResultCache, error) {
	base, err := newRedisJSON(client, signal)
	if err != nil {
		return nil, err
	}
	return &RedisProviderResultCache{redisJSON: base, ttl: ttl}, nil
}

func (c *RedisProviderResultCache) Get(ctx context.Context, provider core.Provider, key string) ([]core.SearchResult, bool) {
	if c.disabled() {
		return nil, false
	}
	return getJSON[[]core.SearchResult](ctx, c.redisJSON, c.redisKey(provider, key))
}

func (c *RedisProviderResultCache) Set(ctx context.Context, provider core.Provider, key string, results []core.SearchResult) {
	if c.disabled() {
		return
	}
	if results == nil {
		results = []core.SearchResult{}
	}
	_ = c.setJSON(ctx, c.redisKey(provider, key), results, c.ttl)
}

func (c *RedisProviderResultCache) redisKey(provider core.Provider, key string) string {
	return hashKey(providerResultPrefix, provider.String()+"|"+key)
}
