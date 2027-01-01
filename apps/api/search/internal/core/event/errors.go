package event

import "errors"

type InvalidEventError struct{ Reason string }

func NewInvalidEventError(reason string) *InvalidEventError {
	return &InvalidEventError{Reason: reason}
}

func (e *InvalidEventError) Error() string {
	return e.Reason
}

var ErrIdentityStoreUnavailable = errors.New("identity store unavailable")
