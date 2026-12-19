package ytdlp

import (
	"altune/api/download/internal/adapters/sourcekey"
	"altune/api/download/internal/adapters/youtube"
	"altune/api/download/internal/core"
	"altune/api/platform/outbound"
	"altune/api/shared/childprocess"
	"altune/api/shared/clock"
	"altune/api/shared/expiringcache"
	"altune/api/shared/logging"
	"altune/api/shared/music"
	"altune/api/shared/parallel"
	"altune/api/shared/redact"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	searchTimeout   = 30 * time.Second
	downloadTimeout = 5 * time.Minute
	previewTimeout  = 60 * time.Second
)

const audioFormatSelector = "140/bestaudio[ext=m4a]/bestaudio/best[height<=480][protocol=https]/best[height<=480]/best"

const aacEncodeKbps = 128

const maxDownloadedFileBytes = 200 * 1024 * 1024

var searchEngines = []string{"ytsearch5:", "scsearch5:"}

const maxConcurrentSearches = 4

const defaultYtDlpBinary = "yt-dlp"

type Client struct {
	ytDlpAuth
	canaryProbe
	inspector
	ffmpegLocation  string
	searchTimeout   time.Duration
	downloadTimeout time.Duration
	previewTimeout  time.Duration
}

type ClientSettings struct {
	Binary           string
	FFmpegLocation   string
	CookieFile       string
	JSRuntime        string
	RemoteComponents string
	POTokenURL       string
	Environment      string
	DownloadTimeout  time.Duration
	CanaryTimeout    time.Duration
}

var (
	ErrClockRequired   = errors.New("the yt-dlp client needs a clock")
	ErrSleeperRequired = errors.New("the yt-dlp client needs a sleeper")
)

func NewClient(settings ClientSettings, now clock.Func, sleep clock.Sleeper) (*Client, error) {
	if err := requirePorts(now, sleep); err != nil {
		return nil, err
	}
	auth := ytDlpAuth{
		binary:           defaultYtDlpBinary,
		cookieFile:       settings.CookieFile,
		jsRuntime:        settings.JSRuntime,
		environment:      settings.Environment,
		remoteComponents: settings.RemoteComponents,
		potURL:           settings.POTokenURL,
		now:              now,
		sleep:            sleep,
	}
	if settings.Binary != "" {
		auth.binary = settings.Binary
	}
	s := &Client{
		ytDlpAuth:       auth,
		canaryProbe:     canaryProbe{auth: auth, canaryTimeout: canaryTimeout},
		inspector:       inspector{auth: auth, inspections: expiringcache.New[string, inspection]("ytdlp-inspections", inspectCacheTTL, inspectCacheMax, now)},
		ffmpegLocation:  settings.FFmpegLocation,
		searchTimeout:   searchTimeout,
		downloadTimeout: downloadTimeout,
		previewTimeout:  previewTimeout,
	}
	if settings.DownloadTimeout > 0 {
		s.downloadTimeout = settings.DownloadTimeout
	}
	if settings.CanaryTimeout > 0 {
		s.canaryTimeout = settings.CanaryTimeout
	}
	return s, nil
}

func MustNewClient(settings ClientSettings, now clock.Func, sleep clock.Sleeper) *Client {
	s, err := NewClient(settings, now, sleep)
	if err != nil {
		panic(err)
	}
	return s
}

func requirePorts(now clock.Func, sleep clock.Sleeper) error {
	var missing []error
	if now == nil {
		missing = append(missing, fmt.Errorf("ytdlp.NewClient: %w", ErrClockRequired))
	}
	if sleep == nil {
		missing = append(missing, fmt.Errorf("ytdlp.NewClient: %w", ErrSleeperRequired))
	}
	return errors.Join(missing...)
}

const maxEmbeddedStderrBytes = 2048

const stderrTruncatedSuffix = "...(truncated)"

