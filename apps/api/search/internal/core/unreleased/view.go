package unreleased

import (
	"altune/api/search/internal/core/album"
	"altune/api/search/internal/core/artist"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"strings"
	"unicode/utf8"
)

const (
	MaxLimit       = 1000
	SearchLimit    = 20
	MinSearchRunes = 2
)

type Limit struct {
	n int
}

var AllSongs = Limit{}

func NewLimit(n int) (Limit, error) {
	if n < 1 || n > MaxLimit {
		return Limit{}, ErrLimitOutOfRange
	}
	return Limit{n: n}, nil
}

type Request struct {
	Channel  artist.Channel
	Q        string
	Limit    Limit
	Listener ids.UserId
}

type SearchRequest struct {
	Q        string
	Listener ids.UserId
}

type Hit struct {
	Song   Song
	Artist string
}

type Item struct {
	Song   Song
	Artist string
	Owned  album.Owned
	Owns   bool
}

type View struct {
	Items   []Item
	Count   int
	Pending bool
}

func ViewOf(stored []Song, q string, limit Limit) ([]Song, int) {
	want := music.NormalizeWords(q)
	var shown []Song
	count := 0
	for _, s := range stored {
		if want != "" && !strings.Contains(SearchKey(s.Title), want) {
			continue
		}
		count++
		if limit.n == 0 || len(shown) < limit.n {
			shown = append(shown, s)
		}
	}
	return shown, count
}

func SearchKey(title string) string { return music.NormalizeWords(title) }

func SearchQuery(q string) (string, bool) {
	query := music.NormalizeWords(q)
	return query, utf8.RuneCountInString(query) >= MinSearchRunes
}

func OwnershipKey(song Song, artistName string) string {
	return music.TrackIdentityKey(song.BestVersion().Title, artistName)
}
