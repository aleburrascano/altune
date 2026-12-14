package commands_test

import (
	"altune/api/cmd/api/commands"
	"errors"
	"slices"
	"testing"
)

func TestGridFlag_ParsesACommaListAndRefusesText(t *testing.T) {
	var values []float64
	g := commands.GridFlag{Values: &values}
	if err := g.Set("0.1,1,10"); err != nil || !slices.Equal(values, []float64{0.1, 1, 10}) {
		t.Fatalf("Set = %v, values %v", err, values)
	}
	if err := g.Set("0.1,x"); !errors.Is(err, commands.ErrFlagValue) {
		t.Errorf("err = %v, want ErrFlagValue", err)
	}
}
