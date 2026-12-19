package core_test

import (
	"altune/api/search/internal/core"
	"math/rand"
	"testing"
)

func TestLess_HigherScoreFirstThenSubtitleThenTitle(t *testing.T) {
	tests := []struct {
		name string
		a, b core.Key
	}{
		{"a higher score beats an earlier name", core.Key{Score: 2, Subtitle: "z", Title: "z"}, core.Key{Score: 1, Subtitle: "a", Title: "a"}},
		{"a negative score is below zero", core.Key{Score: 0, Subtitle: "z"}, core.Key{Score: -1, Subtitle: "a"}},
		{"subtitle A to Z breaks a score tie", core.Key{Score: 1, Subtitle: "a", Title: "z"}, core.Key{Score: 1, Subtitle: "b", Title: "a"}},
		{"title A to Z breaks a subtitle tie", core.Key{Score: 1, Subtitle: "s", Title: "a"}, core.Key{Score: 1, Subtitle: "s", Title: "b"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !core.Less(tt.a, tt.b) {
				t.Errorf("Less(a, b) = false, want a first")
			}
			if core.Less(tt.b, tt.a) {
				t.Error("Less(b, a) = true, want b after a")
			}
		})
	}
}

func TestLess_EqualKeysAreNotOrdered(t *testing.T) {
	k := core.Key{Score: 1, Subtitle: "s", Title: "t"}
	if core.Less(k, k) {
		t.Errorf("Less(k, k) = true, want false for %+v", k)
	}
	if core.Less(core.Key{}, core.Key{}) {
		t.Error("Less of two zero keys = true, want false")
	}
}

func TestLess_StrictWeakOrdering(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	pool := []float64{-1, 0, 1, 10}
	randomKey := func() core.Key {
		return core.Key{
			Score:    pool[rng.Intn(len(pool))],
			Subtitle: string(rune('a' + rng.Intn(3))), Title: string(rune('a' + rng.Intn(3))),
		}
	}
	equiv := func(x, y core.Key) bool { return !core.Less(x, y) && !core.Less(y, x) }
	for range 5000 {
		a, b, c := randomKey(), randomKey(), randomKey()
		if core.Less(a, b) && core.Less(b, a) {
			t.Fatalf("asymmetry violated:\na=%+v\nb=%+v", a, b)
		}
		if core.Less(a, b) && core.Less(b, c) && !core.Less(a, c) {
			t.Fatalf("transitivity violated:\na=%+v\nb=%+v\nc=%+v", a, b, c)
		}
		if equiv(a, b) && equiv(b, c) && !equiv(a, c) {
			t.Fatalf("incomparability not transitive:\na=%+v\nb=%+v\nc=%+v", a, b, c)
		}
	}
}
