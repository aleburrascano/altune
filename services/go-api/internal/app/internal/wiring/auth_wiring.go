package wiring

import (
	"altune/go-api/internal/app/internal/server"
	"altune/go-api/internal/auth"
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/database"
	"altune/go-api/internal/shared/ids"
	"context"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
)

const (
	authMountPath    = "/auth/v1"
	authPoolMaxConns = 5
)

func (a *Module) withAuth(ctx context.Context, api http.Handler, transport http.RoundTripper) (http.Handler, error) {
	if !a.cfg.Auth.Enabled {
		return api, nil
	}
	pool, err := database.NewPool(ctx, a.cfg.Auth.DatabaseURL, authPoolMaxConns)
	if err != nil {
		return nil, fmt.Errorf("auth database: %w", err)
	}
	routes, err := auth.New(auth.Deps{
		Pool: pool, Transport: transport, IDs: ids.Real, Now: clock.Now, Settings: AuthSettings(a.cfg),
	})
	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("auth: %w", err)
	}
	a.authPool = pool
	surface := server.BuildOpenRouter(server.RouterSettings{WriteTimeout: apiRequestTimeout, Latency: a.latency})
	surface.Mount("/", routes)
	root := chi.NewRouter()
	root.Mount(authMountPath, surface)
	root.Mount("/", api)
	return root, nil
}

func (a *Module) closeAuthPool() {
	if a.authPool != nil {
		a.authPool.Close()
	}
}
