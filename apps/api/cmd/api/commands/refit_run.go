package commands

import (
	"altune/api/cmd/api/commands/journey"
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
	if req.Timeout <= 0 {
		return errors.New("search-refit: -timeout must be positive")
	}
	ctx, cancel := context.WithTimeout(context.Background(), req.Timeout)
	defer cancel()
	pool, err := openPool(ctx, cfg)
	if err != nil {
		return fmt.Errorf("search-refit: %w", err)
	}
	defer pool.Close()
	module, _, err := journey.EvalModuleWrapped(ctx, cfg, pool, func(next http.RoundTripper) http.RoundTripper { return next })
	if err != nil {
		return fmt.Errorf("search-refit: %w", err)
	}
	if !module.HasModelRefit() {
		return errRefitUnavailable
	}
	if err := module.RefitModels(ctx); err != nil {
		return fmt.Errorf("search-refit: %w", err)
	}
	return nil
}
