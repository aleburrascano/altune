package searchreplay

import "altune/api/search"

type tapped struct {
	signature string
	sources   map[string]bool
}

func resolveTap(rec Record) tapped {
	t := tapped{signature: rec.Signature, sources: map[string]bool{}}
	for _, group := range rec.Providers {
		for _, r := range group {
			if search.ResultSignature(r) != rec.Signature {
				continue
			}
			for _, key := range sourceKeys(r) {
				t.sources[key] = true
			}
		}
	}
	return t
}

func (r Record) TappedIn(ranked []search.SearchResult) []int {
	t := resolveTap(r)
	var at []int
	for i, res := range ranked {
		if t.matches(res) {
			at = append(at, i)
		}
	}
	return at
}

func (t tapped) positionIn(ranked []search.SearchResult) int {
	for i, r := range ranked {
		if t.matches(r) {
			return i
		}
	}
	return -1
}

func (t tapped) matches(r search.SearchResult) bool {
	if len(t.sources) == 0 {
		return search.ResultSignature(r) == t.signature
	}
	for _, key := range sourceKeys(r) {
		if t.sources[key] {
			return true
		}
	}
	return false
}

func sourceKeys(r search.SearchResult) []string {
	keys := make([]string, 0, len(r.Sources))
	for _, s := range r.Sources {
		if s.ExternalID != "" {
			keys = append(keys, string(s.Provider)+":"+string(s.ExternalID))
		}
	}
	return keys
}
