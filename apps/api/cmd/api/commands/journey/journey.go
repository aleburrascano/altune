package journey

import (
	"altune/api/app"
	"altune/api/download"
	"altune/api/search"
	"altune/api/shared/config"
	"altune/api/shared/music"
	"altune/api/shared/redact"
	"altune/api/shared/telemetry"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	searchQuery   = "Bohemian Rhapsody"
	searchLimit   = 10
	searchTimeout = 60 * time.Second
)

var (
	errNoResults = errors.New("no results")
	errNoFinder  = errors.New("search built no find of tracks")
	errEmptyFile = errors.New("downloaded file is empty")
)

type Searcher interface {
	FindRecordings(ctx context.Context, text string, limit int) ([]music.RecordingIdentity, error)
}

func TrackFinder(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool) (Searcher, error) {
	disc, err := EvalModule(ctx, cfg, pool)
	if err != nil {
		return nil, err
	}
	if disc.Tracks == nil {
		return nil, errNoFinder
	}
	return disc.Tracks, nil
}

func EvalModule(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool) (*search.Module, error) {
	disc, _, err := EvalModuleWrapped(ctx, cfg, pool, func(t http.RoundTripper) http.RoundTripper { return t })
	return disc, err
}

func EvalModuleWrapped(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool, wrap func(http.RoundTripper) http.RoundTripper) (*search.Module, http.RoundTripper, error) {
	tracker, err := app.NewTracker(cfg)
	if err != nil {
		return nil, nil, fmt.Errorf("new tracker: %w", err)
	}
	metrics := telemetry.NewRegistry()
	provided, err := app.NewProviderTransport(metrics)
	if err != nil {
		return nil, nil, fmt.Errorf("new: %w", err)
	}
	transport := wrap(provided)
	disc, err := app.NewEvalDiscovery(ctx, cfg, app.EvalHandles{Pool: pool, Transport: transport, Tracker: tracker, Metrics: metrics})
	if err != nil {
		return nil, nil, fmt.Errorf("new eval discovery: %w", err)
	}
	return disc, transport, nil
}

func Run(ctx context.Context, searcher Searcher, downloader download.YouTubeDownloader, out io.Writer) error {
	resultCount, err := runSearch(ctx, searcher)
	if err != nil {
		return StepFailed("search", err)
	}
	_, _ = fmt.Fprintf(out, "journey-check: search ok (%d results)\n", resultCount)

	size, err := runDownload(ctx, downloader)
	if err != nil {
		return StepFailed("download", err)
	}
	_, _ = fmt.Fprintf(out, "journey-check: download ok (%d bytes)\n", size)
	return nil
}

func runSearch(ctx context.Context, searcher Searcher) (int, error) {
	searchCtx, cancel := context.WithTimeout(ctx, searchTimeout)
	defer cancel()
	recordings, err := searcher.FindRecordings(searchCtx, searchQuery, searchLimit)
	if err != nil {
		return 0, fmt.Errorf("find recordings: %w", err)
	}
	if len(recordings) == 0 {
		return 0, errNoResults
	}
	return len(recordings), nil
}

func runDownload(ctx context.Context, downloader download.YouTubeDownloader) (int64, error) {
	outDir, err := os.MkdirTemp("", "journey-check-*")
	if err != nil {
		return 0, fmt.Errorf("mkdir temp: %w", err)
	}
	defer func() { _ = os.RemoveAll(outDir) }()

	fetched, err := downloader.Download(ctx, download.YouTubeCanaryURL, outDir)
	if err != nil {
		return 0, fmt.Errorf("download: %w", err)
	}
	info, err := os.Stat(fetched.Path)
	if err != nil {
		return 0, fmt.Errorf("stat: %w", err)
	}
	if info.Size() == 0 {
		return 0, errEmptyFile
	}
	return info.Size(), nil
}

func StepFailed(step string, err error) error {
	return fmt.Errorf("journey-check: %s failed: %s", step, redact.LogText(err.Error()))
}
