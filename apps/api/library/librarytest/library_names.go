package librarytest

import (
	"altune/api/library/internal/adapters/storage"
	"altune/api/library/internal/adapters/telemetry"
	"altune/api/library/internal/domain"
	"altune/api/library/internal/service"
)

type (
	FeaturedArtist  = domain.FeaturedArtist
	MetricsSnapshot = telemetry.Snapshot
)

var (
	ErrAudioNotAvailable           = domain.ErrAudioNotAvailable
	ErrAudioTemporarilyUnavailable = domain.ErrAudioTemporarilyUnavailable
	ErrTrackMissing                = domain.ErrTrackMissing
	KnownCatalogProviders          = domain.KnownCatalogProviders
	NewStreamTrackService          = service.NewStreamTrackService
	NewFilesystemAudioStore        = storage.NewFilesystemAudioStore
)
