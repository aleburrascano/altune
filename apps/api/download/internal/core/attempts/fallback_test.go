package attempts_test

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/core/attempts"
	"testing"
)

func TestStreamOf_OnlyTheMuxedFallbackFormatIsMuxed(t *testing.T) {
	tests := []struct {
		name   string
		format core.SourceFormat
		want   attempts.Stream
	}{
		{"the muxed fallback format", core.SourceFormat{ID: core.MuxedFallbackFormatID, Kbps: 96}, attempts.Muxed},
		{"an audio-only format", core.SourceFormat{ID: "hls_aac_160k", Kbps: 160}, attempts.AudioOnly},
		{"a format the fetcher did not name", core.SourceFormat{}, attempts.AudioOnly},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := attempts.StreamOf(tt.format); got != tt.want {
				t.Errorf("StreamOf(%+v) = %v, want %v", tt.format, got, tt.want)
			}
		})
	}
}

func TestMoveFor_AnAcceptedFileIsKeptHeldOrWeighedByItsStreamAndTheHeldFallback(t *testing.T) {
	tests := []struct {
		name     string
		accepted attempts.Stream
		fallback attempts.Fallback
		want     attempts.Move
	}{
		{"audio-only with no fallback is kept at once", attempts.AudioOnly, attempts.NoFallback, attempts.KeepNow},
		{"audio-only beside a held fallback is weighed against it", attempts.AudioOnly, attempts.FallbackHeld, attempts.WeighAgainstFallback},
		{"the first muxed file is held as the fallback", attempts.Muxed, attempts.NoFallback, attempts.HoldAsFallback},
		{"a second muxed file is dropped, so the first stays", attempts.Muxed, attempts.FallbackHeld, attempts.DropFile},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := attempts.MoveFor(tt.accepted, tt.fallback); got != tt.want {
				t.Errorf("MoveFor(%v, %v) = %v, want %v", tt.accepted, tt.fallback, got, tt.want)
			}
		})
	}
}
