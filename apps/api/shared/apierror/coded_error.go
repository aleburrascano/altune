package apierror

import (
	"strconv"
	"time"
)

func (k Kind) String() string {
	if name, ok := kindNames[k]; ok {
		return name
	}
	return "kind(" + strconv.Itoa(int(k)) + ")"
}

type Spelling int

const (
	SpellingLegacy Spelling = iota
	SpellingCurrent
)

type Code struct {
	name      string
	successor string
	kind      Kind
	title     string
}

func (c Code) String() string { return c.name }
func (c Code) Kind() Kind     { return c.kind }
func (c Code) Title() string  { return c.title }

func (c Code) In(s Spelling) string {
	if s == SpellingCurrent && c.successor != "" {
		return c.successor
	}
	return c.name
}

func (c Code) Spellings() []string {
	if c.successor == "" {
		return []string{c.name}
	}
	return []string{c.name, c.successor}
}

type CodedError struct {
	code       Code
	detail     string
	retryAfter time.Duration
}

func NewError(code Code, detail string) *CodedError {
	if code == (Code{}) {
		code = CodeInternal
	}
	if detail == "" {
		detail = code.title
	}
	return &CodedError{code: code, detail: detail}
}

func (e *CodedError) WithRetryAfter(wait time.Duration) *CodedError {
	retryable := *e
	retryable.retryAfter = max(wait, 0)
	return &retryable
}

func (e *CodedError) Is(target error) bool {
	other, ok := target.(*CodedError)
	return ok && other != nil && other.code == e.code
}

func (e *CodedError) Error() string             { return e.detail }
func (e *CodedError) Code() Code                { return e.code }
func (e *CodedError) RetryAfter() time.Duration { return e.retryAfter }
