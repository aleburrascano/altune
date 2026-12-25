package deezer

import (
	"altune/api/playback/internal/core"
	"altune/api/playback/internal/ports"
	"altune/api/shared/clock"
	"context"
	"net/http"
)

var _ ports.LyricsSource = (*LyricsSource)(nil)

type LyricsSource struct {
	client *http.Client
	now    clock.Func
}

func NewLyricsSource(client *http.Client, now clock.Func) (*LyricsSource, error) {
	return &LyricsSource{client: client, now: now}, nil
}

func (s *LyricsSource) ResolveTrackID(context.Context, string, string) (string, error) {
	return "", nil
}

func (s *LyricsSource) Lookup(context.Context, string) (core.Lyrics, error) {
	return core.Lyrics{}, nil
}
