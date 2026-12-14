package commands

import (
	"altune/api/cmd/api/commands/discographyreplay"
	"altune/api/cmd/api/commands/journey"
	"altune/api/cmd/api/commands/searchreplay"
	"altune/api/shared/clock"
	"altune/api/shared/config"
	"context"
	"fmt"
	"io"
)

func RunDiscographyReplayCapture(cfg *config.Config, in io.Reader, out, report io.Writer) error {
	ctx := context.Background()
	pool, err := openPool(ctx, cfg)
	if err != nil {
		return fmt.Errorf("discography-replay capture: %w", err)
	}
	defer pool.Close()

	module, err := journey.EvalModule(ctx, cfg, pool)
	if err != nil {
		return fmt.Errorf("discography-replay capture: %w", err)
	}
	n, err := discographyreplay.Capture(ctx, module, module.RankingOnlySearch(), searchreplay.Pacing{Gap: captureGap, Sleep: clock.Sleep}, in, out, report)
	_, _ = fmt.Fprintf(report, "discography-replay: captured %d artist pages\n", n)
	if err != nil {
		return fmt.Errorf("discography-replay capture: %w", err)
	}
	return nil
}

func RunDiscographyReplayScore(in io.Reader, out io.Writer) error {
	result, err := discographyreplay.Score(in)
	if err != nil {
		return fmt.Errorf("discography-replay score: %w", err)
	}
	if err := discographyreplay.Report(out, result); err != nil {
		return fmt.Errorf("discography-replay score: %w", err)
	}
	return nil
}
