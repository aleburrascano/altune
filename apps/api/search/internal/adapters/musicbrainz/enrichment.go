package musicbrainz

import (
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"altune/api/shared/music"
	"net/url"
	"sort"
	"strings"
)

var _ ports.DetailsProvider = (*MusicBrainzAdapter)(nil)

func creditMatches(credit []mbArtistRef, wantNorm string) bool {
	if len(credit) == 0 {
		return false
	}
	return music.NormalizeForMatch(credit[0].Name) == wantNorm
}

func sortedGenres(genres []mbGenre) []string {
	if len(genres) == 0 {
		return []string{}
	}
	type g struct {
		name  string
		count int
	}
	seen := make(map[string]int, len(genres))
	deduped := make([]g, 0, len(genres))
	for _, raw := range genres {
		name := strings.TrimSpace(raw.Name)
		if name == "" {
			continue
		}
		if idx, ok := seen[name]; ok {
			deduped[idx].count = max(deduped[idx].count, raw.Count)
			continue
		}
		seen[name] = len(deduped)
		deduped = append(deduped, g{name: name, count: raw.Count})
	}
	sort.SliceStable(deduped, func(i, j int) bool {
		if deduped[i].count != deduped[j].count {
			return deduped[i].count > deduped[j].count
		}
		return deduped[i].name < deduped[j].name
	})
	out := make([]string, len(deduped))
	for i := range deduped {
		out[i] = deduped[i].name
	}
	return out
}

func externalIDsFromRelations(relations []mbRelation) map[domain.Provider]string {
	ids := map[domain.Provider]string{}
	for _, rel := range relations {
		key, ok := relationKey(rel)
		if !ok {
			continue
		}
		if _, exists := ids[key]; exists {
			continue
		}
		if id := lastPathSegment(rel.URL.Resource); id != "" {
			ids[key] = id
		}
	}
	return ids
}

func relationKey(rel mbRelation) (domain.Provider, bool) {
	res := rel.URL.Resource
	switch rel.Type {
	case domain.ProviderDiscogs.String():
		return domain.ProviderDiscogs, true
	case domain.ProviderWikidata.String():
		return domain.ProviderWikidata, true
	case domain.ProviderSoundCloud.String():
		return domain.ProviderSoundCloud, true
	case "free streaming", "streaming", "purchase for download":
		switch {
		case strings.Contains(res, "open.spotify.com"):
			return domain.ProviderSpotify, true
		case strings.Contains(res, "deezer.com"):
			return domain.ProviderDeezer, true
		case strings.Contains(res, "music.apple.com"):
			return domain.ProviderITunes, true
		}
	}
	return "", false
}

func lastPathSegment(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	p := strings.TrimRight(u.Path, "/")
	if p == "" {
		return ""
	}
	if idx := strings.LastIndex(p, "/"); idx >= 0 {
		return p[idx+1:]
	}
	return p
}

type mbGenre struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type mbRating struct {
	Value      float64 `json:"value"`
	VotesCount int     `json:"votes-count"`
}

type mbRelationURL struct {
	Resource string `json:"resource"`
}

type mbRelation struct {
	Type string        `json:"type"`
	URL  mbRelationURL `json:"url"`
}

type mbLookupArtist struct {
	Genres    []mbGenre    `json:"genres"`
	Rating    mbRating     `json:"rating"`
	Relations []mbRelation `json:"relations"`
}

type mbLookupReleaseGroup struct {
	Genres           []mbGenre `json:"genres"`
	Rating           mbRating  `json:"rating"`
	FirstReleaseDate string    `json:"first-release-date"`
	PrimaryType      string    `json:"primary-type"`
	SecondaryTypes   []string  `json:"secondary-types"`
}
