package wiring

import (
	"altune/api/app/internal/server"
	"altune/api/auth"
	"altune/api/platform/monitoring"
	"altune/api/shared/clock"
	"altune/api/shared/config"
	"altune/api/shared/database"
	"altune/api/shared/ids"
	"altune/api/shared/random"
	"altune/api/shared/telemetry"
	"context"
	"fmt"
	"net/http"

	platformauth "altune/api/platform/auth"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	authMountPath    = "/auth/v1"
	authPoolMaxConns = 5
)

type authWiring struct {
	infra
	probes   *monitoring.Probes
	authPool *pgxpool.Pool
}

func (a *authWiring) withAuth(ctx context.Context, api http.Handler, transport http.RoundTripper) (http.Handler, error) {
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
	surface := server.BuildOpenRouter(server.RouterSettings{WriteTimeout: apiRequestTimeout, RequestMetrics: a.requestMetrics})
	surface.Mount("/", routes)
	root := chi.NewRouter()
	root.Mount(authMountPath, surface)
	root.Mount("/", api)
	return root, nil
}

func (a *authWiring) closeAuthPool() {
	if a.authPool != nil {
		a.authPool.Close()
	}
}

func newAuthVerifier(ctx context.Context, cfg *config.Config, metrics *telemetry.Registry) (*platformauth.JWTVerifier, error) {
	r0, err := platformauth.New(ctx, platformauth.Deps{
		JWKSURL:  cfg.AuthJWKSURL,
		AuthURL:  cfg.AuthURL,
		Audience: cfg.AuthJWTAud,
		Now:      clock.Now,
		Jitter:   random.Real,
		Metrics:  platformauth.NewAuthMetrics(metrics),
		Revoker:  platformauth.NoopTokenRevoker(),
		Schedule: platformauth.DefaultJWKSSchedule(),
	})
	if err != nil {
		return r0, fmt.Errorf("call failed: %w", err)
	}
	return r0, nil
}

func (a *authWiring) connectAuth(ctx context.Context) (platformauth.TokenVerifier, error) {
	verifier, err := newAuthVerifier(ctx, a.cfg, a.metrics)
	if err != nil {
		return nil, fmt.Errorf("auth: %w", err)
	}
	a.probes.Auth = verifier.CheckHealth
	return verifier, nil
}
