package soundcloud

import (
	"altune/api/platform/outbound"
	"altune/api/search/internal/core"
	"altune/api/shared/music"
	"altune/api/shared/parallel"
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

func (a *SoundCloudAdapter) Name() core.Provider { return core.ProviderSoundCloud }

func (a *SoundCloudAdapter) SupportedKinds() map[core.ResultKind]bool {
	return map[core.ResultKind]bool{
		core.ResultKindTrack: true,
	}
}

func (a *SoundCloudAdapter) Search(ctx context.Context, query string, kinds map[core.ResultKind]bool) ([]core.SearchResult, error) {
	if !kinds[core.ResultKindTrack] {
		return nil, nil
	}

	if !a.slots.TryAcquire() {
		return nil, core.ErrYtdlpBusy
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

	var results []core.SearchResult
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

		extras := core.Extras{PlaybackCount: max(entry.PlaybackCount, 0)}

		r := core.NewProviderResult(core.ResultKindTrack, entry.Title, entry.Uploader, entry.Thumbnail,
			core.ProviderLink{Provider: core.ProviderSoundCloud, ExternalID: core.ProviderExternalID(entry.ID), URL: entry.WebpageURL},
			extras)
		r.Duration = music.KnownTrackLength(entry.Duration)
		results = append(results, r)
	}

	return results, nil
}
