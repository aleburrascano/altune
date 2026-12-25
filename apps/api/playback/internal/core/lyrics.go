package core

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
	return Lyrics{}
}

func (l Lyrics) IsZero() bool {
	return false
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
	return LyricsQuery{}, nil
}

func (q LyricsQuery) Title() string { return q.title }

func (q LyricsQuery) Artist() string { return q.artist }

func (q LyricsQuery) CacheKey() string { return "" }
