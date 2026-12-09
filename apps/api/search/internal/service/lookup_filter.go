package service

import (
	"altune/api/search/internal/domain"
	"altune/api/shared/music"
	"strings"
)

// MatchingTitle narrows the lookup to the songs whose title contains query.
// Both sides go through music.NormalizeWords, the fold behind the identity
// keys, so case, diacritics and punctuation never decide a match. A query
// that normalises to nothing is no filter. Pending is kept: a still-building
// artist must not read as "no matches".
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
