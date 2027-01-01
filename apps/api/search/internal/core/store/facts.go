package store

import (
	"altune/api/search/internal/core"
	"altune/api/shared/music"
	"cmp"
	"slices"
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
	Apple       AppleArtistID
	Genius      GeniusPage
	Wikidata    WikidataID
}

type ReleaseGroup struct {
	MusicBrainz core.MusicBrainzID
	Title       string
	Release     core.RecordType
	Live        bool
	Year        int
	Rating      Rating
	Tags        []Tag
	Credits     []Credit
}

type ArtistFacts struct {
	Link        StoredLink
	Found       bool
	MusicBrainz core.MusicBrainzID
	Area        string
	Genres      []string
	Rating      Rating
	Detailed    bool
	Apple       AppleArtistID
	Genius      GeniusPage
	Wikidata    WikidataID
}

type AlbumFacts struct {
	Link        StoredLink
	Found       bool
	MusicBrainz core.MusicBrainzID
	Release     core.RecordType
	Live        bool
	Year        int
	Rating      Rating
	Label       string
	Genres      []string
	Cover       string
	Copyright   string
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
	dated := slices.DeleteFunc(slices.Clone(releases), func(r Release) bool { return r.Year <= 0 })
	slices.SortStableFunc(dated, func(a, b Release) int { return cmp.Compare(a.Year, b.Year) })
	var out Releases
	for _, r := range dated {
		out.Label = cmp.Or(out.Label, r.Label)
		if r.Barcode.Valid() {
			out.Barcode = cmp.Or(out.Barcode, r.Barcode)
		}
	}
	return out
}
