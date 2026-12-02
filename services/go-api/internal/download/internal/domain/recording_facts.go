package domain

type RecordingFacts struct {
	MBID           MBID
	Title          string
	Disambiguation string
	Artists        []string
	ISRCs          []string
	Duration       float64
}

type ISRCRecording struct {
	MBID     MBID
	Duration float64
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
	Duration         float64
	FirstReleaseDate string
	Releases         []RecordingRelease
}
