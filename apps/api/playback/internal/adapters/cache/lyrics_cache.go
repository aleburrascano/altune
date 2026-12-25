package cache

import (
	"altune/api/playback/internal/core"
	"altune/api/playback/internal/ports"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

const (
	positivePrefix = "discovery:dzlyrics:v2:"
	negativePrefix = "discovery:dzlyrics:neg:v2:"
	positiveTTL    = 90 * 24 * time.Hour
	negativeTTL    = 24 * time.Hour
	negativeMarker = "1"
)

var _ ports.LyricsCache = (*RedisLyricsCache)(nil)

type RedisLyricsCache struct {
	client *goredis.Client
}

func NewRedisLyricsCache(client *goredis.Client) *RedisLyricsCache {
	return &RedisLyricsCache{client: client}
}

type storedLyrics struct {
	Plain       string       `json:"Plain"`
	SyncedLines []storedLine `json:"SyncedLines"`
	Writers     []string     `json:"Writers"`
	Copyright   string       `json:"Copyright"`
}

type storedLine struct {
	Timecode     string `json:"Timecode"`
	Line         string `json:"Line"`
	Milliseconds int64  `json:"Milliseconds"`
	Duration     int64  `json:"Duration"`
}

func (c *RedisLyricsCache) Get(ctx context.Context, key string) (core.Lyrics, bool, error) {
	if c.client == nil {
		return core.EmptyLyrics(), false, nil
	}
	raw, err := c.client.Get(ctx, hashed(positivePrefix, key)).Bytes()
	if errors.Is(err, goredis.Nil) {
		return core.EmptyLyrics(), false, nil
	}
	if err != nil {
		return core.EmptyLyrics(), false, fmt.Errorf("read cached lyrics: %w", err)
	}
	var stored storedLyrics
	if err := json.Unmarshal(raw, &stored); err != nil {
		return core.EmptyLyrics(), false, fmt.Errorf("decode cached lyrics: %w", err)
	}
	return lyricsOf(stored), true, nil
}

func (c *RedisLyricsCache) Set(ctx context.Context, key string, lyrics core.Lyrics) error {
	if c.client == nil {
		return nil
	}
	blob, err := json.Marshal(storedOf(lyrics))
	if err != nil {
		return fmt.Errorf("encode lyrics for the cache: %w", err)
	}
	if err := c.client.Set(ctx, hashed(positivePrefix, key), blob, positiveTTL).Err(); err != nil {
		return fmt.Errorf("write cached lyrics: %w", err)
	}
	return nil
}

func (c *RedisLyricsCache) GetNegative(ctx context.Context, key string) (bool, error) {
	if c.client == nil {
		return false, nil
	}
	err := c.client.Get(ctx, hashed(negativePrefix, key)).Err()
	if errors.Is(err, goredis.Nil) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("read the no-lyrics marker: %w", err)
	}
	return true, nil
}

func (c *RedisLyricsCache) SetNegative(ctx context.Context, key string) error {
	if c.client == nil {
		return nil
	}
	if err := c.client.Set(ctx, hashed(negativePrefix, key), negativeMarker, negativeTTL).Err(); err != nil {
		return fmt.Errorf("write the no-lyrics marker: %w", err)
	}
	return nil
}

func hashed(prefix, key string) string {
	sum := sha256.Sum256([]byte(key))
	return fmt.Sprintf("%s%x", prefix, sum[:16])
}

func lyricsOf(s storedLyrics) core.Lyrics {
	out := core.EmptyLyrics()
	out.Plain, out.Copyright = s.Plain, s.Copyright
	out.Writers = append(out.Writers, s.Writers...)
	for _, l := range s.SyncedLines {
		out.SyncedLines = append(out.SyncedLines, core.SyncedLine{Timecode: l.Timecode, Line: l.Line, Milliseconds: l.Milliseconds, Duration: l.Duration})
	}
	return out
}

func storedOf(l core.Lyrics) storedLyrics {
	lines := make([]storedLine, len(l.SyncedLines))
	for i, ln := range l.SyncedLines {
		lines[i] = storedLine{Timecode: ln.Timecode, Line: ln.Line, Milliseconds: ln.Milliseconds, Duration: ln.Duration}
	}
	return storedLyrics{Plain: l.Plain, SyncedLines: lines, Writers: append([]string{}, l.Writers...), Copyright: l.Copyright}
}
