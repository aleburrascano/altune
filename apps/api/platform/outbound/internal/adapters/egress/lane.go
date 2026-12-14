package egress

import "altune/api/platform/outbound/internal/adapters/pacing"

var (
	BackgroundLane      = pacing.Background
	StrictLane          = pacing.Strict
	ErrNoSpareCapacity  = pacing.ErrNoSpareCapacity
	ErrBackgroundHalted = pacing.ErrBackgroundHalted
)
