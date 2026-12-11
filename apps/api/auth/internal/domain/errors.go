package domain

import "errors"

type RejectionError struct {
	Kind    Kind
	Message string
	Reasons []string
}

func (f *RejectionError) Error() string { return f.Kind.String() + ": " + f.Message }

func Reject(kind Kind, message string) *RejectionError {
	return &RejectionError{Kind: kind, Message: message}
}

func KindOf(err error) (Kind, bool) {
	var f *RejectionError
	if errors.As(err, &f) {
		return f.Kind, true
	}
	return Kind{}, false
}

var (
	ErrNotFound = errors.New("auth: not found")
	ErrConflict = errors.New("auth: conflict")
)
