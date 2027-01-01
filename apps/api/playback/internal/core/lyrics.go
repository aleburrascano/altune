package core

import (
	"altune/api/shared/music"
	"strings"
	"unicode/utf8"
)

const (
	maxLyricsTextRunes = 200
	lyricsCacheKind    = "track"
)

type Lyrics struct {
	Plain       string
	SyncedLines []SyncedLine
	Writers     []string
	Copyright   string
}

type SyncedLine struct {
	Timecode     string
	Line         string
	Milliseconds int64
	Duration     int64
}

func EmptyLyrics() Lyrics {
	return Lyrics{SyncedLines: []SyncedLine{}, Writers: []string{}}
}

func (l Lyrics) IsZero() bool {
	return l.Plain == "" && len(l.SyncedLines) == 0
}

type LyricsAnswer struct {
	Lyrics   Lyrics
	Degraded bool
}

type LyricsQuery struct {
	title  string
	artist string
}

func NewLyricsQuery(title, artist string) (LyricsQuery, error) {
	title, artist = strings.TrimSpace(title), strings.TrimSpace(artist)
	switch {
	case title == "":
		return LyricsQuery{}, &LyricsQueryError{reason: "title is required"}
	case utf8.RuneCountInString(title) > maxLyricsTextRunes:
		return LyricsQuery{}, &LyricsQueryError{reason: "title is too long"}
	case utf8.RuneCountInString(artist) > maxLyricsTextRunes:
		return LyricsQuery{}, &LyricsQueryError{reason: "subtitle is too long"}
	}
	return LyricsQuery{title: title, artist: artist}, nil
}

func (q LyricsQuery) Title() string { return q.title }

func (q LyricsQuery) Artist() string { return q.artist }

func (q LyricsQuery) CacheKey() string {
	key := music.MatchKey(q.artist, q.title)
	if key == "" {
		return ""
	}
	return lyricsCacheKind + music.KeySeparator + key
}
