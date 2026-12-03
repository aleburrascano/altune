package domain

import (
	"altune/go-api/internal/shared/ids"
	"altune/go-api/internal/shared/music"
	"encoding/json"
)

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
