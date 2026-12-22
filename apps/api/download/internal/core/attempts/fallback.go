package attempts

import "altune/api/download/internal/core"

type Stream int

const (
	AudioOnly Stream = iota
	Muxed
)

func StreamOf(format core.SourceFormat) Stream {
	if format.ID == core.MuxedFallbackFormatID {
		return Muxed
	}
	return AudioOnly
}

type Fallback int

const (
	NoFallback Fallback = iota
	FallbackHeld
)

type Move int

const (
	KeepNow Move = iota + 1
	WeighAgainstFallback
	HoldAsFallback
	DropFile
)

func MoveFor(accepted Stream, fallback Fallback) Move {
	switch {
	case accepted == AudioOnly && fallback == NoFallback:
		return KeepNow
	case accepted == AudioOnly:
		return WeighAgainstFallback
	case fallback == NoFallback:
		return HoldAsFallback
	default:
		return DropFile
	}
}
