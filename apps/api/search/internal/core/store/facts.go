package store

import (
	"altune/api/search/internal/core"
	"altune/api/shared/music"
)

type Rating struct {
	Value float64
	Votes int
	Known bool
}

type Tag struct {
	Name  string
	Votes int
	Genre bool
}

type Credit struct {
	Artist core.MusicBrainzID
	Name   string
}

type Composer struct {
	Work   core.MusicBrainzID
	Artist core.MusicBrainzID
	Name   string
}

type Artist struct {
	MusicBrainz core.MusicBrainzID
	Name        string
	Area        string
	Rating      Rating
	Tags        []Tag
}

type ReleaseGroup struct {
	MusicBrainz core.MusicBrainzID
	Title       string
	Release     core.RecordType
	Year        int
	Rating      Rating
	Tags        []Tag
	Credits     []Credit
}

type Release struct {
	Year    int
	Barcode Barcode
	Label   string
}

type Releases struct {
	Label   string
	Barcode Barcode
}

type Recording struct {
	MusicBrainz core.MusicBrainzID
	Title       string
	Length      music.TrackLength
	Year        int
	ISRCs       []string
	Rating      Rating
	Tags        []Tag
	Credits     []Credit
	Composers   []Composer
}

type ListenCount struct {
	MusicBrainz core.MusicBrainzID
	Listens     int64
	Listeners   int64
	Known       bool
}

type Cover struct {
	URL   string
	Found bool
}

type Copyright struct {
	Text  string
	Found bool
}

func ReleasesOf(releases []Release) Releases {
	return Releases{}
}
