package soundcloud

import (
	"altune/go-api/internal/platform/outbound"
	"altune/go-api/internal/search/internal/domain"
	"altune/go-api/internal/shared/music"
	"altune/go-api/internal/shared/parallel"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

const maxConcurrentYtdlp = 3

type SoundCloudAdapter struct {
	slots    *parallel.Slots
	dumpJSON YtdlpRunner
}

type YtdlpRunner func(ctx context.Context, args []string) ([][]byte, string, error)

func NewSoundCloudAdapter() *SoundCloudAdapter {
	return NewSoundCloudAdapterWithRunner(outbound.YtdlpDumpJSON)
}

func NewSoundCloudAdapterWithRunner(run YtdlpRunner) *SoundCloudAdapter {
	return &SoundCloudAdapter{
		slots:    parallel.MustNewSlots(maxConcurrentYtdlp),
		dumpJSON: run,
	}
}

const soundCloudSearchTimeout = 5 * time.Second

func (a *SoundCloudAdapter) SearchTimeout() time.Duration { return soundCloudSearchTimeout }

func (a *SoundCloudAdapter) Name() domain.ProviderName { return domain.ProviderSoundCloud }

func (a *SoundCloudAdapter) SupportedKinds() map[domain.ResultKind]bool {
	return map[domain.ResultKind]bool{
		domain.ResultKindTrack: true,
	}
}

func (a *SoundCloudAdapter) Search(ctx context.Context, query string, kinds map[domain.ResultKind]bool) ([]domain.SearchResult, error) {
	if !kinds[domain.ResultKindTrack] {
		return nil, nil
	}

	if !a.slots.TryAcquire() {
		return nil, domain.ErrYtdlpBusy
	}
	defer a.slots.Release()

	args := []string{
		"--dump-json",
		"--flat-playlist",
		"--no-download",
		fmt.Sprintf("scsearch5:%s", query),
	}

	lines, stderr, err := a.dumpJSON(ctx, args)
	detail := strings.TrimSpace(stderr)
	if err != nil && detail != "" {
		return nil, fmt.Errorf("yt-dlp soundcloud search: %w: %s", err, detail)
	}
	if err != nil {
		return nil, fmt.Errorf("yt-dlp soundcloud search: %w", err)
	}

	var results []domain.SearchResult
	for _, line := range lines {
		var entry struct {
			Title         string  `json:"title"`
			Uploader      string  `json:"uploader"`
			Duration      float64 `json:"duration"`
			WebpageURL    string  `json:"webpage_url"`
			ID            string  `json:"id"`
			Thumbnail     string  `json:"thumbnail"`
			PlaybackCount int64   `json:"playback_count"`
		}
		if err := json.Unmarshal(line, &entry); err != nil {
			continue
		}

		extras := domain.Extras{PlaybackCount: max(entry.PlaybackCount, 0)}

		r := domain.NewProviderResult(domain.ResultKindTrack, entry.Title, entry.Uploader, entry.Thumbnail,
			domain.ProviderLink{Provider: domain.ProviderSoundCloud, ExternalID: domain.ProviderExternalID(entry.ID), URL: entry.WebpageURL},
			extras)
		r.Duration = music.KnownTrackLength(entry.Duration)
		results = append(results, r)
	}

	return results, nil
}
