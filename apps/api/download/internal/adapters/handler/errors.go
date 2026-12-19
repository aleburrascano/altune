package handler

import (
	"altune/api/download/internal/core"
	"altune/api/shared/apierror"
	"errors"
	"fmt"
)

var (
	errTrackNotFound  = apierror.NewError(apierror.CodeCatalogTrackNotFound, "track not found")
	errTrackNotFailed = apierror.NewError(apierror.CodeAcquisitionRetryNotFailed, "track is not in failed state")
	errTrackNoAudio   = apierror.NewError(apierror.CodeAcquisitionReacquireNotReady, "track has no audio to replace")
	errCoolingDown    = apierror.NewError(apierror.CodeAcquisitionCooldownActive, "cooldown active, try again later")
	errJobInFlight    = apierror.NewError(apierror.CodeAcquisitionJobInFlight, core.ScheduleJobInFlight.String())
	errShuttingDown   = apierror.NewError(apierror.CodeAcquisitionShuttingDown, core.ScheduleShuttingDown.String())
	errPaused         = apierror.NewError(apierror.CodeAcquisitionPaused, core.SchedulePaused.String())
)

var errInvalidTrackID = apierror.NewError(apierror.CodeCatalogInvalidTrackID, "invalid track ID")

var errWriteRateLimited = apierror.NewError(apierror.CodeAcquisitionRateLimited, "too many retry or re-download requests, try again later")

var errUnavailable = apierror.NewError(apierror.CodeServiceUnavailable, "")

func RefusalOf(admission core.Admission) error {
	switch admission.Outcome {
	case core.AdmissionGranted:
		return nil
	case core.AdmissionTrackNotFailed:
		return errTrackNotFailed
	case core.AdmissionTrackHasNoAudio:
		return errTrackNoAudio
	case core.AdmissionCoolingDown:
		return errCoolingDown.WithRetryAfter(admission.RetryAfter)
	case core.AdmissionJobInFlight:
		return errJobInFlight
	case core.AdmissionShuttingDown:
		return errShuttingDown
	case core.AdmissionPaused:
		return errPaused
	case core.AdmissionTrackMissing:
		return errTrackNotFound
	}
	return fmt.Errorf("unknown admission outcome %d", admission.Outcome)
}

func MapError(err error) error {
	if errors.Is(err, core.ErrTrackNotFound) {
		return errTrackNotFound
	}
	if kind, ok := core.KindOf(err); ok && kind == core.KindUnavailable {
		return errUnavailable
	}
	return err
}
