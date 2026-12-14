package commands

import (
	"altune/api/cmd/api/commands/searchreplay"
	"altune/api/search"
	"altune/api/shared/config"
	"fmt"
	"io"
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

func RunSearchReplayScore(cfg *config.Config, in io.Reader, out io.Writer) error {
	model, err := search.EmbeddedMatcher()
	if err != nil {
		return fmt.Errorf("search-replay score: %w", err)
	}
	asServed := search.RankOptions{TailDemotion: cfg.TailDemotionEnabled, Matcher: model}
	served := searchreplay.Ranker{Name: "as served", Rank: func(perProvider [][]search.SearchResult, queryNorm string) []search.SearchResult {
		return search.RankAsServed(perProvider, queryNorm, asServed)
	}}
	providerOrder := searchreplay.Ranker{Name: "provider order", Rank: func(perProvider [][]search.SearchResult, _ string) []search.SearchResult {
		return search.RankByProviderOrder(perProvider, model)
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
