package learning

import (
	"altune/api/search/internal/adapters/capture"
	"altune/api/search/internal/domain"
)

type tapped struct {
	signature string
	sources   map[string]bool
}

func resolveTap(rec capture.Record) tapped {
	t := tapped{signature: rec.Signature, sources: map[string]bool{}}
	for _, group := range rec.Providers {
		for _, r := range group {
			if domain.ResultSignature(r) != rec.Signature {
				continue
			}
			for _, key := range sourceKeys(r) {
				t.sources[key] = true
			}
		}
	}
	return t
}

func TappedIn(rec capture.Record, ranked []domain.SearchResult) []int {
	t := resolveTap(rec)
	var at []int
	for i, res := range ranked {
		if t.matches(res) {
			at = append(at, i)
		}
	}
	return at
}

func (t tapped) positionIn(ranked []domain.SearchResult) int {
	for i, r := range ranked {
		if t.matches(r) {
			return i
		}
	}
	return -1
}

func (t tapped) matches(r domain.SearchResult) bool {
	if len(t.sources) == 0 {
		return domain.ResultSignature(r) == t.signature
	}
	for _, key := range sourceKeys(r) {
		if t.sources[key] {
			return true
		}
	}
	return false
}

func sourceKeys(r domain.SearchResult) []string {
	keys := make([]string, 0, len(r.Sources))
	for _, s := range r.Sources {
		if s.ExternalID != "" {
			keys = append(keys, string(s.Provider)+":"+string(s.ExternalID))
		}
	}
	return keys
}
