package domain

import (
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"encoding/json"
)

type TrackEvent = music.AcquisitionEvent

const (
	EventMarkReady       = music.EventMarkReady
	EventReplaceAudio    = music.EventReplaceAudio
	EventMarkFailed      = music.EventMarkFailed
	EventFailPending     = music.EventFailPending
	EventRevertToPending = music.EventRevertToPending
)

var TrackEvents = music.AcquisitionEvents

type TrackLabel struct {
	MBID     MBID
	Title    string
	Album    string
	Year     int
	ISRC     string
	Duration music.TrackLength
}

type CatalogSource struct {
	Provider   string
	ExternalID ExternalID
	URL        string
}

type TrackSnapshot struct {
	ID                 ids.TrackId
	UserId             ids.UserId
	Title              string
	Artist             string
	Album              string
	CatalogDuration    music.TrackLength
	CatalogMBID        *MBID
	CatalogExplicit    *bool
	CatalogSources     []CatalogSource
	ISRC               *string
	Year               *int
	TrackNumber        *int
	AlbumArtist        *string
	Genre              *string
	AudioRef           *string
	AudioSourceURL     *string
	StoredDuration     music.TrackLength
	RejectedSourceKeys []string
	Evidence           json.RawMessage
	Status             TrackStatus
	Streamable         bool
	Version            int
}

type TrackStatus = music.AcquisitionStatus

const (
	TrackPending = music.AcquisitionPending
	TrackReady   = music.AcquisitionReady
	TrackFailed  = music.AcquisitionFailed
)

var TrackStatuses = music.AcquisitionStatuses

func StatusWires(statuses []TrackStatus) []string {
	wires := make([]string, len(statuses))
	for i, s := range statuses {
		wires[i] = s.String()
	}
	return wires
}

type TrackTags struct {
	Title       string
	Artist      string
	Album       string
	AlbumArtist string
	Genre       string
	Year        int
	TrackNumber int
	ISRC        string
}
