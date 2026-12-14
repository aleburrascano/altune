package domain

import (
	"errors"
	"fmt"
	"math"
	"slices"
)

var (
	ErrVotesFeatures = errors.New("ranking votes: feature list does not match the code")
	ErrVotesShape    = errors.New("ranking votes: weights must hold one finite number per feature")
)

const (
	rankFeaturePrefix = "rank:"
	topPickFeature    = "top_pick"
	relevanceFeature  = "relevance"
	tailFeature       = "low_confidence_tail"
)

var (
	voteProviders = SearchProviders()
	voteNames     = buildVoteNames()
	topPickAt     = slices.Index(voteNames, topPickFeature)
	relevanceAt   = slices.Index(voteNames, relevanceFeature)
	tailAt        = slices.Index(voteNames, tailFeature)
)

func buildVoteNames() []string {
	rest := []string{topPickFeature, relevanceFeature, tailFeature}
	names := make([]string, 0, len(voteProviders)+len(rest))
	for _, p := range voteProviders {
		names = append(names, rankFeaturePrefix+string(p))
	}
	return append(names, rest...)
}

func VoteFeatureNames() []string { return slices.Clone(voteNames) }

func VoteFeatureCount() int { return len(voteNames) }

type VoteInputs struct {
	BestRank          map[Provider]int
	TopPick           bool
	Relevance         float64
	LowConfidenceTail bool
}

func FillVoteFeatures(dst []float64, in VoteInputs) {
	clear(dst)
	for i, p := range voteProviders {
		if rank, ok := in.BestRank[p]; ok {
			dst[i] = 1 / float64(1+rank)
		}
	}
	if in.TopPick {
		dst[topPickAt] = 1
	}
	dst[relevanceAt] = in.Relevance
	if in.LowConfidenceTail {
		dst[tailAt] = 1
	}
}

type Votes struct {
	weights []float64
}

func NewVotes(features []string, weights []float64) (Votes, error) {
	if !slices.Equal(features, voteNames) {
		return Votes{}, fmt.Errorf("%w: model has %v, code has %v", ErrVotesFeatures, features, voteNames)
	}
	if len(weights) != len(voteNames) {
		return Votes{}, ErrVotesShape
	}
	for _, w := range weights {
		if math.IsNaN(w) || math.IsInf(w, 0) {
			return Votes{}, ErrVotesShape
		}
	}
	return Votes{weights: slices.Clone(weights)}, nil
}

func (v Votes) Ready() bool { return v.weights != nil }

func (v Votes) Unweighted(providers []Provider) []Provider {
	var out []Provider
	for _, p := range providers {
		at := slices.Index(voteNames, rankFeaturePrefix+string(p))
		if at < 0 || at >= len(v.weights) || v.weights[at] == 0 {
			out = append(out, p)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func (v Votes) Weights() []float64 { return slices.Clone(v.weights) }

func (v Votes) Score(row []float64) float64 {
	s := 0.0
	for i, w := range v.weights {
		s += w * row[i]
	}
	return s
}
