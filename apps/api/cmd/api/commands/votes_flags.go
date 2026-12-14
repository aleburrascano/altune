package commands

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var ErrFlagValue = errors.New("a flag value is invalid")

type GridFlag struct {
	Values *[]float64
}

func (g GridFlag) String() string {
	if g.Values == nil {
		return ""
	}
	return fmt.Sprint(*g.Values)
}

func (g GridFlag) Set(value string) error {
	var out []float64
	for _, part := range strings.Split(value, ",") {
		v, err := strconv.ParseFloat(part, 64)
		if err != nil {
			return fmt.Errorf("%w: %q is not a number: %w", ErrFlagValue, part, err)
		}
		out = append(out, v)
	}
	*g.Values = out
	return nil
}
