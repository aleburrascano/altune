package commands

import (
	"altune/api/search"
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

type WithoutFlag struct {
	Floors map[string]search.VotesWithoutFloor
}

func (f *WithoutFlag) String() string {
	if f == nil {
		return ""
	}
	return fmt.Sprint(f.Floors)
}

func (f *WithoutFlag) Set(value string) error {
	name, rest, ok := strings.Cut(value, "=")
	atOne, mrr, ok2 := strings.Cut(rest, ":")
	if !ok || !ok2 || name == "" {
		return fmt.Errorf("%w: want provider=atone:mrr, got %q", ErrFlagValue, value)
	}
	n, err := strconv.Atoi(atOne)
	if err != nil {
		return fmt.Errorf("%w: %q is not a count of taps: %w", ErrFlagValue, atOne, err)
	}
	m, err := strconv.ParseFloat(mrr, 64)
	if err != nil {
		return fmt.Errorf("%w: %q is not an MRR: %w", ErrFlagValue, mrr, err)
	}
	if f.Floors == nil {
		f.Floors = map[string]search.VotesWithoutFloor{}
	}
	f.Floors[name] = search.VotesWithoutFloor{AtOne: n, MRR: m}
	return nil
}
