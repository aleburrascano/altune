package commands

import (
	"altune/api/cmd/api/commands/discographyreplay"
	"altune/api/cmd/api/commands/searchreplay"
	"altune/api/platform/outbound"
	"altune/api/search"
	"altune/api/shared/config"
	"fmt"
	"io"
	"time"
)

const nameLookupTimeout = 15 * time.Second

func RunDiscographyReplayCapture(cfg *config.Config, in io.Reader, out, report io.Writer) error {
	ctx := replayContext()
	pool, err := openPool(ctx, cfg)
	if err != nil {
		return fmt.Errorf("discography-replay capture: %w", err)
	}
	defer pool.Close()

	session, err := openReplaySession(ctx, cfg, pool)
	if err != nil {
		return fmt.Errorf("discography-replay capture: %w", err)
	}
	client, err := outbound.NewClient("discography-replay", outbound.Policy{Timeout: nameLookupTimeout, Retry: outbound.RetryByTransport, Breaker: outbound.BreakerNone}, session.transport)
	if err != nil {
		return fmt.Errorf("discography-replay capture: %w", err)
	}
	deps := discographyreplay.Deps{
		Lister:   session.module,
		Names:    discographyreplay.NewDeezerNames(client, discographyreplay.DeezerBaseURL),
		Searcher: session.module.RankingOnlySearch(),
		Pacing:   session.pacing,
		Facts:    searchreplay.NewFactCache(session.module.FactFetcher(), session.pacing),
	}
	n, err := discographyreplay.Capture(ctx, deps, in, out, report)
	_, _ = fmt.Fprintf(report, "discography-replay: captured %d artist pages\n", n)
	if err != nil {
		return fmt.Errorf("discography-replay capture: %w", err)
	}
	return nil
}

func RunDiscographyReplayScore(in io.Reader, out io.Writer) error {
	model, err := search.EmbeddedMatcher()
	if err != nil {
		return fmt.Errorf("discography-replay score: %w", err)
	}
	result, err := discographyreplay.Score(in, model)
	if err != nil {
		return fmt.Errorf("discography-replay score: %w", err)
	}
	if err := discographyreplay.Report(out, result); err != nil {
		return fmt.Errorf("discography-replay score: %w", err)
	}
	return nil
}
