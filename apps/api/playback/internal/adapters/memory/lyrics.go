package memory

import (
	"altune/api/playback/internal/core"
	"altune/api/playback/internal/ports"
	"context"
	"sync"
	"sync/atomic"
)

var (
	_ ports.LyricsSource       = (*LyricsSource)(nil)
	_ ports.LyricsCache        = (*LyricsCache)(nil)
	_ ports.LyricsCacheMetrics = (*LyricsCacheCounts)(nil)
)

type LyricsCacheCounts struct {
	hits   atomic.Int64
	misses atomic.Int64
}

func (c *LyricsCacheCounts) LyricsCacheHit()  { c.hits.Add(1) }
func (c *LyricsCacheCounts) LyricsCacheMiss() { c.misses.Add(1) }
func (c *LyricsCacheCounts) Hits() int64      { return c.hits.Load() }
func (c *LyricsCacheCounts) Misses() int64    { return c.misses.Load() }

type LyricsSource struct {
	mu         sync.Mutex
	TrackID    string
	Lyrics     core.Lyrics
	ResolveErr error
	LookupErr  error
	calls      int
}

func (s *LyricsSource) ResolveTrackID(context.Context, string, string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls++
	return s.TrackID, s.ResolveErr
}

func (s *LyricsSource) Lookup(context.Context, string) (core.Lyrics, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls++
	if s.LookupErr != nil {
		return core.EmptyLyrics(), s.LookupErr
	}
	return s.Lyrics, nil
}

func (s *LyricsSource) Calls() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calls
}

type LyricsCache struct {
	mu       sync.Mutex
	found    map[string]core.Lyrics
	negative map[string]bool
	Err      error
}

func NewLyricsCache() *LyricsCache {
	return &LyricsCache{found: map[string]core.Lyrics{}, negative: map[string]bool{}}
}

func (c *LyricsCache) Get(_ context.Context, key string) (core.Lyrics, bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.Err != nil {
		return core.EmptyLyrics(), false, c.Err
	}
	l, ok := c.found[key]
	return l, ok, nil
}

func (c *LyricsCache) Set(_ context.Context, key string, l core.Lyrics) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.Err != nil {
		return c.Err
	}
	c.found[key] = l
	return nil
}

func (c *LyricsCache) GetNegative(_ context.Context, key string) (bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.Err != nil {
		return false, c.Err
	}
	return c.negative[key], nil
}

func (c *LyricsCache) SetNegative(_ context.Context, key string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.Err != nil {
		return c.Err
	}
	c.negative[key] = true
	return nil
}

func (c *LyricsCache) Keys() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	keys := make([]string, 0, len(c.found)+len(c.negative))
	for k := range c.found {
		keys = append(keys, k)
	}
	for k := range c.negative {
		keys = append(keys, "neg:"+k)
	}
	return keys
}
