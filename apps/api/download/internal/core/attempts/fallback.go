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

type FallbackWindows struct {
	given bool
}

func (w *FallbackWindows) Spent(fallback Fallback) bool {
	if fallback == NoFallback {
		return false
	}
	spent := w.given
	w.given = true
	return spent
}

type FinalPick int

const (
	KeepFallback FinalPick = iota + 1
	KeepBestHold
	BelowFloor
	NoneAccepted
)

type Holds struct {
	Fallback Fallback
	Best     Standing
	BestHeld bool
}

func (h Holds) Final(floor float64) FinalPick {
	switch {
	case h.Fallback == FallbackHeld:
		return KeepFallback
	case !h.BestHeld:
		return NoneAccepted
	case !h.Best.Clears(floor):
		return BelowFloor
	default:
		return KeepBestHold
	}
}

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
