package downloadtest

import (
	"altune/api/download/internal/adapters/fakesources"
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
)

type (
	AudioSource    = ports.AudioSource
	AudioCandidate = core.AudioCandidate
	FindRequest    = core.FindRequest
	FetchedAudio   = core.FetchedAudio
	SourceName     = core.SourceName
	SourceOrder    = ports.SourceOrder
)

const (
	ArtTrackURL    = fakesources.ArtTrackURL
	JobKindAcquire = core.JobKindAcquire
	JobKindReplace = core.JobKindReplace
)

var (
	NewArtTrackSource = fakesources.NewArtTrackSource
	NewUploadSource   = fakesources.NewUploadSource
	ErrNoJobAvailable = core.ErrNoJobAvailable
)
