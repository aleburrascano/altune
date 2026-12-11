package handler

import (
	"altune/api/platform/monitoring/internal/domain"
	apierror "altune/api/shared/apierror"
	"errors"
)

func mapClientEventError(err error) error {
	var invalid *domain.InvalidClientEventError
	if errors.As(err, &invalid) {
		return apierror.NewError(apierror.CodeDiscoveryInvalidEvent, invalid.Reason)
	}
	return err
}

func mapOpenEventError(err error) error {
	var full *domain.OpenEventsFullError
	if errors.As(err, &full) {
		return apierror.NewError(apierror.CodeDiscoveryRateLimited, "too many requests, try again later").WithRetryAfter(full.RetryAfter)
	}
	if errors.Is(err, domain.ErrOpenEventNotAccepted) {
		return apierror.NewError(apierror.CodeDiscoveryInvalidEventType, "invalid event type")
	}
	return mapClientEventError(err)
}

var (
	errPrincipalRequired         = apierror.NewError(apierror.CodeObservePrincipalRequired, "overseer principal required")
	errDiscographyQualityTimeout = apierror.NewError(apierror.CodeObserveQualityTimeout, "discography quality query timed out")
	errEventFeedUnavailable      = apierror.NewError(apierror.CodeObserveEventFeedDown, "event feed unavailable")
	errStreamSubscriberLimit     = apierror.NewError(apierror.CodeObserveStreamLimit, "too many observe streams open")
	errStreamingUnsupported      = apierror.NewError(apierror.CodeObserveStreamingUnsupported, "streaming unsupported")
)

func invalidGroupBy(cause error) error {
	return apierror.NewError(apierror.CodeObserveInvalidGroupBy, cause.Error())
}

func streamUnavailable(stream string) error {
	return apierror.NewError(apierror.CodeObserveStreamUnavailable, stream+" stream unavailable")
}