func embeddedStderr(stderr string) string {
	text := redact.LogText(stderr)
	if len(text) <= maxEmbeddedStderrBytes {
		return text
	}
	cut := maxEmbeddedStderrBytes
	for cut > 0 && !utf8.RuneStart(text[cut]) {
		cut--
	}
	return text[:cut] + stderrTruncatedSuffix
}

func (s *Client) Available() bool {
	return childprocess.BinaryRunnable(s.binary)
}

func (s *Client) showsSourceUnavailable(stderr string) bool {
	return !s.Available() || outbound.YtdlpOutputShowsSourceUnavailable(stderr)
}

func (s *Client) markIfUnavailable(ctx, runCtx context.Context, err error, stderr string) error {
	if core.RunTimedOut(ctx, runCtx) || s.showsSourceUnavailable(stderr) {
		return sourceUnavailable(err)
	}
	return err
}

func sourceUnavailable(err error) error {
	return &core.SourceUnavailableError{Source: SourceName, Err: err}
}

var errSearchPanicked = errors.New("yt-dlp search panicked")

type pairOutcome struct {
	candidates []core.AudioCandidate
	err        error
}

func (s *Client) runSearchPairs(ctx context.Context, queries []string) [][]pairOutcome {
	outcomes := make([][]pairOutcome, len(queries))
	for qi := range queries {
		outcomes[qi] = make([]pairOutcome, len(searchEngines))
	}

	g := parallel.New("acquisition.engine_search_panic", maxConcurrentSearches)
	for qi, query := range queries {
		for ei, engine := range searchEngines {
			spec := engine + query
			outcomes[qi][ei] = pairOutcome{err: errSearchPanicked}
			g.Go(ctx, func() {
				candidates, err := s.runYtDlpSearch(ctx, spec)
				outcomes[qi][ei] = pairOutcome{candidates: candidates, err: err}
			}, "spec", spec)
		}
	}
	_ = g.Wait()
	return outcomes
}

func logDroppedCandidates(ctx context.Context, candidates []core.AudioCandidate) {
	for _, c := range candidates {
		if !c.HasSourceKey() {
			slog.WarnContext(ctx, "acquisition.candidate_dropped_no_source_key", logging.KeyURL, c.URL, logging.KeySource, c.Source)
		}
	}
}

func (s *Client) foldEngineOutcomes(ctx context.Context, query string, outcomes []pairOutcome) ([]core.AudioCandidate, error) {
	candidates, err := core.CollectCandidates(core.CandidateSearches{
		Count: len(outcomes),
		Run: func(ei int) ([]core.AudioCandidate, error) {
			return outcomes[ei].candidates, outcomes[ei].err
		},
		OnSuccess: func(ei int, candidates []core.AudioCandidate) {
			slog.InfoContext(ctx, "acquisition.engine_search_results",
				"spec", searchEngines[ei]+query, "candidates", len(candidates))
			logDroppedCandidates(ctx, candidates)
		},
		OnError: func(ei int, err error) {
			slog.WarnContext(ctx, "acquisition.engine_search_failed",
				"spec", searchEngines[ei]+query, logging.KeyError, redact.LogError(err))
		},
		AllFailed: func(firstErr error) error {
			return fmt.Errorf("all search engines failed: %w", firstErr)
		},
	})
	if err != nil {
		return candidates, fmt.Errorf("search the engines: %w", err)
	}
	return candidates, nil
}

func (s *Client) SearchQueries(ctx context.Context, queries []string) ([]core.AudioCandidate, error) {
	outcomes := s.runSearchPairs(ctx, queries)

	candidates, err := core.CollectCandidates(core.CandidateSearches{
		Count: len(queries),
		Run: func(qi int) ([]core.AudioCandidate, error) {
			return s.foldEngineOutcomes(ctx, queries[qi], outcomes[qi])
		},
		OnSuccess: func(qi int, candidates []core.AudioCandidate) {
			slog.InfoContext(ctx, "acquisition.search_query_results",
				"query", queries[qi], "candidates", len(candidates))
		},
		OnError: func(qi int, err error) {
			slog.WarnContext(ctx, "acquisition.search_query_failed",
				"query", queries[qi], logging.KeyError, redact.LogError(err))
		},
		AllFailed: func(firstErr error) error { return firstErr },
	})
	if err != nil {
		return candidates, fmt.Errorf("search the queries: %w", err)
	}
	return candidates, nil
}

