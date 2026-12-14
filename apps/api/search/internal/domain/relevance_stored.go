package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strings"
)

type Relevance map[string]float64

func relevanceKey(l ProviderLink) string {
	return string(l.Provider) + "|" + string(l.ExternalID)
}

func RelevanceOf(queryNorm string, groups [][]SearchResult) Relevance {
	var sharing []SearchResult
	for _, group := range groups {
		for _, r := range group {
			if SharesQueryWord(r, queryNorm) {
				sharing = append(sharing, r)
			}
		}
	}
	scorer := NewScorer(queryNorm, sharing)
	out := make(Relevance, len(sharing))
	for _, r := range sharing {
		score := scorer.Score(r)
		for _, link := range r.Sources {
			out[relevanceKey(link)] = score
		}
	}
	return out
}

func (rel Relevance) Of(r SearchResult) (float64, bool) {
	best, found := 0.0, false
	for _, link := range r.Sources {
		score, ok := rel[relevanceKey(link)]
		if ok && (!found || score > best) {
			best, found = score, true
		}
	}
	return best, found
}

func GroupOf(groups [][]SearchResult) string {
	var keys []string
	for _, group := range groups {
		for _, r := range group {
			for _, link := range r.Sources {
				keys = append(keys, relevanceKey(link))
			}
		}
	}
	slices.Sort(keys)
	sum := sha256.Sum256([]byte(strings.Join(slices.Compact(keys), "\n")))
	return hex.EncodeToString(sum[:16])
}
