package deezer

import (
	"altune/api/search/internal/ports"
	"strings"
)

var _ ports.DeezerEnricher = (*DeezerAdapter)(nil)

const deezerGenresCap = 6

func dedupeDeezerGenres(genres []struct {
	Name string `json:"name"`
},
) []string {
	out := make([]string, 0, len(genres))
	seen := make(map[string]bool, len(genres))
	for _, g := range genres {
		name := strings.TrimSpace(g.Name)
		if name == "" || seen[strings.ToLower(name)] {
			continue
		}
		seen[strings.ToLower(name)] = true
		out = append(out, name)
		if len(out) >= deezerGenresCap {
			break
		}
	}
	return out
}
