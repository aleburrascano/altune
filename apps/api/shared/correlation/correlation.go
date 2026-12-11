package correlation

import (
	"altune/api/shared/ids"
	"errors"
)

const MaxLen = 64

var ErrInvalid = errors.New("invalid correlation id")

type ID string

func New() ID {
	return ID(ids.Real().String())
}

func Parse(raw string) (ID, error) {
	if raw == "" || len(raw) > MaxLen {
		return "", ErrInvalid
	}
	for i := 0; i < len(raw); i++ {
		if !wellFormedByte(raw[i]) {
			return "", ErrInvalid
		}
	}
	return ID(raw), nil
}

func Lenient(raw string) ID {
	id, err := Parse(raw)
	if err != nil {
		return ""
	}
	return id
}

func (id ID) String() string { return string(id) }

func (id ID) IsZero() bool { return id == "" }

func wellFormedByte(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_'
}
