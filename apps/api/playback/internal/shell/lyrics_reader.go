package shell

import (
	"altune/api/playback/internal/core"
	"altune/api/playback/internal/ports"
	"context"
)

type LyricsReader struct {
	source ports.LyricsSource
	cache  ports.LyricsCache
}

func NewLyricsReader(source ports.LyricsSource, cache ports.LyricsCache) (*LyricsReader, error) {
	return &LyricsReader{source: source, cache: cache}, nil
}

func (r *LyricsReader) Read(ctx context.Context, q core.LyricsQuery) core.LyricsAnswer {
	return core.LyricsAnswer{}
}
