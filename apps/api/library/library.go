package library

import (
	"altune/api/library/internal/adapters/handler"
	"altune/api/library/internal/adapters/persistence"
	"altune/api/library/internal/adapters/storage"
	"altune/api/library/internal/adapters/telemetry"
	"altune/api/library/internal/core"
	"altune/api/library/internal/ports"
	"altune/api/library/internal/shell"
	"altune/api/library/internal/wiring"
	"fmt"
)

type (
	AudioStoreSettings              = storage.Settings
	Track                           = core.Track
	TrackId                         = core.TrackId
	CatalogSource                   = core.CatalogSource
	MBID                            = core.MBID
	OwnedTrackRef                   = core.OwnedTrackRef
	ReadyAudioTrack                 = ports.ReadyAudioTrack
	AudioStore                      = ports.AudioStore
	AudioLinkSigner                 = ports.AudioLinkSigner
	AudioAgeLister                  = ports.AudioAgeLister
	AudioRefPrefixLister            = ports.AudioRefPrefixLister
	ObjectAge                       = ports.ObjectAge
	TrackReadWriter                 = ports.TrackReadWriter
	InPlaceVerdict                  = ports.InPlaceVerdict
	WriteGuard                      = core.WriteGuard
	AcquisitionScheduler            = ports.AcquisitionScheduler
	DownloadAttempt                 = core.DownloadAttempt
	DownloadAttemptReader           = ports.DownloadAttemptReader
	DBCallMetrics                   = ports.DBCallMetrics
	OrphanedAudio                   = ports.OrphanedAudio
	OrphanedAudioQueue              = ports.OrphanedAudioQueue
	OrphanedAudioRecorder           = ports.OrphanedAudioRecorder
	FeaturedArtistCredit            = ports.FeaturedArtistCredit
	FeaturedArtistCreditSource      = ports.FeaturedArtistCreditSource
	FeaturedArtistResolver          = ports.FeaturedArtistResolver
	SetTrackNumberService           = shell.SetTrackNumberService
	PostgresTrackRepository         = persistence.PostgresTrackRepository
	PostgresOrphanedAudioRepository = persistence.PostgresOrphanedAudioRepository
	Routes                          = handler.Routes
	Deps                            = wiring.Deps
	Module                          = wiring.Module
)

var (
	ErrTrackNotFound                   = core.ErrTrackNotFound
	ErrDBTransient                     = core.ErrDBTransient
	ErrTrackVersionConflict            = core.ErrTrackVersionConflict
	ErrTrackFenceSuperseded            = core.ErrTrackFenceSuperseded
	ClaimableStatuses                  = core.ClaimableStatuses
	UpgradableStatuses                 = core.UpgradableStatuses
	Transition                         = core.Transition
	NewYear                            = core.NewYear
	NewFeaturedArtistResolver          = shell.NewFeaturedArtistResolver
	NewReconcileOrphanedAudioService   = shell.NewReconcileOrphanedAudioService
	NewPostgresTrackRepository         = persistence.NewPostgresTrackRepository
	NewPostgresOrphanedAudioRepository = persistence.NewPostgresOrphanedAudioRepository
	NewAudioStore                      = storage.NewAudioStore
	NewAudioStoreMetrics               = telemetry.NewAudioStoreMetrics
	NewDBCallMetrics                   = telemetry.NewDBCallMetrics
	NewFSCallMetrics                   = telemetry.NewFSCallMetrics
	ReadSnapshot                       = telemetry.ReadSnapshot
)

func New(d Deps) (*Module, error) {
	m, err := wiring.New(d)
	if err != nil {
		return nil, fmt.Errorf("build the library module: %w", err)
	}
	return m, nil
}
