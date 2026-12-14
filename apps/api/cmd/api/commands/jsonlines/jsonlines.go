package jsonlines

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

const (
	firstLineBytes = 64 << 10
	maxLineBytes   = 16 << 20
)

type Validator interface {
	Validate() error
}

var ErrEmpty = errors.New("the input holds no lines")

func validate[T any](v *T) error {
	checked, ok := any(v).(Validator)
	if !ok {
		return nil
	}
	if err := checked.Validate(); err != nil {
		return fmt.Errorf("invalid record: %w", err)
	}
	return nil
}

func Read[T any](in io.Reader) ([]T, error) {
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 0, firstLineBytes), maxLineBytes)
	var out []T
	for line := 1; scanner.Scan(); line++ {
		if len(scanner.Bytes()) == 0 {
			continue
		}
		var v T
		if err := json.Unmarshal(scanner.Bytes(), &v); err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		if err := validate(&v); err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		out = append(out, v)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read input: %w", err)
	}
	if len(out) == 0 {
		return nil, ErrEmpty
	}
	return out, nil
}
