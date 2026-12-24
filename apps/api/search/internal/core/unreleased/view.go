package unreleased

import (
	"altune/api/search/internal/core/album"
	"altune/api/search/internal/core/artist"
	"altune/api/shared/ids"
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

func NewLimit(n int) (Limit, error) { return Limit{n: n}, nil }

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

func ViewOf(stored []Song, q string, limit Limit) ([]Song, int) { return nil, 0 }

func SearchKey(title string) string { return "" }

func OwnershipKey(song Song, artistName string) string { return "" }
