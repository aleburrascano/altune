package domain

import "altune/go-api/internal/shared/music"

type RecordingFacts struct {
	MBID           MBID
	Title          string
	Disambiguation string
	Artists        []string
	ISRCs          []string
	Duration       music.TrackLength
}

type ISRCRecording struct {
	MBID     MBID
	Duration music.TrackLength
}

type RerecordingQuery struct {
	OriginalMBID MBID
}

type WorkRecording struct {
	MBID           MBID
	Title          string
	Disambiguation string
	ArtistIDs      []MBID
	Live           bool
}

type RecordingRelease struct {
	Title  string
	Date   string
	Status string
}

type RecordingDetail struct {
	MBID             MBID
	Title            string
	ArtistIDs        []MBID
	ISRCs            []string
	Duration         music.TrackLength
	FirstReleaseDate string
	Releases         []RecordingRelease
}