func (s *Client) runYtDlpSearch(ctx context.Context, searchSpec string) ([]core.AudioCandidate, error) {
	searchCtx, cancel := context.WithTimeout(ctx, s.searchTimeout)
	defer cancel()

	args := []string{
		"--dump-json",
		"--no-download",
		"--flat-playlist",
		"--",
		searchSpec,
	}
	cookies, err := s.leaseCookieJar(ctx, "search", searchSpec)
	if err != nil {
		return nil, fmt.Errorf("yt-dlp search: copy cookie jar: %w", err)
	}
	defer cookies.cleanup()
	args = s.authFlags(args, cookies.path)

	lines, stderr, err := outbound.YtdlpDumpJSONFrom(searchCtx, s.binary, args)
	cookies.settle(ctx, err, stderr)
	if err != nil {
		searchErr := fmt.Errorf("yt-dlp search: %w (stderr: %s)", err, embeddedStderr(stderr))
		return nil, s.markIfUnavailable(ctx, searchCtx, searchErr, stderr)
	}

	candidates, skipped := candidatesFromEntryLines(lines)
	if len(lines) > 0 && len(candidates) == 0 {
		return nil, fmt.Errorf("yt-dlp search: %d lines, 0 parsable", len(lines))
	}
	if skipped > 0 {
		slog.WarnContext(ctx, "acquisition.search_lines_skipped",
			"spec", searchSpec, "lines", len(lines), "skipped", skipped)
	}

	return candidates, nil
}

func candidatesFromEntryLines(lines [][]byte) (candidates []core.AudioCandidate, skipped int) {
	for _, line := range lines {
		var entry Entry
		if err := json.Unmarshal(line, &entry); err != nil || entry.WebpageURL == "" {
			skipped++
			continue
		}
		candidates = append(candidates, CandidateFromEntry(entry))
	}
	return candidates, skipped
}

func (s *Client) Download(ctx context.Context, url, outDir string) (core.FetchedAudio, error) {
	return s.fetchAudio(ctx, fetchRun{name: "download", timeout: s.downloadTimeout}, url, outDir)
}

func (s *Client) DownloadPreview(ctx context.Context, url, outDir string, seconds int) (string, error) {
	firstSeconds := []string{"--download-sections", fmt.Sprintf("*0-%d", seconds)}
	fetched, err := s.fetchAudio(ctx, fetchRun{name: "preview", sectionArgs: firstSeconds, timeout: s.previewTimeout}, url, outDir)
	return fetched.Path, err
}

const (
	sourceFormatPrefix = "altune-source-format:"
	outputPathPrefix   = "altune-output-path:"

	sourceFormatFields = 3
)

func parseSourceFormat(stdout string) core.SourceFormat {
	for line := range strings.Lines(stdout) {
		fields, ok := strings.CutPrefix(strings.TrimSpace(line), sourceFormatPrefix)
		if !ok {
			continue
		}
		parts := strings.Split(fields, "|")
		if len(parts) != sourceFormatFields {
			return core.SourceFormat{}
		}
		format := core.SourceFormat{ID: core.SourceFormatID(parts[0]), Codec: parts[1]}
		if kbps, err := strconv.ParseFloat(parts[2], 64); err == nil {
			format.Kbps = int(math.Round(kbps))
		}
		return format
	}
	return core.SourceFormat{}
}

type fetchRun struct {
	name        string
	sectionArgs []string
	timeout     time.Duration
}

