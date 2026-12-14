package commands_test

import (
	"altune/api/cmd/api/commands"
	"errors"
	"slices"
	"testing"
)

func TestWithoutFlag_ParsesProviderFloorsAndRefusesBadOnes(t *testing.T) {
	var f commands.WithoutFlag
	if err := f.Set("spotify=81:0.503"); err != nil {
		t.Fatalf("Set: %v", err)
	}
	if got := f.Floors["spotify"]; got.AtOne != 81 || got.MRR != 0.503 {
		t.Errorf("floor = %+v, want 81 and 0.503", got)
	}
	for _, bad := range []string{"", "spotify", "spotify=81", "=1:0.5", "spotify=x:0.5", "spotify=81:y"} {
		if err := f.Set(bad); !errors.Is(err, commands.ErrFlagValue) {
			t.Errorf("Set(%q) err = %v, want ErrFlagValue", bad, err)
		}
	}
}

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
