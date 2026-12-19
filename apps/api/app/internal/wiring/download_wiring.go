package wiring

import (
	"altune/api/app/internal/adapters/downloadfromlibrary"
	"altune/api/app/internal/adapters/downloadfrommonitoring"
	"altune/api/app/internal/adapters/downloadfromsearch"
	"altune/api/download"
	"altune/api/library"
	"altune/api/platform/monitoring"
	"altune/api/platform/outbound"
	"altune/api/search"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"altune/api/shared/random"
	"context"
	"fmt"
	"net/http"
)

type downloadWiring struct {
	infra
}

func (a *downloadWiring) wireDownload(
	ctx context.Context,
	transport http.RoundTripper,
	tap *monitoring.EventTap,
	disc *search.Module,
	audioStore library.AudioStore,
	trackRepo *library.PostgresTrackRepository,
	dbMetrics library.DBCallMetrics,
) (*download.Module, error) {
	recording, err := downloadfromsearch.RecordingOptions(disc)
	if err != nil {
		return nil, fmt.Errorf("wire recording resolver: %w", err)
	}
	sources, err := download.LiveSources(ctx, download.SourceDeps{
		Settings: DownloadSettings(a.cfg), Redis: a.redisClient, Transport: transport, NewClient: outbound.MustNewClient, Now: clock.Now, Sleep: clock.Sleep,
	})
	if err != nil {
		return nil, fmt.Errorf("wire audio sources: %w", err)
	}
	serverEvents, err := monitoring.NewServerEventRecorder(monitoring.NewPostgresClientEventStore(a.pool), clock.Now)
	if err != nil {
		return nil, fmt.Errorf("wire pipeline events: %w", err)
	}
	downloadDB := download.NewDatabase(a.pool)
	module, err := download.New(ctx, download.Deps{
		PipelineEvents:    downloadfrommonitoring.NewPipelineEvents(serverEvents),
		Settings:          DownloadSettings(a.cfg),
		Transport:         transport,
		Database:          downloadDB,
		Redis:             a.redisClient,
		Events:            tap,
		NewClient:         outbound.MustNewClient,
		Library:           downloadfromlibrary.NewLibraryTracks(downloadfromlibrary.Deps{Store: trackRepo, Now: clock.Now, IDs: ids.Real, Outbox: downloadDB.EventOutbox()}),
		InPlaceVerdicts:   downloadfromlibrary.NewInPlaceVerdicts(trackRepo),
		AudioStore:        downloadfromlibrary.NewAudioWriter(audioStore),
		StoredAudio:       downloadfromlibrary.NewStoredAudioReader(audioStore),
		Orphans:           downloadfromlibrary.NewOrphanedAudioRecorder(library.NewPostgresOrphanedAudioRepository(a.pool, dbMetrics)),
		RecordingResolver: recording.Resolver,
		RecordingLookup:   recording.Lookup,
		Rerecordings:      recording.Rerecordings,
		Sources:           sources,
		Now:               clock.Now,
		Sleep:             clock.Sleep,
		NewTimer:          clock.NewTimer,
		NewTimeout:        clock.NewTimeout,
		NewTicker:         clock.NewTicker,
		Random:            random.Real,
	})
	if err != nil {
		return nil, fmt.Errorf("build download: %w", err)
	}
	return module, nil
}
