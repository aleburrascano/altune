package wiring

import (
	"altune/api/library/internal/adapters/handler"
	"altune/api/library/internal/adapters/persistence"
	"altune/api/library/internal/ports"
	"altune/api/library/internal/shell"
	"altune/api/shared/clock"
	"altune/api/shared/events"
	"altune/api/shared/ids"
	"errors"
	"fmt"
)

var errDepsIncomplete = errors.New("library: New needs a database, database call metrics, an events publisher, an acquisition scheduler, a download attempt reader, audio links (a signer that reports SignsLinks false when the store cannot sign), audio metrics and a stream recovery switch")

type Deps struct {
	DB              persistence.Database
	DBMetrics       ports.DBCallMetrics
	Events          events.Publisher
	Scheduler       ports.AcquisitionScheduler
	Attempts        ports.DownloadAttemptReader
	AudioStore      ports.AudioStore
	AudioLinks      ports.AudioLinkSigner
	AudioMetrics    ports.AudioStoreMetrics
	Featured        ports.FeaturedArtistResolver
	StreamRecovery  func() bool
	PrefetchEnabled bool
}

func (d Deps) validate() error {
	if d.DB == nil || d.DBMetrics == nil || d.Events == nil || d.Scheduler == nil || d.Attempts == nil || d.AudioLinks == nil || d.AudioMetrics == nil || d.StreamRecovery == nil {
		return errDepsIncomplete
	}
	return nil
}

type Module struct {
	SetTrackNumber *shell.SetTrackNumberService
	OrphanedAudio  *persistence.PostgresOrphanedAudioRepository
	routes         handler.Routes
}

func (m *Module) Routes() handler.Routes { return m.routes }

func New(d Deps) (*Module, error) {
	if err := d.validate(); err != nil {
		return nil, err
	}
	catalogTracks := persistence.NewPostgresCatalogTrackRepository(d.DB, d.DBMetrics)
	playlists := persistence.NewPostgresPlaylistRepository(d.DB, d.DBMetrics)
	orphanedAudio := persistence.NewPostgresOrphanedAudioRepository(d.DB, d.DBMetrics)

	addTrack, err := shell.NewAddTrackService(catalogTracks, handler.NewWireEvents(d.Events), d.Scheduler, clock.Now, ids.Real)
	if err != nil {
		return nil, fmt.Errorf("build the add-track service: %w", err)
	}
	playlistLifecycle, err := shell.NewPlaylistLifecycleService(playlists, d.Events, clock.Now, ids.Real)
	if err != nil {
		return nil, fmt.Errorf("build the playlist lifecycle service: %w", err)
	}
	playlistMembership, err := shell.NewPlaylistMembershipService(playlists, catalogTracks, d.Events, clock.Now)
	if err != nil {
		return nil, fmt.Errorf("build the playlist membership service: %w", err)
	}

	setTrackNumber := shell.NewSetTrackNumberService(catalogTracks)
	listTracks := shell.NewListTracksService(catalogTracks)
	trackStatus := shell.NewGetTrackStatusService(catalogTracks, persistence.NewPostgresTrackFactsRepository(d.DB, d.DBMetrics), d.Attempts)
	deleteTrack := shell.NewDeleteTrackService(catalogTracks, d.AudioStore, d.Events, d.AudioMetrics, orphanedAudio)
	backfillFeatured := shell.MustNewBackfillFeaturedService(catalogTracks, catalogTracks, d.Featured, clock.Now, shell.BackfillSettings{})
	listFeaturing := shell.NewListFeaturingService(catalogTracks)
	streamTrack := shell.NewStreamTrackService(catalogTracks, d.AudioStore, d.Scheduler, d.AudioMetrics, d.StreamRecovery, clock.Now)
	audioLink := shell.MustNewAudioURLService(catalogTracks, d.AudioLinks, clock.Now, d.AudioMetrics)

	featuredHandler := handler.NewFeaturedArtistHandler(backfillFeatured, listFeaturing)
	return &Module{
		SetTrackNumber: setTrackNumber,
		OrphanedAudio:  orphanedAudio,
		routes: handler.NewRoutes(
			handler.MustNewTrackHandler(addTrack, listTracks, trackStatus, deleteTrack, setTrackNumber, featuredHandler, clock.Now),
			handler.NewLibraryHandler(shell.NewLibraryLensService(catalogTracks)),
			handler.MustNewPlaylistHandler(playlistLifecycle, playlistMembership, clock.Now),
			handler.MustNewStreamHandler(streamTrack, clock.Now, handler.StreamSettings{}),
			handler.MustNewAudioURLHandler(audioLink, clock.Now, handler.AudioURLSettings{PrefetchDisabled: !d.PrefetchEnabled}),
		),
	}, nil
}
