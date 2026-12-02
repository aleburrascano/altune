package domain

type TrackLabel struct {
	MBID            MBID
	Title           string
	Album           string
	Year            int
	ISRC            string
	DurationSeconds float64
}
