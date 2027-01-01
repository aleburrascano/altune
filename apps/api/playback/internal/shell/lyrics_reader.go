package shell

import (
	"altune/api/playback/internal/core"
	"altune/api/playback/internal/ports"
	"altune/api/shared/logging"
	"context"
	"fmt"
	"log/slog"
)

type LyricsReader struct {
	source  ports.LyricsSource
	cache   ports.LyricsCache
	metrics ports.LyricsCacheMetrics
}

func NewLyricsReader(source ports.LyricsSource, cache ports.LyricsCache, metrics ports.LyricsCacheMetrics) (*LyricsReader, error) {
	switch {
	case source == nil:
		return nil, fmt.Errorf("NewLyricsReader: the lyrics source: %w", core.ErrCollaboratorRequired)
	case cache == nil:
		return nil, fmt.Errorf("NewLyricsReader: the lyrics cache: %w", core.ErrCollaboratorRequired)
	case metrics == nil:
		return nil, fmt.Errorf("NewLyricsReader: the lyrics cache metrics: %w", core.ErrCollaboratorRequired)
	}
	return &LyricsReader{source: source, cache: cache, metrics: metrics}, nil
}

func (r *LyricsReader) Read(ctx context.Context, q core.LyricsQuery) core.LyricsAnswer {
	key := q.CacheKey()
	if lyrics, known := r.cached(ctx, key); known {
		r.metrics.LyricsCacheHit()
		return core.LyricsAnswer{Lyrics: lyrics}
	}
	r.metrics.LyricsCacheMiss()
	lyrics, err := r.fetch(ctx, q)
	if err != nil {
		slog.WarnContext(ctx, "playback.lyrics.degraded", logging.KeyError, err)
		return core.LyricsAnswer{Lyrics: core.EmptyLyrics(), Degraded: true}
	}
	r.remember(ctx, key, lyrics)
	return core.LyricsAnswer{Lyrics: lyrics}
}

func (r *LyricsReader) cached(ctx context.Context, key string) (core.Lyrics, bool) {
	if key == "" {
		return core.EmptyLyrics(), false
	}
	lyrics, found, err := r.cache.Get(ctx, key)
	if err != nil {
		slog.WarnContext(ctx, "playback.lyrics.cache_read_failed", logging.KeyError, err)
		return core.EmptyLyrics(), false
	}
	if found {
		return lyrics, true
	}
	none, err := r.cache.GetNegative(ctx, key)
	if err != nil {
		slog.WarnContext(ctx, "playback.lyrics.cache_read_failed", logging.KeyError, err)
		return core.EmptyLyrics(), false
	}
	return core.EmptyLyrics(), none
}

func (r *LyricsReader) fetch(ctx context.Context, q core.LyricsQuery) (core.Lyrics, error) {
	trackID, err := r.source.ResolveTrackID(ctx, q.Artist(), q.Title())
	if err != nil {
		return core.EmptyLyrics(), fmt.Errorf("resolve the deezer track: %w", err)
	}
	if trackID == "" {
		return core.EmptyLyrics(), nil
	}
	lyrics, err := r.source.Lookup(ctx, trackID)
	if err != nil {
		return core.EmptyLyrics(), fmt.Errorf("look up the lyrics of deezer track %s: %w", trackID, err)
	}
	if lyrics.IsZero() {
		return core.EmptyLyrics(), nil
	}
	return lyrics, nil
}

func (r *LyricsReader) remember(ctx context.Context, key string, lyrics core.Lyrics) {
	if key == "" {
		return
	}
	write := func() error { return r.cache.SetNegative(ctx, key) }
	if !lyrics.IsZero() {
		write = func() error { return r.cache.Set(ctx, key, lyrics) }
	}
	if err := write(); err != nil {
		slog.WarnContext(ctx, "playback.lyrics.cache_write_failed", logging.KeyError, err)
	}
}
