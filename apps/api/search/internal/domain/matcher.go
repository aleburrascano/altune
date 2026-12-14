package domain

import (
	"errors"
	"fmt"
	"math"
	"slices"
)

var (
	ErrMatcherFeatures = errors.New("same-item model: feature list does not match the code")
	ErrMatcherShape    = errors.New("same-item model: weights, means and scales must each hold one number per feature, with no zero scale")
)

type MatcherParams struct {
	Features []string
	Weights  []float64
	Means    []float64
	Scales   []float64
	Bias     float64
	Cutoff   float64
}

type Matcher struct {
	weights []float64
	means   []float64
	scales  []float64
	bias    float64
	cutoff  float64
	ready   bool

	recordings RecordingIndex
}

func NewMatcher(p MatcherParams) (Matcher, error) {
	if !slices.Equal(p.Features, PairFeatureNames()) {
		return Matcher{}, fmt.Errorf("%w: model has %v, code has %v", ErrMatcherFeatures, p.Features, PairFeatureNames())
	}
	n := pairFeatureCount
	if len(p.Weights) != n || len(p.Means) != n || len(p.Scales) != n || slices.Contains(p.Scales, 0) {
		return Matcher{}, ErrMatcherShape
	}
	for _, v := range slices.Concat(p.Weights, p.Means, p.Scales, []float64{p.Bias, p.Cutoff}) {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return Matcher{}, ErrMatcherShape
		}
	}
	return Matcher{
		weights: slices.Clone(p.Weights),
		means:   slices.Clone(p.Means),
		scales:  slices.Clone(p.Scales),
		bias:    p.Bias,
		cutoff:  p.Cutoff,
		ready:   true,
	}, nil
}

func (m Matcher) WithRecordings(index RecordingIndex) Matcher {
	m.recordings = index
	return m
}

func (m Matcher) recordingVerdict(a, b SearchResult) (same, decided bool) {
	if id, other := a.IdentityMBID(), b.IdentityMBID(); id != "" && other != "" {
		return linkVerdict(a, b, id, other)
	}
	if a.Kind != ResultKindTrack || len(m.recordings) == 0 {
		return false, false
	}
	return m.recordings.BetweenAny(a.ISRCSet(), b.ISRCSet())
}

func linkVerdict(a, b SearchResult, id, other MusicBrainzID) (same, decided bool) {
	if id == other && a.Kind == ResultKindAlbum && differentUPCs(a, b) {
		return false, false
	}
	return id == other, true
}

func (m Matcher) Ready() bool { return m.ready }

func (m Matcher) Cutoff() float64 { return m.cutoff }

func (m Matcher) WithCutoff(cutoff float64) Matcher {
	m.cutoff = cutoff
	return m
}

func (m Matcher) Score(f PairFeatures) float64 {
	logit := m.bias
	for i, x := range f {
		logit += m.weights[i] * (x - m.means[i]) / m.scales[i]
	}
	return 1 / (1 + math.Exp(-logit))
}
