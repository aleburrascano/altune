package domain

import (
	"altune/api/shared/music"
)

type OwnedEntry struct {
	Album       string
	AlbumArtist string
	Artist      string
}

type OwnedCounts struct {
	artists     map[string]int
	albums      map[string]int
	albumTitles map[string]int
}

func NewOwnedCounts(entries []OwnedEntry) OwnedCounts {
	counts := OwnedCounts{
		artists:     map[string]int{},
		albums:      map[string]int{},
		albumTitles: map[string]int{},
	}
	for _, entry := range entries {
		if artist := music.NormalizeForIdentity(entry.Artist); artist != "" {
			counts.artists[artist]++
		}
		title := music.NormalizeForIdentity(entry.Album)
		if title == "" {
			continue
		}
		counts.albumTitles[title]++
		owner := music.NormalizeForIdentity(entry.AlbumArtist)
		if owner == "" {
			owner = music.NormalizeForIdentity(entry.Artist)
		}
		counts.albums[albumKey(title, owner)]++
	}
	return counts
}

func albumKey(title, artist string) string {
	return title + music.KeySeparator + artist
}

func (c OwnedCounts) ForArtist(name string) int {
	return c.artists[music.NormalizeForIdentity(name)]
}

func (c OwnedCounts) ForAlbum(title, artist string) int {
	titleKey := music.NormalizeForIdentity(title)
	if titleKey == "" {
		return 0
	}
	artistKey := music.NormalizeForIdentity(artist)
	if artistKey == "" {
		return c.albumTitles[titleKey]
	}
	return c.albums[albumKey(titleKey, artistKey)]
}
