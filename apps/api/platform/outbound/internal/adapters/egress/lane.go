package egress

import "altune/api/platform/outbound/internal/adapters/pacing"

var (
	BackgroundLane     = pacing.Background
	ErrNoSpareCapacity = pacing.ErrNoSpareCapacity
)
