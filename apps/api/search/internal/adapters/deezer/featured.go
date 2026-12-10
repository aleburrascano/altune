package deezer

import (
	"altune/api/search/internal/domain"
	"strings"
)

type deezerContributor struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}

func extractDeezerFeatured(cs []deezerContributor) []domain.FeaturedArtist {
	out := make([]domain.FeaturedArtist, 0, len(cs))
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
		out = append(out, domain.FeaturedArtist{Name: name, DeezerID: domain.DeezerArtistID(c.ID), Role: domain.RoleFeatured})
	}
	return out
}
