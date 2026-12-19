package downloadtest

import (
	"altune/api/download/internal/domain"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/service/pipeline"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

type AnsweringSource struct {
	Source   domain.SourceName
	Found    []domain.AudioCandidate
	FindErr  error
	FetchErr error
	Stall    bool
}

func (s *AnsweringSource) Name() domain.SourceName { return s.Source }

func (s *AnsweringSource) Find(ctx context.Context, _ domain.FindRequest) ([]domain.AudioCandidate, error) {
	if s.Stall {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	return s.Found, s.FindErr
}

func (s *AnsweringSource) Fetch(context.Context, domain.AudioCandidate, string) (domain.FetchedAudio, error) {
	if s.FetchErr != nil {
		return domain.FetchedAudio{}, s.FetchErr
	}
	return domain.FetchedAudio{}, errors.New("nothing to fetch")
}

type FreshAudioSource struct{}

func (FreshAudioSource) Name() domain.SourceName { return "new-audio" }

func (FreshAudioSource) Find(context.Context, domain.FindRequest) ([]domain.AudioCandidate, error) {
	return []domain.AudioCandidate{Candidate(
		"https://www.youtube.com/watch?v=freshAAAAAA",
		WithTitle("Blinding Lights"),
		WithChannel("The Weeknd - Topic"),
		WithCategories([]string{"Music"}),
	)}, nil
}

func (FreshAudioSource) Fetch(_ context.Context, _ domain.AudioCandidate, outDir string) (domain.FetchedAudio, error) {
	path := filepath.Join(outDir, "audio.mp3")
	return domain.FetchedAudio{Path: path}, writeAudio(path, []byte("new bytes"))
}

type BlockingSource struct {
	*FakeAudioSearcher
	Searching chan struct{}
	announce  sync.Once
}

func NewBlockingSource() *BlockingSource {
	return &BlockingSource{FakeAudioSearcher: &FakeAudioSearcher{}, Searching: make(chan struct{})}
}

func (s *BlockingSource) Find(ctx context.Context, _ domain.FindRequest) ([]domain.AudioCandidate, error) {
	s.announce.Do(func() { close(s.Searching) })
	<-ctx.Done()
	return nil, errors.New("upstream closed")
}

type FakeAudioSearcher struct {
	Results      []domain.AudioCandidate
	SearchErr    error
	DownloadPath string
	DownloadErr  error
	Searched     bool
	DownloadURLs []string
	Requests     []domain.FindRequest
	mu           sync.Mutex
}

func (s *FakeAudioSearcher) Search(_ context.Context, _ string) ([]domain.AudioCandidate, error) {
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

func (s *FakeAudioSearcher) Name() domain.SourceName { return "fake" }

func (s *FakeAudioSearcher) Find(ctx context.Context, req domain.FindRequest) ([]domain.AudioCandidate, error) {
	s.mu.Lock()
	s.Requests = append(s.Requests, req)
	s.mu.Unlock()
	return s.Search(ctx, "")
}

func (s *FakeAudioSearcher) Fetch(ctx context.Context, c domain.AudioCandidate, outDir string) (domain.FetchedAudio, error) {
	path, err := s.Download(ctx, c.URL, outDir)
	return domain.FetchedAudio{Path: path}, err
}

type PerURLSource struct {
	Found   []domain.AudioCandidate
	Formats map[string]domain.SourceFormat
	Broken  map[string]bool
}

func (PerURLSource) Name() domain.SourceName { return "per-url" }

func (s PerURLSource) Find(context.Context, domain.FindRequest) ([]domain.AudioCandidate, error) {
	return s.Found, nil
}

func (s PerURLSource) Fetch(_ context.Context, candidate domain.AudioCandidate, outDir string) (domain.FetchedAudio, error) {
	if s.Broken[candidate.URL] {
		return domain.FetchedAudio{}, errors.New("fetch failed")
	}
	path := filepath.Join(outDir, "audio.mp3")
	return domain.FetchedAudio{Path: path, Format: s.Formats[candidate.URL]}, writeAudio(path, []byte("audio bytes"))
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
		Found: []domain.AudioCandidate{Candidate(
			"https://music.youtube.com/watch?v=artTrackAAA",
			WithTitle("Blinding Lights"),
			WithKind(domain.KindArtTrack),
		)},
		FetchErr: &domain.SourceUnavailableError{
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
