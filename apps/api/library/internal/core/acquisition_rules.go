package core

import (
	"altune/api/shared/music"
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

func FailPendingTransition() (from []DownloadStatus, to DownloadStatus) {
	for _, status := range AcquisitionStatuses() {
		if next, err := Transition(status, EventFailPending); err == nil {
			from, to = append(from, status), next
		}
	}
	return from, to
}

func illegalTransition(op string, from DownloadStatus) error {
	return fmt.Errorf("%w: %s from %s", ErrIllegalAcquisitionTransition, op, from)
}
