package music

import (
	"errors"
	"fmt"
)

var ErrIllegalAcquisitionTransition = errors.New("illegal acquisition status transition")

type AcquisitionStatus int

const (
	AcquisitionPending AcquisitionStatus = iota
	AcquisitionReady
	AcquisitionFailed
)

const (
	acquisitionPendingWire = "pending"
	acquisitionReadyWire   = "ready"
	acquisitionFailedWire  = "failed"
)

type AcquisitionStatusName string

const (
	AcquisitionStatusPending AcquisitionStatusName = acquisitionPendingWire
	AcquisitionStatusReady   AcquisitionStatusName = acquisitionReadyWire
	AcquisitionStatusFailed  AcquisitionStatusName = acquisitionFailedWire
)

func (s AcquisitionStatus) Wire() AcquisitionStatusName {
	return AcquisitionStatusName(s.String())
}

func (s AcquisitionStatus) String() string {
	switch s {
	case AcquisitionPending:
		return acquisitionPendingWire
	case AcquisitionReady:
		return acquisitionReadyWire
	case AcquisitionFailed:
		return acquisitionFailedWire
	default:
		return "unknown"
	}
}

func ParseAcquisitionStatus(s string) (AcquisitionStatus, error) {
	switch s {
	case acquisitionPendingWire:
		return AcquisitionPending, nil
	case acquisitionReadyWire:
		return AcquisitionReady, nil
	case acquisitionFailedWire:
		return AcquisitionFailed, nil
	default:
		return 0, fmt.Errorf("unknown acquisition status: %s", s)
	}
}

func AcquisitionStatuses() []AcquisitionStatus {
	return []AcquisitionStatus{AcquisitionPending, AcquisitionReady, AcquisitionFailed}
}

type AcquisitionEvent int

const (
	EventMarkReady AcquisitionEvent = iota
	EventReplaceAudio
	EventMarkFailed
	EventFailPending
	EventRevertToPending
)

func AcquisitionEvents() []AcquisitionEvent {
	return []AcquisitionEvent{EventMarkReady, EventReplaceAudio, EventMarkFailed, EventFailPending, EventRevertToPending}
}

func (e AcquisitionEvent) String() string {
	switch e {
	case EventMarkReady:
		return "mark ready"
	case EventReplaceAudio:
		return "replace audio"
	case EventMarkFailed:
		return "mark failed"
	case EventFailPending:
		return "fail acquisition"
	case EventRevertToPending:
		return "revert to pending"
	default:
		return "unknown event"
	}
}

func illegalAcquisitionTransition(op string, from AcquisitionStatus) error {
	return fmt.Errorf("%w: %s from %s", ErrIllegalAcquisitionTransition, op, from)
}

func Transition(from AcquisitionStatus, event AcquisitionEvent) (AcquisitionStatus, error) {
	switch event {
	case EventMarkReady:
		return AcquisitionReady, nil
	case EventReplaceAudio:
		if from == AcquisitionReady {
			return AcquisitionReady, nil
		}
	case EventMarkFailed:
		if from != AcquisitionFailed {
			return AcquisitionFailed, nil
		}
	case EventFailPending:
		if from == AcquisitionPending {
			return AcquisitionFailed, nil
		}
	case EventRevertToPending:
		if from != AcquisitionPending {
			return AcquisitionPending, nil
		}
	}
	return from, illegalAcquisitionTransition(event.String(), from)
}

func ClaimableStatuses() []AcquisitionStatus { return []AcquisitionStatus{AcquisitionPending} }

func RetryableStatuses() []AcquisitionStatus { return []AcquisitionStatus{AcquisitionFailed} }

func UpgradableStatuses() []AcquisitionStatus { return []AcquisitionStatus{AcquisitionReady} }
