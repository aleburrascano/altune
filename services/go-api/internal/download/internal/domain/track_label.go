package domain

import "altune/go-api/internal/shared/music"

type TrackLabel struct {
	MBID     MBID
	Title    string
	Album    string
	Year     int
	ISRC     string
	Duration music.TrackLength
}
