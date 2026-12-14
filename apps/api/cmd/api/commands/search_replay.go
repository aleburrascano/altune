package commands

import (
	"altune/api/cmd/api/commands/journey"
	"altune/api/cmd/api/commands/searchreplay"
	"altune/api/search"
	"altune/api/shared/clock"
	"altune/api/shared/config"
	"context"
	"fmt"
	"io"
	"time"
)

const captureGap = 2 * time.Second

func RunSearchReplayCapture(cfg *config.Config, in io.Reader, out, report io.Writer) error {
	ctx := context.Background()
	pool, err := openPool(ctx, cfg)
	if err != nil {
		return fmt.Errorf("search-replay capture: %w", err)
	}
	defer pool.Close()

	searcher, err := journey.RankingOnlySearcher(ctx, cfg, pool)
	if err != nil {
		return fmt.Errorf("search-replay capture: %w", err)
	}
	n, err := searchreplay.Capture(ctx, searcher, searchreplay.Pacing{Gap: captureGap, Sleep: clock.Sleep}, in, out)
	_, _ = fmt.Fprintf(report, "search-replay: captured %d queries\n", n)
	if err != nil {
		return fmt.Errorf("search-replay capture: %w", err)
	}
	return nil
}

func RunSearchReplayFacts(cfg *config.Config, in io.Reader, out, report io.Writer) error {
	ctx := context.Background()
	pool, err := openPool(ctx, cfg)
	if err != nil {
		return fmt.Errorf("search-replay facts: %w", err)
	}
	defer pool.Close()

	module, err := journey.EvalModule(ctx, cfg, pool)
	if err != nil {
		return fmt.Errorf("search-replay facts: %w", err)
	}
	cache := searchreplay.NewFactCache(module.FactFetcher())
	n, err := cache.FillCapture(ctx, in, out, report)
	_, _ = fmt.Fprintf(report, "search-replay: filled facts for %d queries, %d fetches failed\n", n, cache.Failed())
	if err != nil {
		return fmt.Errorf("search-replay facts: %w", err)
	}
	return nil
}

func RunSearchReplayScore(cfg *config.Config, in io.Reader, out io.Writer) error {
	asServed := search.RankOptions{TailDemotion: cfg.TailDemotionEnabled}
	served := searchreplay.Ranker{Name: "as served", Rank: func(perProvider [][]search.SearchResult, queryNorm string) []search.SearchResult {
		return search.RankAsServed(perProvider, queryNorm, asServed)
	}}
	providerOrder := searchreplay.Ranker{Name: "provider order", Rank: func(perProvider [][]search.SearchResult, _ string) []search.SearchResult {
		return search.RankByProviderOrder(perProvider)
	}}
	comparison, err := searchreplay.ScoreRecords(in, served, []searchreplay.Ranker{providerOrder})
	if err != nil {
		return fmt.Errorf("search-replay score: %w", err)
	}
	if err := searchreplay.Report(out, comparison); err != nil {
		return fmt.Errorf("search-replay score: %w", err)
	}
	return nil
}
