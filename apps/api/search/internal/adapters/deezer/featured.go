package deezer

import (
	"altune/api/search/internal/core"
	"strings"
)

type deezerContributor struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}

func extractDeezerFeatured(cs []deezerContributor) []core.FeaturedArtist {
	out := make([]core.FeaturedArtist, 0, len(cs))
	seen := make(map[string]bool, len(cs))
	primarySkipped := false
	for _, c := range cs {
		name := strings.TrimSpace(c.Name)
		if name == "" {
			continue
		}
		if !primarySkipped && strings.EqualFold(strings.TrimSpace(c.Role), "main") {
			primarySkipped = true
			continue
		}
		key := strings.ToLower(name)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, core.FeaturedArtist{Name: name, DeezerID: core.DeezerArtistID(c.ID), Role: core.RoleFeatured})
	}
	return out
}
