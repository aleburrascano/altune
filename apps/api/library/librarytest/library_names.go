package librarytest

import (
	"altune/api/library/internal/adapters/storage"
	"altune/api/library/internal/adapters/telemetry"
	"altune/api/library/internal/core"
	"altune/api/library/internal/shell"
)

type (
	FeaturedArtist  = core.FeaturedArtist
	MetricsSnapshot = telemetry.Snapshot
)

var (
	ErrAudioNotAvailable           = core.ErrAudioNotAvailable
	ErrAudioTemporarilyUnavailable = core.ErrAudioTemporarilyUnavailable
	ErrTrackMissing                = core.ErrTrackMissing
	KnownCatalogProviders          = core.KnownCatalogProviders
	NewStreamTrackService          = shell.NewStreamTrackService
	NewFilesystemAudioStore        = storage.NewFilesystemAudioStore
)
