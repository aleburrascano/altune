package attempts_test

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/core/attempts"
	"fmt"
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

func TestFallbackWindows_AHeldFallbackGetsOneMoreWindowThenTheSearchStops(t *testing.T) {
	var windows attempts.FallbackWindows

	got := []bool{
		windows.Spent(attempts.NoFallback),
		windows.Spent(attempts.NoFallback),
		windows.Spent(attempts.FallbackHeld),
		windows.Spent(attempts.FallbackHeld),
		windows.Spent(attempts.FallbackHeld),
	}

	want := []bool{false, false, false, true, true}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("Spent over the windows = %v, want %v: no fallback never stops the search, and a held one allows exactly one more window", got, want)
	}
}

func TestHolds_TheFallbackWinsThenTheBestHoldIfItClearsTheFloor(t *testing.T) {
	clears := attempts.Standing{Confidence: 0.5}
	below := attempts.Standing{Confidence: 0.49}
	tests := []struct {
		name  string
		holds attempts.Holds
		want  attempts.FinalPick
	}{
		{"a held fallback beats a best hold that clears", attempts.Holds{Fallback: attempts.FallbackHeld, Best: clears, BestHeld: true}, attempts.KeepFallback},
		{"a held fallback with no best hold", attempts.Holds{Fallback: attempts.FallbackHeld}, attempts.KeepFallback},
		{"nothing held", attempts.Holds{}, attempts.NoneAccepted},
		{"a best hold below the floor", attempts.Holds{Best: below, BestHeld: true}, attempts.BelowFloor},
		{"a best hold exactly at the floor", attempts.Holds{Best: clears, BestHeld: true}, attempts.KeepBestHold},
		{"a standing that is not held is not a hold", attempts.Holds{Best: clears}, attempts.NoneAccepted},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.holds.Final(0.5); got != tt.want {
				t.Errorf("Final(0.5) for %+v = %v, want %v", tt.holds, got, tt.want)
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
