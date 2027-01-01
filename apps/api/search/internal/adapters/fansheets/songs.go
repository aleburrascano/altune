package fansheets

import (
	unreleasedcore "altune/api/search/internal/core/unreleased"
	"altune/api/shared/music"
	"slices"
	"strings"
	"unicode"
)

func songsFromRows(artistName string, rows []trackerRow) []unreleasedcore.UnreleasedSong {
	songs := make([]unreleasedcore.UnreleasedSong, 0, len(rows))
	byKey := map[string]int{}
	var released []trackerRow
	for _, row := range rows {
		if row.offStreaming {
			released = append(released, row)
			continue
		}
		base, label := music.BaseTitle(row.title)
		key := trackerKey(artistName, base)
		at, seen := byKey[key]
		if !seen {
			at = len(songs)
			byKey[key] = at
			songs = append(songs, unreleasedcore.UnreleasedSong{Title: base, TrackerKey: key})
		}
		songs[at].Versions = append(songs[at].Versions, unreleasedcore.UnreleasedVersion{
			Title: row.title, Label: label, Quality: row.quality,
			AudioLinks: row.links, OpenURL: row.openURL, OpenHost: row.openHost,
		})
	}
	for at := range songs {
		songs[at].ApplyBestVersion()
	}
	for _, row := range released {
		songs = addReleasedRow(songs, byKey, artistName, row)
	}
	return songs
}

func addReleasedRow(songs []unreleasedcore.UnreleasedSong, byKey map[string]int, artistName string, row trackerRow) []unreleasedcore.UnreleasedSong {
	base, _ := music.BaseTitle(row.title)
	key := trackerKey(artistName, base)
	hasMedia := len(row.links) > 0
	at, dup := byKey[key]
	if !dup {
		byKey[key] = len(songs)
		return append(songs, unreleasedcore.UnreleasedSong{
			Title: base, Quality: row.quality, TrackerKey: key, HasMedia: &hasMedia, AudioLinks: row.links,
			OffStreaming: true, OpenURL: row.openURL, OpenHost: row.openHost,
		})
	}
	songs[at].AudioLinks = appendNewLinks(songs[at].AudioLinks, row.links)
	songs[at].OffStreaming = true
	if songs[at].OpenURL == "" {
		songs[at].OpenURL, songs[at].OpenHost = row.openURL, row.openHost
	}
	hasMedia = len(songs[at].AudioLinks) > 0
	songs[at].HasMedia = &hasMedia
	return songs
}

func appendNewLinks(have, more []unreleasedcore.AudioLink) []unreleasedcore.AudioLink {
	for _, link := range more {
		if !slices.Contains(have, link) {
			have = append(have, link)
		}
	}
	return have
}

func trackerKey(artistName, title string) string {
	return slug(artistName) + ":" + slug(title)
}

func slug(s string) string {
	var b strings.Builder
	pendingDash := false
	for _, r := range music.NormalizeWords(s) {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			pendingDash = true
			continue
		}
		if pendingDash && b.Len() > 0 {
			b.WriteByte('-')
		}
		pendingDash = false
		b.WriteRune(r)
	}
	return b.String()
}
