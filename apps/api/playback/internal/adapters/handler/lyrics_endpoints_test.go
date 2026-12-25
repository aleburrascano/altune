package handler_test

import (
	"altune/api/playback/internal/adapters/handler"
	"altune/api/playback/internal/ports"
	"altune/api/playback/internal/shell"
	"altune/api/shared/clock"
	"testing"
)

type noopLyricsMetrics struct{}

func (noopLyricsMetrics) LyricsRateLimited() {}

func newLyricsHandler(t *testing.T, source ports.LyricsSource, cache ports.LyricsCache) *handler.LyricsHandler {
	t.Helper()
	reader, err := shell.NewLyricsReader(source, cache)
	if err != nil {
		t.Fatalf("NewLyricsReader: %v", err)
	}
	h, err := handler.NewLyricsHandler(handler.LyricsHandlerDeps{Reader: reader, Clock: clock.Now, Metrics: noopLyricsMetrics{}})
	if err != nil {
		t.Fatalf("NewLyricsHandler: %v", err)
	}
	return h
}
