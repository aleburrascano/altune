package artist

import (
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/core/store"
	"altune/api/shared/ids"
	"slices"
	"time"
)

const (
	TopSongsShown = 5
	FansShown     = 10
)

type Request struct {
	Channel  Channel
	Listener ids.UserId
}

func OwnView(v View, saved map[string]find.Owned) View {
	sections := slices.Clone(v.Sections)
	for i := range sections {
		sections[i].Results = find.OwnResults(sections[i].Results, saved)
	}
	v.Sections = sections
	return v
}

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
	Channel  Channel
	Header   Header
	TopSongs []find.Item
	Albums   Releases
	Singles  Releases
	Fans     []find.Item
}

type Stored struct {
	Releases    map[store.Key]store.Recalled
	Artist      store.ArtistFacts
	Appearances Appearances
	At          time.Time
}

type Known struct {
	Page   Page
	Stored Stored
}