func (s *Client) fetchAudio(ctx context.Context, run fetchRun, url, outDir string) (core.FetchedAudio, error) {
	outTemplate := filepath.Join(outDir, "%(title)s.%(ext)s")
	args := []string{
		"-f", audioFormatSelector,
		"-x",
		"--audio-format", "m4a",
		"--audio-quality", fmt.Sprintf("%dK", aacEncodeKbps),
		"--max-filesize", strconv.Itoa(maxDownloadedFileBytes),
		"--no-progress",
		"--print", "after_move:" + sourceFormatPrefix + "%(format_id)s|%(acodec)s|%(abr)s",
		"--print", "after_move:" + outputPathPrefix + "%(filepath)s",
		"-o", outTemplate,
	}
	args = append(args, run.sectionArgs...)
	args = append(args, "--", ytDlpURL(url))

	if s.ffmpegLocation != "" {
		args = append([]string{"--ffmpeg-location", s.ffmpegLocation}, args...)
	}
	cookies, err := s.leaseCookieJar(ctx, run.name, url)
	if err != nil {
		return core.FetchedAudio{}, fmt.Errorf("yt-dlp download: copy cookie jar: %w", err)
	}
	defer cookies.cleanup()
	args = s.authFlags(args, cookies.path)

	runCtx, cancel := context.WithTimeout(ctx, run.timeout)
	defer cancel()
	stdout, stderr, err := childprocess.Run(runCtx, s.binary, args...)
	cookies.settle(ctx, err, stderr)
	if err != nil {
		fetchErr := fmt.Errorf("yt-dlp download: %w (stderr: %s)", err, embeddedStderr(stderr))
		return core.FetchedAudio{}, s.markIfUnavailable(ctx, runCtx, fetchErr, stderr)
	}

	path, err := validatedOutputPath(outDir, parseOutputPath(stdout))
	if err != nil {
		return core.FetchedAudio{}, err
	}
	return core.FetchedAudio{Path: path, Format: parseSourceFormat(stdout)}, nil
}

func parseOutputPath(stdout string) string {
	for line := range strings.Lines(stdout) {
		if path, ok := strings.CutPrefix(strings.TrimSpace(line), outputPathPrefix); ok {
			return path
		}
	}
	return ""
}

func validatedOutputPath(outDir, printed string) (string, error) {
	if printed == "" {
		return "", errors.New("no output path printed by yt-dlp")
	}
	rel, err := filepath.Rel(outDir, printed)
	if err != nil || !filepath.IsLocal(rel) || filepath.Ext(printed) != ".m4a" {
		return "", fmt.Errorf("yt-dlp printed an output path outside %s or not an m4a: %s", outDir, printed)
	}
	info, err := os.Stat(printed)
	if err != nil {
		return "", fmt.Errorf("stat downloaded file in %s: %w", outDir, err)
	}
	const minFileSize = 10 * 1024
	if info.Size() < minFileSize {
		return "", fmt.Errorf("downloaded file too small (%d bytes), likely corrupt", info.Size())
	}
	if info.Size() > maxDownloadedFileBytes {
		return "", fmt.Errorf("downloaded file too large (%d bytes, cap %d), not a single track", info.Size(), maxDownloadedFileBytes)
	}
	return printed, nil
}

type Entry struct {
	Title      string            `json:"title"`
	Duration   music.TrackLength `json:"duration"`
	WebpageURL string            `json:"webpage_url"`
	Channel    string            `json:"channel"`
	Categories []string          `json:"categories"`
	ViewCount  int64             `json:"view_count"`
}

func CandidateFromEntry(e Entry) core.AudioCandidate {
	return core.AudioCandidate{
		Title:         e.Title,
		Duration:      e.Duration,
		URL:           e.WebpageURL,
		SourceKey:     sourcekey.Of(e.WebpageURL),
		Channel:       e.Channel,
		ChannelFacts:  youtube.ChannelFactsOf(e.Channel),
		IsMarkedMusic: youtube.IsMusic(e.Categories),
		ViewCount:     e.ViewCount,
		Kind:          core.KindUpload,
	}
}
