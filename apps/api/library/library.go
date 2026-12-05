package library

import (
	"altune/api/library/internal/adapters/handler"
	"altune/api/library/internal/adapters/persistence"
	"altune/api/library/internal/adapters/storage"
	"altune/api/library/internal/adapters/telemetry"
	"altune/api/library/internal/domain"
	"altune/api/library/internal/ports"
	"altune/api/library/internal/service"
	"altune/api/library/internal/wiring"
	"fmt"
)

type (
	AudioStoreSettings              = storage.Settings
	Track                           = domain.Track
	TrackId                         = domain.TrackId
	CatalogSource                   = domain.CatalogSource
	MBID                            = domain.MBID
	OwnedTrackRef                   = domain.OwnedTrackRef
	ReadyAudioTrack                 = ports.ReadyAudioTrack
	AudioStore                      = ports.AudioStore
	AudioLinkSigner                 = ports.AudioLinkSigner
	AudioAgeLister                  = ports.AudioAgeLister
	AudioRefPrefixLister            = ports.AudioRefPrefixLister
	ObjectAge                       = ports.ObjectAge
	TrackReadWriter                 = ports.TrackReadWriter
	InPlaceVerdict                  = ports.InPlaceVerdict
	AcquisitionScheduler            = ports.AcquisitionScheduler
	DBCallMetrics                   = ports.DBCallMetrics
	OrphanedAudio                   = ports.OrphanedAudio
	OrphanedAudioQueue              = ports.OrphanedAudioQueue
	OrphanedAudioRecorder           = ports.OrphanedAudioRecorder
	FeaturedArtistCredit            = ports.FeaturedArtistCredit
	FeaturedArtistCreditSource      = ports.FeaturedArtistCreditSource
	FeaturedArtistResolver          = ports.FeaturedArtistResolver
	SetTrackNumberService           = service.SetTrackNumberService
	PostgresTrackRepository         = persistence.PostgresTrackRepository
	PostgresOrphanedAudioRepository = persistence.PostgresOrphanedAudioRepository
	Routes                          = handler.Routes
	Deps                            = wiring.Deps
	Module                          = wiring.Module
)

var (
	ErrTrackNotFound                   = domain.ErrTrackNotFound
	ErrDBTransient                     = domain.ErrDBTransient
	ErrTrackVersionConflict            = domain.ErrTrackVersionConflict
	ErrTrackFenceSuperseded            = domain.ErrTrackFenceSuperseded
	ClaimableStatuses                  = domain.ClaimableStatuses
	RetryableStatuses                  = domain.RetryableStatuses
	UpgradableStatuses                 = domain.UpgradableStatuses
	Transition                         = domain.Transition
	NewYear                            = domain.NewYear
	NoopAcquisitionScheduler           = ports.NoopAcquisitionScheduler
	NewFeaturedArtistResolver          = service.NewFeaturedArtistResolver
	NewReconcileOrphanedAudioService   = service.NewReconcileOrphanedAudioService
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
