package find

import "errors"

var (
	ErrEmptyQuery   = errors.New("the query has no words")
	ErrQueryTooLong = errors.New("the query is too long")
)

type SourceErrorReason int

const (
	SourceFailed SourceErrorReason = iota + 1
	SourceTimedOut
	SourceRefused
)

type SourceError struct {
	Reason SourceErrorReason
	Err    error
}

func (e *SourceError) Error() string { return "the music source did not answer: " + e.Err.Error() }

func (e *SourceError) Unwrap() error { return e.Err }
