package commands

import (
	"altune/api/search"
	"altune/api/shared/config"
	"errors"
	"time"
)

var errCatalogLoadUnavailable = errors.New("search-catalog-load: this build has no database to load the catalog mirror into")

type SearchCatalogLoadRequest struct {
	Timeout time.Duration
}

func RunSearchCatalogLoad(cfg *config.Config, req SearchCatalogLoadRequest) error {
	return runSearchModuleTask(cfg, searchModuleTask{
		name: "search-catalog-load", timeout: req.Timeout, unavailable: errCatalogLoadUnavailable,
		has: (*search.Module).HasCatalogLoad, run: (*search.Module).LoadCatalog,
	})
}
