package commands

import (
	"altune/api/cmd/api/commands/journey"
	"altune/api/search"
	"altune/api/shared/config"
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"
)

var errRefitUnavailable = errors.New("search-refit: this build has no database or model registry to refit against")

type SearchRefitRequest struct {
	Timeout time.Duration
}

func RunSearchRefit(cfg *config.Config, req SearchRefitRequest) error {
	return runSearchModuleTask(cfg, searchModuleTask{
		name: "search-refit", timeout: req.Timeout, unavailable: errRefitUnavailable,
		has: (*search.Module).HasModelRefit, run: (*search.Module).RefitModels,
	})
}

type searchModuleTask struct {
	name        string
	timeout     time.Duration
	unavailable error
	has         func(*search.Module) bool
	run         func(*search.Module, context.Context) error
}

func runSearchModuleTask(cfg *config.Config, task searchModuleTask) error {
	if task.timeout <= 0 {
		return fmt.Errorf("%s: -timeout must be positive", task.name)
	}
	ctx, cancel := context.WithTimeout(context.Background(), task.timeout)
	defer cancel()
	pool, err := openPool(ctx, cfg)
	if err != nil {
		return fmt.Errorf("%s: %w", task.name, err)
	}
	defer pool.Close()
	module, _, err := journey.EvalModuleWrapped(ctx, cfg, pool, func(next http.RoundTripper) http.RoundTripper { return next })
	if err != nil {
		return fmt.Errorf("%s: %w", task.name, err)
	}
	if !task.has(module) {
		return task.unavailable
	}
	if err := task.run(module, ctx); err != nil {
		return fmt.Errorf("%s: %w", task.name, err)
	}
	return nil
}
