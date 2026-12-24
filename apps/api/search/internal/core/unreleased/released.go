package unreleased

import (
	"altune/api/search/internal/core"
	"altune/api/shared/music"
	"slices"
)

type Catalog struct {
	Name   string
	Titles []string
	Albums []string
}

type Released struct {
	titles map[string]bool
	albums map[string]bool
}

const unreleasedAlbumKey = "unreleased|"

func NewReleased(titles, albums []string) Released {
	r := Released{titles: make(map[string]bool, len(titles)), albums: make(map[string]bool, len(albums))}
	for _, t := range titles {
		r.titles[baseKey(t)] = true
	}
	for _, a := range albums {
		if key := core.TitleKey(a); key != "|" && key != unreleasedAlbumKey {
			r.albums[key] = true
		}
	}
	return r
}

func baseKey(title string) string {
	base, _ := music.BaseTitle(title)
	return core.TitleKey(base)
}

func (r Released) Title(title string) bool { return r.titles[baseKey(title)] }

func (r Released) Detail(d Detail) bool {
	return d.Released || d.Album != "" && r.albums[core.TitleKey(d.Album)]
}

func DropReleased(songs []Song, r Released) []Song {
	kept := make([]Song, 0, len(songs))
	for _, s := range songs {
		if !r.Title(s.Title) {
			kept = append(kept, s)
		}
	}
	return kept
}

func DetailWanted(songs []Song) []core.GeniusID {
	var ids []core.GeniusID
	for _, s := range songs {
		if s.Genius == 0 || slices.Contains(ids, s.Genius) {
			continue
		}
		if ids = append(ids, s.Genius); len(ids) == MaxDetails {
			break
		}
	}
	return ids
}

func WithDetails(songs []Song, details map[core.GeniusID]Detail, r Released) []Song {
	kept := make([]Song, 0, len(songs))
	for _, s := range songs {
		d, asked := details[s.Genius]
		if !asked || s.Genius == 0 {
			kept = append(kept, s)
			continue
		}
		if r.Detail(d) {
			continue
		}
		s.HasMedia = s.HasMedia || d.HasMedia
		s.AudioLinks = appendNewLinks(slices.Clone(s.AudioLinks), d.AudioLinks)
		if s.CoverURL == "" {
			s.CoverURL = d.AlbumCover
		}
		kept = append(kept, s)
	}
	return kept
}

func Assemble(genius, sheets []Song, r Released) []Song {
	songs := DropReleased(Merge(genius, sheets), r)
	for i := range songs {
		if songs[i].CoverURL == "" {
			songs[i].CoverURL = videoCover(songs[i].AudioLinks)
		}
	}
	return songs
}

func videoCover(links []core.AudioLink) string {
	for _, l := range links {
		if l.Provider == core.AudioProviderYouTube && l.ExternalID != "" {
			return "https://i.ytimg.com/vi/" + string(l.ExternalID) + "/hqdefault.jpg"
		}
	}
	return ""
}

func appendNewLinks(have, more []core.AudioLink) []core.AudioLink {
	for _, link := range more {
		if !slices.Contains(have, link) {
			have = append(have, link)
		}
	}
	return have
}
