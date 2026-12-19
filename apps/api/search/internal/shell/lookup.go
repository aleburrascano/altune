package shell

import (
	"altune/api/search/internal/core"
	"altune/api/shared/music"
	"strings"
)

type Lookup struct {
	Songs   []core.UnreleasedSong
	Pending bool
}

func (l Lookup) MatchingTitle(query string) Lookup {
	needle := music.NormalizeWords(query)
	if needle == "" {
		return l
	}
	kept := make([]core.UnreleasedSong, 0, len(l.Songs))
	for _, s := range l.Songs {
		if strings.Contains(music.NormalizeWords(s.Title), needle) {
			kept = append(kept, s)
		}
	}
	return Lookup{Songs: kept, Pending: l.Pending}
}
