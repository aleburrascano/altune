package artist

import (
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/core/store"
	"time"
)

const (
	TopSongsShown = 5
	FansShown     = 10
)

type Header struct {
	Name        string
	Image       string
	Description string
	Audience    string
	Views       int64
}

type Releases struct {
	Items   []find.Item
	Partial bool
}

type Page struct {
	Channel      Channel
	Header       Header
	TopSongs     []find.Item
	MoreTopSongs bool
	Albums       Releases
	Singles      Releases
	Fans         []find.Item
}

type Stored struct {
	Releases map[store.Key]store.Recalled
	Artist   store.ArtistFacts
	At       time.Time
}

type Known struct {
	Page   Page
	Stored Stored
}
