package find

import (
	"altune/api/search/internal/core"
	"altune/api/shared/music"
)

type Kind int

const (
	KindArtist Kind = iota + 1
	KindTrack
	KindAlbum
)

type Item struct {
	Kind     Kind
	Title    string
	Artists  []string
	Album    string
	Length   music.TrackLength
	Year     int
	Release  core.RecordType
	Explicit bool
	Image    string
	Source   core.ProviderLink
}

type Answer struct {
	Query Query
	Items []Item
}

type Result struct {
	Kind     Kind
	Title    string
	Artists  []string
	Album    string
	Length   music.TrackLength
	Year     int
	Release  core.RecordType
	Explicit bool
	Image    string
	Sources  []core.ProviderLink

	MusicBrainz core.MusicBrainzID
	ISRCs       []string
	Credits     []Credit
	Stored      bool
}

type Credit struct {
	Name        string
	MusicBrainz core.MusicBrainzID
}
