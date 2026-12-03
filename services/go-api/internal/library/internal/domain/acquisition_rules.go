package domain

import (
	"altune/go-api/internal/shared/music"
	"fmt"
)

type (
	DownloadStatus   = music.AcquisitionStatus
	AcquisitionEvent = music.AcquisitionEvent
)

const (
	AcquisitionPending = music.AcquisitionPending
	AcquisitionReady   = music.AcquisitionReady
	AcquisitionFailed  = music.AcquisitionFailed

	EventMarkReady       = music.EventMarkReady
	EventReplaceAudio    = music.EventReplaceAudio
	EventMarkFailed      = music.EventMarkFailed
	EventFailPending     = music.EventFailPending
	EventRevertToPending = music.EventRevertToPending
)

var (
	ErrIllegalAcquisitionTransition = music.ErrIllegalAcquisitionTransition
	ParseAcquisitionStatus          = music.ParseAcquisitionStatus
	AcquisitionStatuses             = music.AcquisitionStatuses
	AcquisitionEvents               = music.AcquisitionEvents
	Transition                      = music.Transition
	ClaimableStatuses               = music.ClaimableStatuses
	RetryableStatuses               = music.RetryableStatuses
	UpgradableStatuses              = music.UpgradableStatuses
)

func illegalTransition(op string, from DownloadStatus) error {
	return fmt.Errorf("%w: %s from %s", ErrIllegalAcquisitionTransition, op, from)
}
