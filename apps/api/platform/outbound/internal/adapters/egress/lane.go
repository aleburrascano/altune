package egress

import "altune/api/platform/outbound/internal/adapters/pacing"

var (
	BackgroundLane      = pacing.Background
	PatientLane         = pacing.PatientBackground
	StrictLane          = pacing.Strict
	ErrNoSpareCapacity  = pacing.ErrNoSpareCapacity
	ErrBackgroundHalted = pacing.ErrBackgroundHalted
	HostRefused         = pacing.Refused
	TrackRefusals       = pacing.TrackRefusals
	OnRefusal           = pacing.OnRefusal
)
