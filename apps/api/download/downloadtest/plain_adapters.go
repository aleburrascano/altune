package downloadtest

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/shell/pipeline"
	"context"
	"fmt"
)

type Finder interface {
	Find(ctx context.Context, req core.FindRequest) ([]core.AudioCandidate, error)
}

type OutageFinder interface {
	FindReportingOutage(ctx context.Context, req core.FindRequest) (pipeline.FindResult, error)
}

type Fetcher interface {
	Fetch(ctx context.Context, candidate core.AudioCandidate, outDir string) (core.FetchedAudio, error)
}

type PreviewingFetcher interface {
	Fetcher
	PreviewFetcherFor(candidate core.AudioCandidate) (ports.PreviewFetcher, bool)
}

type plainFinder struct{ finder Finder }

func PlainFinder(finder Finder) OutageFinder { return plainFinder{finder: finder} }

func (p plainFinder) FindReportingOutage(ctx context.Context, req core.FindRequest) (pipeline.FindResult, error) {
	candidates, err := p.finder.Find(ctx, req)
	if err != nil {
		return pipeline.FindResult{Candidates: candidates}, fmt.Errorf("find candidates: %w", err)
	}
	return pipeline.FindResult{Candidates: candidates}, nil
}

type plainFetcher struct{ fetcher Fetcher }

func PlainFetcher(fetcher Fetcher) PreviewingFetcher { return plainFetcher{fetcher: fetcher} }

func (p plainFetcher) Fetch(ctx context.Context, candidate core.AudioCandidate, outDir string) (core.FetchedAudio, error) {
	fetched, err := p.fetcher.Fetch(ctx, candidate, outDir)
	if err != nil {
		return fetched, fmt.Errorf("fetch the candidate: %w", err)
	}
	return fetched, nil
}

func (plainFetcher) PreviewFetcherFor(core.AudioCandidate) (ports.PreviewFetcher, bool) {
	return nil, false
}
