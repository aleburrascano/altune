package main

import (
	"altune/go-api/internal/overseer"
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/logging"
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	cfg, err := overseer.LoadConfig(os.Getenv)
	if err != nil {
		fmt.Fprintf(os.Stderr, "config error: %v\n", err)
		os.Exit(1)
	}
	setupLogging(cfg)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err = start(ctx, overseer.New(ctx, overseer.Deps{
		Config:    cfg,
		Getenv:    os.Getenv,
		Now:       clock.Now,
		NewTicker: clock.NewTicker,
		NewTimer:  clock.NewTimer,
	}))
	stop()
	if err != nil {
		slog.ErrorContext(ctx, "overseer exited with error", logging.KeyError, err)
		os.Exit(1)
	}
}

func setupLogging(cfg *overseer.Config) {
	if cfg.IsDevelopment() {
		logging.SetupDevelopment(cfg.LogLevel)
		return
	}
	logging.Setup(cfg.LogLevel)
}

func start(ctx context.Context, app *overseer.Overseer) error {
	if err := app.Run(ctx); err != nil {
		return fmt.Errorf("overseer: %w", err)
	}
	return nil
}
