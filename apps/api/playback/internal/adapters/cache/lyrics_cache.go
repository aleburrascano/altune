package cache

import (
	"altune/api/playback/internal/core"
	"altune/api/playback/internal/ports"
	"context"

	goredis "github.com/redis/go-redis/v9"
)

var _ ports.LyricsCache = (*RedisLyricsCache)(nil)

type RedisLyricsCache struct {
	client *goredis.Client
}

func NewRedisLyricsCache(client *goredis.Client) *RedisLyricsCache {
	return &RedisLyricsCache{client: client}
}

func (c *RedisLyricsCache) Get(context.Context, string) (core.Lyrics, bool, error) {
	return core.Lyrics{}, false, nil
}

func (c *RedisLyricsCache) Set(context.Context, string, core.Lyrics) error { return nil }

func (c *RedisLyricsCache) GetNegative(context.Context, string) (bool, error) { return false, nil }

func (c *RedisLyricsCache) SetNegative(context.Context, string) error { return nil }
