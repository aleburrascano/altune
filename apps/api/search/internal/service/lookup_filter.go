package service

import (
	"altune/api/search/internal/domain"
	"altune/api/shared/music"
	"strings"
)

func (l Lookup) MatchingTitle(query string) Lookup {
	needle := music.NormalizeWords(query)
	if needle == "" {
		return l
	}
	kept := make([]domain.UnreleasedSong, 0, len(l.Songs))
	for _, s := range l.Songs {
		if strings.Contains(music.NormalizeWords(s.Title), needle) {
			kept = append(kept, s)
		}
	}
	return Lookup{Songs: kept, Pending: l.Pending}
}
