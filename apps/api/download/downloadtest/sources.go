package downloadtest

import (
	"altune/api/download/internal/adapters/fakesources"
	"altune/api/download/internal/domain"
	"altune/api/download/internal/ports"
)

type (
	AudioSource    = ports.AudioSource
	AudioCandidate = domain.AudioCandidate
	FindRequest    = domain.FindRequest
	FetchedAudio   = domain.FetchedAudio
	SourceName     = domain.SourceName
	SourceOrder    = ports.SourceOrder
)

const (
	ArtTrackURL    = fakesources.ArtTrackURL
	JobKindAcquire = domain.JobKindAcquire
	JobKindReplace = domain.JobKindReplace
)

var (
	NewArtTrackSource = fakesources.NewArtTrackSource
	NewUploadSource   = fakesources.NewUploadSource
	ErrNoJobAvailable = domain.ErrNoJobAvailable
)
