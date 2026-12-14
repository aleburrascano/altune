package learning_test

import (
	"altune/api/search/internal/learning"
	"errors"
	"slices"
	"testing"
)

func ptr[T any](v T) *T { return &v }

func TestAtLeast_DefaultsToTheLiveValueAndOnlyTightens(t *testing.T) {
	var g learning.FloorGate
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
		got, err := learning.AtLeast(&g, "at_one", 142, tc.asked)
		if err != nil || got != tc.want {
			t.Errorf("%s: got (%d, %v), want %d", tc.name, got, err, tc.want)
		}
	}
	if len(g.Loosened()) != 0 {
		t.Errorf("Loosened = %v, want none", g.Loosened())
	}
}

func TestAtMost_AllowsACeilingOfZeroWhenTheLiveOneIsHigher(t *testing.T) {
	var g learning.FloorGate

	got, err := learning.AtMost(&g, "oracle duplicates", 15, ptr(0))

	if err != nil || got != 0 {
		t.Fatalf("got (%d, %v), want a ceiling of 0", got, err)
	}
}

func TestGate_ALooserFlagIsRefusedUnlessRegressionIsAcceptedAndThenItIsRecorded(t *testing.T) {
	var strict learning.FloorGate
	if _, err := learning.AtLeast(&strict, "mrr", 0.7, ptr(0.6)); !errors.Is(err, learning.ErrLoosened) {
		t.Fatalf("a lower floor gave %v, want ErrLoosened", err)
	}
	if _, err := learning.AtMost(&strict, "false merges", 26, ptr(30)); !errors.Is(err, learning.ErrLoosened) {
		t.Fatalf("a higher ceiling gave %v, want ErrLoosened", err)
	}

	lax := learning.FloorGate{AcceptRegression: true}
	floor, errFloor := learning.AtLeast(&lax, "mrr", 0.7, ptr(0.6))
	ceiling, errCeiling := learning.AtMost(&lax, "false merges", 26, ptr(30))

	if errFloor != nil || errCeiling != nil || floor != 0.6 || ceiling != 30 {
		t.Fatalf("got (%v, %v) and errors %v, %v, want the asked values", floor, ceiling, errFloor, errCeiling)
	}
	if want := []string{"mrr", "false merges"}; !slices.Equal(lax.Loosened(), want) {
		t.Fatalf("Loosened = %v, want %v", lax.Loosened(), want)
	}
}
