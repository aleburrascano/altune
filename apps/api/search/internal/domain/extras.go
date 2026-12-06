package domain

import (
	"altune/api/shared/music"
	"reflect"
)

type OwnedTrackID string

type DeezerGenreID int

type Extras struct {
	Album                  string
	AppleDigitalMaster     bool
	Area                   string
	ArtistType             string
	ArtworkPath            ArtworkPath
	Bio                    string
	CollapsedArtists       []CollapsedArtistSummary
	Composer               string
	Copyright              string
	Disambiguation         string
	DiscNumber             int
	Duration               music.TrackLength
	Explicit               *bool
	FeaturedArtists        []FeaturedArtist
	Genre                  string
	GenreID                DeezerGenreID
	HasLyrics              bool
	ISRC                   string
	LikesCount             int64
	MBTags                 string
	MBID                   MusicBrainzID
	FanCount               int64
	OwnedAcquisitionStatus string
	OwnedCount             int
	OwnedTrackID           OwnedTrackID
	PlaybackCount          int64
	PreviewURL             string
	Rank                   int64
	RecordLabel            string
	RecordType             RecordType
	ReleaseDate            string
	RepostsCount           int64
	ResolutionTier         string
	SecondaryTypes         string
	Source                 string
	TopPick                bool
	TrackCount             int
	TrackNumber            int
	UPC                    string
	Year                   int
}

func (e Extras) Or(fallback Extras) Extras {
	out := fallback
	dst := reflect.ValueOf(&out).Elem()
	src := reflect.ValueOf(e)
	for i := range src.NumField() {
		if field := src.Field(i); !field.IsZero() {
			dst.Field(i).Set(field)
		}
	}
	return out
}

func (e Extras) WithResult(r SearchResult) Extras {
	setIfSet(&e.RecordType, r.RecordType)
	setIfSet(&e.ISRC, r.ISRC)
	setIfSet(&e.UPC, r.UPC)
	setIfSet(&e.MBID, r.EntityMBID())
	setIfSet(&e.ArtworkPath, r.ArtworkPath)
	setIfSet(&e.Duration, r.Duration)
	setIfSet(&e.TrackNumber, r.TrackPosition.Track)
	setIfSet(&e.DiscNumber, r.TrackPosition.Disc)
	if r.Explicit != nil {
		explicit := *r.Explicit
		e.Explicit = &explicit
	}
	if r.ResolutionTier.Stamped {
		e.ResolutionTier = r.ResolutionTier.Tier.String()
	}
	return e
}

func (e Extras) WithWire(r SearchResult) Extras {
	e = e.WithResult(r)
	if e.Album == "" {
		e.Album = r.Album
	}
	setIfSet(&e.Year, r.Year)
	setIfSet(&e.ReleaseDate, r.ReleaseDate)
	setIfSet(&e.TrackCount, r.TrackCount)
	setIfSet(&e.Rank, r.ProviderRank)
	setIfSet(&e.FanCount, r.FanCount)
	if len(e.FeaturedArtists) == 0 && r.Kind == ResultKindTrack {
		e.FeaturedArtists = FeaturedFromText(r.Title, r.Subtitle)
	}
	return e
}

func setIfSet[T comparable](dst *T, value T) {
	var zero T
	if value != zero {
		*dst = value
	}
}
