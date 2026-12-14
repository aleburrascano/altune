package domain_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/domain"
	"errors"
	"math"
	"testing"
)

func paramsFor(features []string, n int) domain.MatcherParams {
	p := domain.MatcherParams{Features: features, Weights: make([]float64, n), Means: make([]float64, n), Scales: make([]float64, n)}
	for i := range p.Scales {
		p.Scales[i] = 1
	}
	return p
}

func TestNewMatcher_RefusesAFeatureListThatIsNotTheCodes(t *testing.T) {
	names := domain.PairFeatureNames()
	n := len(names)

	reordered := append([]string{names[1], names[0]}, names[2:]...)
	if _, err := domain.NewMatcher(paramsFor(reordered, n)); !errors.Is(err, domain.ErrMatcherFeatures) {
		t.Errorf("a reordered feature list: err = %v, want ErrMatcherFeatures", err)
	}
	if _, err := domain.NewMatcher(paramsFor(names[:n-1], n)); !errors.Is(err, domain.ErrMatcherFeatures) {
		t.Errorf("a short feature list: err = %v, want ErrMatcherFeatures", err)
	}
}

func TestNewMatcher_RefusesNumbersThatDoNotFitTheFeatures(t *testing.T) {
	names := domain.PairFeatureNames()
	cases := map[string]func(*domain.MatcherParams){
		"a missing weight": func(p *domain.MatcherParams) { p.Weights = p.Weights[1:] },
		"a zero scale":     func(p *domain.MatcherParams) { p.Scales[2] = 0 },
		"a NaN weight":     func(p *domain.MatcherParams) { p.Weights[0] = math.NaN() },
		"an infinite bias": func(p *domain.MatcherParams) { p.Bias = math.Inf(1) },
	}
	for name, corrupt := range cases {
		p := paramsFor(names, len(names))
		corrupt(&p)
		if _, err := domain.NewMatcher(p); !errors.Is(err, domain.ErrMatcherShape) {
			t.Errorf("%s: err = %v, want ErrMatcherShape", name, err)
		}
	}
}

func TestMatcher_AZeroMatcherIsNotReadyAndASyntheticOneIs(t *testing.T) {
	if (domain.Matcher{}).Ready() {
		t.Error("a zero matcher claims to be ready")
	}
	if !memory.SyntheticMatcher().Ready() {
		t.Error("the synthetic matcher is not ready")
	}
}

func TestMatcher_ScoreIsAProbabilityThatRisesWithAPositiveWeight(t *testing.T) {
	names := domain.PairFeatureNames()
	p := paramsFor(names, len(names))
	p.Weights[1] = 2
	m, err := domain.NewMatcher(p)
	if err != nil {
		t.Fatal(err)
	}
	var low, high domain.PairFeatures
	high[1] = 1

	if got := m.Score(low); math.Abs(got-0.5) > 1e-9 {
		t.Errorf("Score(zero features) = %v, want 0.5", got)
	}
	if m.Score(high) <= m.Score(low) || m.Score(high) >= 1 {
		t.Errorf("Score(high) = %v, want a probability above %v", m.Score(high), m.Score(low))
	}
}

func TestMatcher_StandardizesEachFeatureWithItsMeanAndScale(t *testing.T) {
	names := domain.PairFeatureNames()
	p := paramsFor(names, len(names))
	p.Weights[6], p.Means[6], p.Scales[6] = 1, 3, 2
	m, err := domain.NewMatcher(p)
	if err != nil {
		t.Fatal(err)
	}
	var f domain.PairFeatures
	f[6] = 3

	if got := m.Score(f); math.Abs(got-0.5) > 1e-9 {
		t.Errorf("a feature at its mean scored %v, want 0.5", got)
	}
}
