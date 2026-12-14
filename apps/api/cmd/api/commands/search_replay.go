package commands

import (
	"altune/api/cmd/api/commands/searchreplay"
	"altune/api/search"
	"altune/api/shared/config"
	"fmt"
	"io"
	"os"
	"time"
)

const captureGap = 2 * time.Second

func RunSearchReplayCapture(cfg *config.Config, in io.Reader, out, report io.Writer) error {
	ctx := replayContext()
	pool, err := openPool(ctx, cfg)
	if err != nil {
		return fmt.Errorf("search-replay capture: %w", err)
	}
	defer pool.Close()

	session, err := openReplaySession(ctx, cfg, pool)
	if err != nil {
		return fmt.Errorf("search-replay capture: %w", err)
	}
	n, err := searchreplay.Capture(ctx, session.module.RankingOnlySearch(), session.pacing, in, out)
	_, _ = fmt.Fprintf(report, "search-replay: captured %d queries\n", n)
	if err != nil {
		return fmt.Errorf("search-replay capture: %w", err)
	}
	return nil
}

func RunSearchReplayFacts(cfg *config.Config, in io.Reader, out, report io.Writer) error {
	ctx := replayContext()
	pool, err := openPool(ctx, cfg)
	if err != nil {
		return fmt.Errorf("search-replay facts: %w", err)
	}
	defer pool.Close()

	session, err := openReplaySession(ctx, cfg, pool)
	if err != nil {
		return fmt.Errorf("search-replay facts: %w", err)
	}
	cache := searchreplay.NewFactCache(session.module.FactFetcher(), session.pacing)
	n, err := cache.FillCapture(ctx, in, out, report)
	_, _ = fmt.Fprintf(report, "search-replay: filled facts for %d queries, %d fetches failed\n", n, cache.Failed())
	if err != nil {
		return fmt.Errorf("search-replay facts: %w", err)
	}
	return nil
}

func RunSearchReplayScore(cfg *config.Config, in io.Reader, out io.Writer, recordingsPath string) error {
	model, err := search.EmbeddedMatcher()
	if err != nil {
		return fmt.Errorf("search-replay score: %w", err)
	}
	recordings, err := readRecordingsFile(recordingsPath)
	if err != nil {
		return fmt.Errorf("search-replay score: %w", err)
	}
	votes, err := search.EmbeddedVotes()
	if err != nil {
		return fmt.Errorf("search-replay score: %w", err)
	}
	asServed := search.RankOptions{Matcher: model, Votes: votes}
	served := searchreplay.Ranker{Name: "as served", Rank: func(perProvider [][]search.SearchResult, queryNorm string) []search.SearchResult {
		return search.RankAsServed(perProvider, queryNorm, asServed)
	}}
	providerOrder := searchreplay.Ranker{Name: "provider order", Rank: func(perProvider [][]search.SearchResult, _ string) []search.SearchResult {
		return search.RankByProviderOrder(perProvider, model)
	}}
	comparison, err := searchreplay.ScoreRecordsAgainst(in, served, []searchreplay.Ranker{providerOrder}, recordings)
	if err != nil {
		return fmt.Errorf("search-replay score: %w", err)
	}
	if err := searchreplay.Report(out, comparison); err != nil {
		return fmt.Errorf("search-replay score: %w", err)
	}
	return nil
}

func readRecordingsFile(path string) (search.RecordingIndex, error) {
	if path == "" {
		return search.RecordingIndex{}, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open the recordings file: %w", err)
	}
	defer func() { _ = f.Close() }()
	index, err := searchreplay.ReadRecordings(f)
	if err != nil {
		return nil, fmt.Errorf("read the recordings file: %w", err)
	}
	return index, nil
}
