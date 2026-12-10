package domain

import (
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"encoding/json"
	"slices"
	"time"
)

type TrackSnapshot struct {
	ID                   TrackId
	UserId               ids.UserId
	Title                string
	Artist               string
	Album                string
	Duration             music.TrackLength
	AddedAt              time.Time
	ArtworkURL           *string
	DownloadStatus       DownloadStatus
	DedupKey             string
	IdempotencyKey       *string
	Year                 *int
	Genre                *string
	TrackNumber          *int
	AlbumArtist          *string
	ISRC                 *string
	AudioRef             *string
	AudioVersion         string
	FailureReason        *string
	FeaturedArtists      []FeaturedArtist
	DownloadProvenance   *string
	AudioSourceURL       *string
	ConfidenceScore      *float64
	EvidenceJSON         json.RawMessage
	CatalogDuration      music.TrackLength
	CatalogMBID          *MBID
	CatalogExplicit      *bool
	CatalogSources       []CatalogSource
	AudioLengthMismatch  bool
	AcquisitionStartedAt *time.Time
	Version              int
	AcquisitionFence     int
}

func RestoreTrack(s TrackSnapshot) *Track {
	return &Track{
		id:         s.ID,
		userId:     s.UserId,
		title:      s.Title,
		artist:     s.Artist,
		album:      s.Album,
		duration:   s.Duration,
		addedAt:    s.AddedAt,
		artworkURL: clonePtr(s.ArtworkURL),
		audioState: audioState{
			downloadStatus:       s.DownloadStatus,
			audioRef:             clonePtr(s.AudioRef),
			audioVersion:         s.AudioVersion,
			failureReason:        clonePtr(s.FailureReason),
			downloadProvenance:   clonePtr(s.DownloadProvenance),
			audioSourceURL:       clonePtr(s.AudioSourceURL),
			confidenceScore:      clonePtr(s.ConfidenceScore),
			evidenceJSON:         slices.Clone(s.EvidenceJSON),
			acquisitionStartedAt: clonePtr(s.AcquisitionStartedAt),
			acquisitionFence:     s.AcquisitionFence,
		},
		dedupKey:            s.DedupKey,
		idempotencyKey:      clonePtr(s.IdempotencyKey),
		year:                clonePtr(s.Year),
		genre:               clonePtr(s.Genre),
		trackNumber:         clonePtr(s.TrackNumber),
		albumArtist:         clonePtr(s.AlbumArtist),
		isrc:                clonePtr(s.ISRC),
		featuredArtists:     slices.Clone(s.FeaturedArtists),
		catalogDuration:     s.CatalogDuration,
		catalogMBID:         clonePtr(s.CatalogMBID),
		catalogExplicit:     clonePtr(s.CatalogExplicit),
		catalogSources:      slices.Clone(s.CatalogSources),
		audioLengthMismatch: s.AudioLengthMismatch,
		version:             s.Version,
	}
}
