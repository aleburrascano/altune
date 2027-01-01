package store

import (
	"errors"
	"fmt"
	"time"
)

var ErrBusy = errors.New("the host has no spare capacity for the fill now")

type RefusedError struct {
	RetryAfter time.Duration
	Err        error
}

func (e *RefusedError) Error() string {
	return fmt.Sprintf("the host refused the fill, retry after %s: %v", e.RetryAfter, e.Err)
}

func (e *RefusedError) Unwrap() error { return e.Err }
