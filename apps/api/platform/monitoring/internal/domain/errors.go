package domain

import (
	"errors"
	"time"
)

type OpenEventsFullError struct {
	RetryAfter time.Duration
}

func (e *OpenEventsFullError) Error() string {
	return "the daily ceiling of signed-out events is reached"
}

var ErrClientEventsUnavailable = errors.New("client event store unavailable")

type InvalidClientEventError struct {
	Reason string
}

func (e *InvalidClientEventError) Error() string {
	return e.Reason
}

func NewInvalidClientEventError(reason string) *InvalidClientEventError {
	return &InvalidClientEventError{Reason: reason}
}
