package downloadtest

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/shell/pipeline"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

type AnsweringSource struct {
	Source   core.SourceName
	Found    []core.AudioCandidate
	FindErr  error
	FetchErr error
	Stall    bool
}

func (s *AnsweringSource) Name() core.SourceName { return s.Source }

func (s *AnsweringSource) Find(ctx context.Context, _ core.FindRequest) ([]core.AudioCandidate, error) {
	if s.Stall {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	return s.Found, s.FindErr
}

func (s *AnsweringSource) Fetch(context.Context, core.AudioCandidate, string) (core.FetchedAudio, error) {
	if s.FetchErr != nil {
		return core.FetchedAudio{}, s.FetchErr
	}
	return core.FetchedAudio{}, errors.New("nothing to fetch")
}

type FreshAudioSource struct{}

func (FreshAudioSource) Name() core.SourceName { return "new-audio" }

func (FreshAudioSource) Find(context.Context, core.FindRequest) ([]core.AudioCandidate, error) {
	return []core.AudioCandidate{Candidate(
		"https://www.youtube.com/watch?v=freshAAAAAA",
		WithTitle("Blinding Lights"),
		WithChannel("The Weeknd - Topic"),
		WithCategories([]string{"Music"}),
	)}, nil
}

func (FreshAudioSource) Fetch(_ context.Context, _ core.AudioCandidate, outDir string) (core.FetchedAudio, error) {
	path := filepath.Join(outDir, "audio.mp3")
	return core.FetchedAudio{Path: path}, writeAudio(path, []byte("new bytes"))
}

type BlockingSource struct {
	*FakeAudioSearcher
	Searching chan struct{}
	announce  sync.Once
}

func NewBlockingSource() *BlockingSource {
	return &BlockingSource{FakeAudioSearcher: &FakeAudioSearcher{}, Searching: make(chan struct{})}
}

func (s *BlockingSource) Find(ctx context.Context, _ core.FindRequest) ([]core.AudioCandidate, error) {
	s.announce.Do(func() { close(s.Searching) })
	<-ctx.Done()
	return nil, errors.New("upstream closed")
}

type FakeAudioSearcher struct {
	Results      []core.AudioCandidate
	SearchErr    error
	DownloadPath string
	DownloadErr  error
	Searched     bool
	DownloadURLs []string
	Requests     []core.FindRequest
	mu           sync.Mutex
}

func (s *FakeAudioSearcher) Search(_ context.Context, _ string) ([]core.AudioCandidate, error) {
	s.mu.Lock()
	s.Searched = true
	s.mu.Unlock()
	return s.Results, s.SearchErr
}

func (s *FakeAudioSearcher) Download(_ context.Context, url, _ string) (string, error) {
	s.mu.Lock()
	s.DownloadURLs = append(s.DownloadURLs, url)
	s.mu.Unlock()
	return s.DownloadPath, s.DownloadErr
}

func (s *FakeAudioSearcher) Name() core.SourceName { return "fake" }

func (s *FakeAudioSearcher) Find(ctx context.Context, req core.FindRequest) ([]core.AudioCandidate, error) {
	s.mu.Lock()
	s.Requests = append(s.Requests, req)
	s.mu.Unlock()
	return s.Search(ctx, "")
}

func (s *FakeAudioSearcher) Fetch(ctx context.Context, c core.AudioCandidate, outDir string) (core.FetchedAudio, error) {
	path, err := s.Download(ctx, c.URL, outDir)
	return core.FetchedAudio{Path: path}, err
}

type PerURLSource struct {
	Found   []core.AudioCandidate
	Formats map[string]core.SourceFormat
	Broken  map[string]bool
}

func (PerURLSource) Name() core.SourceName { return "per-url" }

func (s PerURLSource) Find(context.Context, core.FindRequest) ([]core.AudioCandidate, error) {
	return s.Found, nil
}

func (s PerURLSource) Fetch(_ context.Context, candidate core.AudioCandidate, outDir string) (core.FetchedAudio, error) {
	if s.Broken[candidate.URL] {
		return core.FetchedAudio{}, errors.New("fetch failed")
	}
	path := filepath.Join(outDir, "audio.mp3")
	return core.FetchedAudio{Path: path, Format: s.Formats[candidate.URL]}, writeAudio(path, []byte("audio bytes"))
}

func writeAudio(path string, content []byte) error {
	if err := os.WriteFile(path, content, 0o600); err != nil {
		return fmt.Errorf("write the fetched audio %s: %w", path, err)
	}
	return nil
}

func FirstTierOutage() *pipeline.SourceRegistry {
	blocked := &AnsweringSource{
		Source: "ytmsearch",
		Found: []core.AudioCandidate{Candidate(
			"https://music.youtube.com/watch?v=artTrackAAA",
			WithTitle("Blinding Lights"),
			WithKind(core.KindOfficialAudio),
		)},
		FetchErr: &core.SourceUnavailableError{
			Source: "ytmsearch",
			Err:    errors.New("yt-dlp download: HTTP Error 429: Too Many Requests"),
		},
	}
	return pipeline.NewSourceRegistryWithFallback([]ports.AudioSource{blocked}, []ports.AudioSource{&AnsweringSource{Source: "ytdlp"}})
}

func BrokenSearchBesideEmptyResults() *pipeline.SourceRegistry {
	broken := &AnsweringSource{Source: "ytdlp", FindErr: errors.New("yt-dlp search: output parsed to nothing")}
	return pipeline.NewSourceRegistry(broken, &AnsweringSource{Source: "ytmsearch"})
}
