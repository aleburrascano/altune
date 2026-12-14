package domain_test

import (
	"altune/api/search/internal/domain"
	"math/rand"
	"testing"
)

func TestLess_HigherScoreFirstThenSubtitleThenTitle(t *testing.T) {
	tests := []struct {
		name string
		a, b domain.Key
	}{
		{"a higher score beats an earlier name", domain.Key{Score: 2, Subtitle: "z", Title: "z"}, domain.Key{Score: 1, Subtitle: "a", Title: "a"}},
		{"a negative score is below zero", domain.Key{Score: 0, Subtitle: "z"}, domain.Key{Score: -1, Subtitle: "a"}},
		{"subtitle A to Z breaks a score tie", domain.Key{Score: 1, Subtitle: "a", Title: "z"}, domain.Key{Score: 1, Subtitle: "b", Title: "a"}},
		{"title A to Z breaks a subtitle tie", domain.Key{Score: 1, Subtitle: "s", Title: "a"}, domain.Key{Score: 1, Subtitle: "s", Title: "b"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !domain.Less(tt.a, tt.b) {
				t.Errorf("Less(a, b) = false, want a first")
			}
			if domain.Less(tt.b, tt.a) {
				t.Error("Less(b, a) = true, want b after a")
			}
		})
	}
}

func TestLess_EqualKeysAreNotOrdered(t *testing.T) {
	k := domain.Key{Score: 1, Subtitle: "s", Title: "t"}
	if domain.Less(k, k) {
		t.Errorf("Less(k, k) = true, want false for %+v", k)
	}
	if domain.Less(domain.Key{}, domain.Key{}) {
		t.Error("Less of two zero keys = true, want false")
	}
}

func TestLess_StrictWeakOrdering(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	pool := []float64{-1, 0, 1, 10}
	randomKey := func() domain.Key {
		return domain.Key{
			Score:    pool[rng.Intn(len(pool))],
			Subtitle: string(rune('a' + rng.Intn(3))), Title: string(rune('a' + rng.Intn(3))),
		}
	}
	equiv := func(x, y domain.Key) bool { return !domain.Less(x, y) && !domain.Less(y, x) }
	for range 5000 {
		a, b, c := randomKey(), randomKey(), randomKey()
		if domain.Less(a, b) && domain.Less(b, a) {
			t.Fatalf("asymmetry violated:\na=%+v\nb=%+v", a, b)
		}
		if domain.Less(a, b) && domain.Less(b, c) && !domain.Less(a, c) {
			t.Fatalf("transitivity violated:\na=%+v\nb=%+v\nc=%+v", a, b, c)
		}
		if equiv(a, b) && equiv(b, c) && !equiv(a, c) {
			t.Fatalf("incomparability not transitive:\na=%+v\nb=%+v\nc=%+v", a, b, c)
		}
	}
}
