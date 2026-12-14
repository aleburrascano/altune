package random_test

import (
	"altune/api/shared/random"
	"slices"
	"testing"
)

func TestReal_StaysInTheHalfOpenUnitInterval(t *testing.T) {
	var unit random.Unit = random.Real

	for range 10_000 {
		if got := unit(); got < 0 || got >= 1 {
			t.Fatalf("Real() = %v, want a value in [0, 1)", got)
		}
	}
}

func TestSeeded_RepeatsTheSameSequenceForTheSameSeedAndDiffersForAnother(t *testing.T) {
	draw := func(seed uint64) []float64 {
		unit := random.Seeded(seed)
		out := make([]float64, 20)
		for i := range out {
			out[i] = unit()
			if out[i] < 0 || out[i] >= 1 {
				t.Fatalf("Seeded(%d) drew %v, want a value in [0, 1)", seed, out[i])
			}
		}
		return out
	}

	a, b, c := draw(7), draw(7), draw(8)

	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("the same seed drew %v then %v", a, b)
		}
	}
	if slices.Equal(a, c) {
		t.Errorf("seeds 7 and 8 drew the same sequence %v", a)
	}
}

func TestReal_IsNotConstant(t *testing.T) {
	first := random.Real()

	for range 100 {
		if random.Real() != first {
			return
		}
	}
	t.Fatal("Real() returned the same value 101 times")
}
