package commands

import (
	"altune/go-api/cmd/api/commands/stagingsweep"
	"altune/go-api/internal/app"
	"altune/go-api/internal/library"
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/config"
	"altune/go-api/internal/shared/telemetry"
	"context"
	"fmt"
	"log/slog"
)

func RunSweepStagingAudio(cfg *config.Config, mode RunMode) error {
	return runSweepStagingAudio(cfg, mode)
}

func runSweepStagingAudio(cfg *config.Config, mode RunMode) error {
	ctx := context.Background()

	pool, err := openPool(ctx, cfg)
	if err != nil {
		return err
	}
	defer pool.Close()

	return sweepAudioStore(ctx, cfg, library.NewPostgresTrackRepository(pool, library.NewDBCallMetrics(telemetry.NewRegistry())), mode)
}

func sweepAudioStore(ctx context.Context, cfg *config.Config, refs library.AudioRefPrefixLister, mode RunMode) error {
	backend, err := library.NewAudioStore(app.AudioStoreSettings(cfg), slog.Default(), library.NewFSCallMetrics(telemetry.NewRegistry()))
	if err != nil {
		return fmt.Errorf("call failed: %w", err)
	}

	tally, err := sweepOrPreview(ctx, backend, backend.Ages, refs, mode)
	if err != nil {
		return err
	}
	return reportSweep(ctx, tally.Deleted, tally.KeptReferenced, tally.KeptFresh, tally.Failed, mode)
}

func sweepOrPreview(ctx context.Context, store library.AudioStore, ages library.AudioAgeLister, refs library.AudioRefPrefixLister, mode RunMode) (stagingsweep.Tally, error) {
	run := func() (stagingsweep.Tally, error) { return stagingsweep.Preview(ctx, ages, refs, clock.Now()) }
	if mode == Apply {
		run = func() (stagingsweep.Tally, error) { return stagingsweep.Sweep(ctx, store, ages, refs, clock.Now()) }
	}
	tally, err := run()
	if err != nil {
		return tally, fmt.Errorf("preview: %w", err)
	}
	return tally, nil
}

func reportSweep(ctx context.Context, deleted, keptReferenced, keptFresh, failed int, mode RunMode) error {
	printSummary("Sweep staging audio complete:")
	fmt.Printf("  Deleted:         %d\n", deleted)
	fmt.Printf("  Kept (in use):   %d\n", keptReferenced)
	fmt.Printf("  Kept (< 1h old): %d\n", keptFresh)
	fmt.Printf("  Failed:          %d\n", failed)
	if mode != Apply {
		printDryRunHint()
	}
	fmt.Println()

	slog.InfoContext(ctx, "sweep_staging_audio_completed",
		"deleted", deleted, "kept_referenced", keptReferenced, "kept_fresh", keptFresh, "failed", failed)
	if failed > 0 {
		return fmt.Errorf("sweep-staging-audio: %d delete(s) failed", failed)
	}
	return nil
}
