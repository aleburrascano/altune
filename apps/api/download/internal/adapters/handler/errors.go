package handler

import (
	"altune/api/download/internal/core"
	"altune/api/shared/apierror"
	"errors"
	"time"
)

type retryAfterer interface {
	RetryAfter() time.Duration
}

var wireErrors = []struct {
	domain error
	wire   *apierror.CodedError
}{
	{core.ErrRetryNotFailed, apierror.NewError(apierror.CodeAcquisitionRetryNotFailed, core.ErrRetryNotFailed.Error())},
	{core.ErrCooldownActive, apierror.NewError(apierror.CodeAcquisitionCooldownActive, core.ErrCooldownActive.Error())},
	{core.ErrReacquireNotReady, apierror.NewError(apierror.CodeAcquisitionReacquireNotReady, core.ErrReacquireNotReady.Error())},
	{core.ErrTrackJobInFlight, apierror.NewError(apierror.CodeAcquisitionJobInFlight, core.ErrTrackJobInFlight.Error())},
	{core.ErrSchedulerShutdown, apierror.NewError(apierror.CodeAcquisitionShuttingDown, core.ErrSchedulerShutdown.Error())},
	{core.ErrAcquisitionPaused, apierror.NewError(apierror.CodeAcquisitionPaused, core.ErrAcquisitionPaused.Error())},
	{core.ErrTrackNotFound, apierror.NewError(apierror.CodeCatalogTrackNotFound, "track not found")},
}

var errInvalidTrackID = apierror.NewError(apierror.CodeCatalogInvalidTrackID, "invalid track ID")

var errWriteRateLimited = apierror.NewError(apierror.CodeAcquisitionRateLimited, "too many retry or re-download requests, try again later")

var errUnavailable = apierror.NewError(apierror.CodeServiceUnavailable, "")

func MapError(err error) error {
	for _, row := range wireErrors {
		if !errors.Is(err, row.domain) {
			continue
		}
		var retryable retryAfterer
		if errors.As(err, &retryable) {
			return row.wire.WithRetryAfter(retryable.RetryAfter())
		}
		return row.wire
	}
	if kind, ok := core.KindOf(err); ok && kind == core.KindUnavailable {
		return errUnavailable
	}
	return err
}
