package core

import "errors"

var (
	ErrFlusherConfig = errors.New("requestmetrics: flusher misconfigured")

	ErrInvalidOutcomeQuery = errors.New("requestmetrics: the outcome query cannot be answered")

	ErrOutcomeStoreUnavailable = errors.New("requestmetrics: the outcome store did not answer, try again later")
	ErrOutcomeRefused          = errors.New("requestmetrics: the outcome store refused a count it cannot hold, so a retry fails the same way")
	ErrOutcomeUnreadable       = errors.New("requestmetrics: a stored outcome row holds a value that is not a count")
)
