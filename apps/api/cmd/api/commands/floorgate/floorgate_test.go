package floorgate_test

import (
	"altune/api/cmd/api/commands/floorgate"
	"errors"
	"slices"
	"testing"
)

func ptr[T any](v T) *T { return &v }

func TestAtLeast_DefaultsToTheLiveValueAndOnlyTightens(t *testing.T) {
	var g floorgate.Gate
	tests := []struct {
		name  string
		asked *int
		want  int
	}{
		{"no flag", nil, 142},
		{"the same", ptr(142), 142},
		{"tighter", ptr(150), 150},
	}
	for _, tc := range tests {
		got, err := floorgate.AtLeast(&g, "at_one", 142, tc.asked)
		if err != nil || got != tc.want {
			t.Errorf("%s: got (%d, %v), want %d", tc.name, got, err, tc.want)
		}
	}
	if len(g.Loosened()) != 0 {
		t.Errorf("Loosened = %v, want none", g.Loosened())
	}
}

func TestAtMost_AllowsACeilingOfZeroWhenTheLiveOneIsHigher(t *testing.T) {
	var g floorgate.Gate

	got, err := floorgate.AtMost(&g, "oracle duplicates", 15, ptr(0))

	if err != nil || got != 0 {
		t.Fatalf("got (%d, %v), want a ceiling of 0", got, err)
	}
}

func TestGate_ALooserFlagIsRefusedUnlessRegressionIsAcceptedAndThenItIsRecorded(t *testing.T) {
	var strict floorgate.Gate
	if _, err := floorgate.AtLeast(&strict, "mrr", 0.7, ptr(0.6)); !errors.Is(err, floorgate.ErrLoosened) {
		t.Fatalf("a lower floor gave %v, want ErrLoosened", err)
	}
	if _, err := floorgate.AtMost(&strict, "false merges", 26, ptr(30)); !errors.Is(err, floorgate.ErrLoosened) {
		t.Fatalf("a higher ceiling gave %v, want ErrLoosened", err)
	}

	lax := floorgate.Gate{AcceptRegression: true}
	floor, errFloor := floorgate.AtLeast(&lax, "mrr", 0.7, ptr(0.6))
	ceiling, errCeiling := floorgate.AtMost(&lax, "false merges", 26, ptr(30))

	if errFloor != nil || errCeiling != nil || floor != 0.6 || ceiling != 30 {
		t.Fatalf("got (%v, %v) and errors %v, %v, want the asked values", floor, ceiling, errFloor, errCeiling)
	}
	if want := []string{"mrr", "false merges"}; !slices.Equal(lax.Loosened(), want) {
		t.Fatalf("Loosened = %v, want %v", lax.Loosened(), want)
	}
}
