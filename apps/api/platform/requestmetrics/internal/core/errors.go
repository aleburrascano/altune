package core

import "errors"

var (
	ErrMisconfigured = errors.New("requestmetrics: a part was built without what it needs")

	errInvalidOutcomeQuery = errors.New("requestmetrics: the outcome query cannot be answered")

	ErrOutcomeStoreUnavailable = errors.New("requestmetrics: the outcome store did not answer, try again later")
	ErrOutcomeRefused          = errors.New("requestmetrics: the outcome store refused a count it cannot hold, so a retry fails the same way")
	ErrOutcomeUnreadable       = errors.New("requestmetrics: a stored outcome row holds a value that is not a count")

	ErrOutcomesDropped = errors.New("requestmetrics: outcome rows were dropped, since the ledger holds a bounded number of hours")

	ErrOutcomesNotWritten = errors.New("requestmetrics: the flush wrote none of its rows")
)
