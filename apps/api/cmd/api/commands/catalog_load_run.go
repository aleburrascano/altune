package commands

import (
	"altune/api/cmd/api/commands/journey"
	"altune/api/shared/config"
	"context"
	"errors"
	"fmt"
	"time"
)

var errCatalogLoadUnavailable = errors.New("search-catalog-load: this build has no database to load the catalog mirror into")

type SearchCatalogLoadRequest struct {
	Timeout time.Duration
}

func RunSearchCatalogLoad(cfg *config.Config, req SearchCatalogLoadRequest) error {
	const name = "search-catalog-load"
	if req.Timeout <= 0 {
		return fmt.Errorf("%s: -timeout must be positive", name)
	}
	ctx, cancel := context.WithTimeout(context.Background(), req.Timeout)
	defer cancel()
	pool, err := openPool(ctx, cfg)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	defer pool.Close()
	module, err := journey.EvalModule(ctx, cfg, pool)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	if !module.HasCatalogLoad() {
		return errCatalogLoadUnavailable
	}
	if err := module.LoadCatalog(ctx); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}
