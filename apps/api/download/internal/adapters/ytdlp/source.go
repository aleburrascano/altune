package ytdlp

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"context"
)

const SourceName core.SourceName = "ytdlp"

var (
	_ ports.AudioSource    = (*Source)(nil)
	_ ports.PreviewFetcher = (*Source)(nil)
)

type Source struct {
	client *Client
}

func NewSource(client *Client) *Source {
	return &Source{client: client}
}

func (s *Source) Name() core.SourceName { return SourceName }

func (s *Source) Find(ctx context.Context, req core.FindRequest) ([]core.AudioCandidate, error) {
	candidates, err := s.client.SearchQueries(ctx, searchQueries(req))
	if err != nil {
		return nil, err
	}
	s.client.MarkUnplayable(ctx, candidates)
	return candidates, nil
}

func (s *Source) Fetch(ctx context.Context, candidate core.AudioCandidate, outDir string) (core.FetchedAudio, error) {
	return s.client.Download(ctx, candidate.URL, outDir)
}

func (s *Source) FetchPreview(ctx context.Context, candidate core.AudioCandidate, outDir string, seconds int) (string, error) {
	return s.client.DownloadPreview(ctx, candidate.URL, outDir, seconds)
}
