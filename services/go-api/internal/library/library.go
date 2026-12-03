package library

import (
	"altune/go-api/internal/library/internal/adapters/handler"
	"altune/go-api/internal/library/internal/adapters/persistence"
	"altune/go-api/internal/library/internal/adapters/storage"
	"altune/go-api/internal/library/internal/adapters/telemetry"
	"altune/go-api/internal/library/internal/domain"
	"altune/go-api/internal/library/internal/ports"
	"altune/go-api/internal/library/internal/service"
	"altune/go-api/internal/library/internal/wiring"
	"fmt"
)

type (
	AudioStoreSettings              = storage.Settings
	Track                           = domain.Track
	TrackId                         = domain.TrackId
	DownloadStatus                  = domain.DownloadStatus
	AcquisitionEvent                = domain.AcquisitionEvent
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

const (
	AcquisitionPending   = domain.AcquisitionPending
	AcquisitionReady     = domain.AcquisitionReady
	AcquisitionFailed    = domain.AcquisitionFailed
	EventFailPending     = domain.EventFailPending
	EventMarkFailed      = domain.EventMarkFailed
	EventMarkReady       = domain.EventMarkReady
	EventReplaceAudio    = domain.EventReplaceAudio
	EventRevertToPending = domain.EventRevertToPending
)

var (
	ErrTrackNotFound                   = domain.ErrTrackNotFound
	ErrIllegalAcquisitionTransition    = domain.ErrIllegalAcquisitionTransition
	ErrDBTransient                     = domain.ErrDBTransient
	ErrTrackVersionConflict            = domain.ErrTrackVersionConflict
	ErrTrackFenceSuperseded            = domain.ErrTrackFenceSuperseded
	AcquisitionStatuses                = domain.AcquisitionStatuses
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
