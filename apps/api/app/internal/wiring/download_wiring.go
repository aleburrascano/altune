package wiring

import (
	"altune/api/app/internal/adapters/downloadfromlibrary"
	"altune/api/app/internal/adapters/downloadfromsearch"
	"altune/api/download"
	"altune/api/library"
	"altune/api/platform/monitoring"
	"altune/api/platform/outbound"
	"altune/api/search"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"context"
	"fmt"
	"net/http"
	"time"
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
	sources, err := download.LiveSources(ctx, DownloadSettings(a.cfg), a.redisClient, transport, newOutboundClient)
	if err != nil {
		return nil, fmt.Errorf("wire audio sources: %w", err)
	}
	module, err := download.New(ctx, download.Deps{
		Settings:          DownloadSettings(a.cfg),
		Transport:         transport,
		Database:          download.NewDatabase(a.pool),
		Redis:             a.redisClient,
		Events:            tap,
		NewClient:         newOutboundClient,
		Library:           downloadfromlibrary.NewLibraryTracks(trackRepo, clock.Now, ids.Real),
		InPlaceVerdicts:   downloadfromlibrary.NewInPlaceVerdicts(trackRepo),
		AudioStore:        audioStore,
		StoredAudio:       downloadfromlibrary.NewStoredAudioReader(audioStore),
		Orphans:           downloadfromlibrary.NewOrphanedAudioRecorder(library.NewPostgresOrphanedAudioRepository(a.pool, dbMetrics)),
		RecordingResolver: recording.Resolver,
		RecordingLookup:   recording.Lookup,
		Rerecordings:      recording.Rerecordings,
		Sources:           sources,
	})
	if err != nil {
		return nil, fmt.Errorf("build download: %w", err)
	}
	return module, nil
}

func newOutboundClient(timeout time.Duration, transport http.RoundTripper) *http.Client {
	return outbound.MustNewClient(timeout, transport)
}
