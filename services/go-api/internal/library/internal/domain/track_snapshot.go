package domain

import (
	"altune/go-api/internal/shared/ids"
	"altune/go-api/internal/shared/music"
	"encoding/json"
	"slices"
	"time"
)

type TrackSnapshot struct {
	ID                     TrackId
	UserId                 ids.UserId
	Title                  string
	Artist                 string
	Album                  string
	Duration               music.TrackLength
	AddedAt                time.Time
	ArtworkURL             *string
	DownloadStatus         DownloadStatus
	DedupKey               string
	IdempotencyKey         *string
	Year                   *int
	Genre                  *string
	TrackNumber            *int
	AlbumArtist            *string
	ISRC                   *string
	AudioRef               *string
	AudioVersion           string
	FailureReason          *string
	FeaturedArtists        []FeaturedArtist
	DownloadProvenance     *string
	AudioSourceURL         *string
	ConfidenceScore        *float64
	EvidenceJSON           json.RawMessage
	CatalogDuration        music.TrackLength
	CatalogMBID            *MBID
	CatalogExplicit        *bool
	CatalogSources         []CatalogSource
	AudioLengthMismatch    bool
	AcquisitionStartedAt   *time.Time
	Version                int
	AcquisitionFence       int
}

func RestoreTrack(s TrackSnapshot) *Track {
	return &Track{
		id:                     s.ID,
		userId:                 s.UserId,
		title:                  s.Title,
		artist:                 s.Artist,
		album:                  s.Album,
		duration:               s.Duration,
		addedAt:                s.AddedAt,
		artworkURL:             clonePtr(s.ArtworkURL),
		downloadStatus:         s.DownloadStatus,
		dedupKey:               s.DedupKey,
		idempotencyKey:         clonePtr(s.IdempotencyKey),
		year:                   clonePtr(s.Year),
		genre:                  clonePtr(s.Genre),
		trackNumber:            clonePtr(s.TrackNumber),
		albumArtist:            clonePtr(s.AlbumArtist),
		isrc:                   clonePtr(s.ISRC),
		audioRef:               clonePtr(s.AudioRef),
		audioVersion:           s.AudioVersion,
		failureReason:          clonePtr(s.FailureReason),
		featuredArtists:        slices.Clone(s.FeaturedArtists),
		downloadProvenance:     clonePtr(s.DownloadProvenance),
		audioSourceURL:         clonePtr(s.AudioSourceURL),
		confidenceScore:        clonePtr(s.ConfidenceScore),
		evidenceJSON:           slices.Clone(s.EvidenceJSON),
		catalogDuration:        s.CatalogDuration,
		catalogMBID:            clonePtr(s.CatalogMBID),
		catalogExplicit:        clonePtr(s.CatalogExplicit),
		catalogSources:         slices.Clone(s.CatalogSources),
		audioLengthMismatch:    s.AudioLengthMismatch,
		acquisitionStartedAt:   clonePtr(s.AcquisitionStartedAt),
		version:                s.Version,
		acquisitionFence:       s.AcquisitionFence,
	}
}

func (t *Track) Snapshot() TrackSnapshot {
	return TrackSnapshot{
		ID:                     t.id,
		UserId:                 t.userId,
		Title:                  t.title,
		Artist:                 t.artist,
		Album:                  t.album,
		Duration:               t.duration,
		AddedAt:                t.addedAt,
		ArtworkURL:             t.ArtworkURL(),
		DownloadStatus:         t.downloadStatus,
		DedupKey:               t.dedupKey,
		IdempotencyKey:         t.IdempotencyKey(),
		Year:                   t.Year(),
		Genre:                  t.Genre(),
		TrackNumber:            t.TrackNumber(),
		AlbumArtist:            t.AlbumArtist(),
		ISRC:                   t.ISRC(),
		AudioRef:               t.AudioRef(),
		AudioVersion:           t.audioVersion,
		FailureReason:          t.FailureReason(),
		FeaturedArtists:        t.FeaturedArtists(),
		DownloadProvenance:     t.DownloadProvenance(),
		AudioSourceURL:         t.AudioSourceURL(),
		ConfidenceScore:        t.ConfidenceScore(),
		EvidenceJSON:           t.EvidenceJSON(),
		CatalogDuration:        t.catalogDuration,
		CatalogMBID:            t.CatalogMBID(),
		CatalogExplicit:        t.CatalogExplicit(),
		CatalogSources:         t.CatalogSources(),
		AudioLengthMismatch:    t.audioLengthMismatch,
		AcquisitionStartedAt:   t.AcquisitionStartedAt(),
		Version:                t.version,
		AcquisitionFence:       t.acquisitionFence,
	}
}
