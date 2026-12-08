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
		if artist := music.ArtistIdentityKey(entry.Artist); artist != "" {
			counts.artists[artist]++
		}
		title := music.ExactTitleIdentityKey(entry.Album)
		if title == "" {
			continue
		}
		counts.albumTitles[title]++
		owner := entry.AlbumArtist
		if music.ArtistIdentityKey(owner) == "" {
			owner = entry.Artist
		}
		counts.albums[music.AlbumIdentityKey(entry.Album, owner)]++
	}
	return counts
}

func (c OwnedCounts) ForArtist(name string) int {
	return c.artists[music.ArtistIdentityKey(name)]
}

func (c OwnedCounts) ForAlbum(title, artist string) int {
	titleKey := music.ExactTitleIdentityKey(title)
	if titleKey == "" {
		return 0
	}
	if music.ArtistIdentityKey(artist) == "" {
		return c.albumTitles[titleKey]
	}
	return c.albums[music.AlbumIdentityKey(title, artist)]
}
