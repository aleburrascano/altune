package overseer

import (
	"altune/go-api/internal/overseer/internal/adapters/env"
	"altune/go-api/internal/overseer/internal/adapters/goapi"
	"altune/go-api/internal/overseer/internal/adapters/handler"
	"altune/go-api/internal/overseer/internal/adapters/history"
	"altune/go-api/internal/overseer/internal/adapters/supabase"
	"altune/go-api/internal/overseer/internal/adapters/webui"
	"altune/go-api/internal/overseer/internal/domain"
	"altune/go-api/internal/overseer/internal/service"
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/logging"
	"context"
	"embed"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

const (
	streamInterval    = 2 * time.Second
	readHeaderTimeout = 10 * time.Second
)

type Config = env.Config

func LoadConfig(getenv func(string) string) (*Config, error) {
	cfg, err := env.Load(getenv)
	if err != nil {
		return nil, fmt.Errorf("overseer config: %w", err)
	}
	return cfg, nil
}

type Deps struct {
	Config    *Config
	Getenv    func(string) string
	Now       clock.Func
	NewTicker clock.TickerFunc
	NewTimer  clock.TimerFunc
}

type Overseer struct {
	collector *service.Collector
	server    *httpServer
}

func New(ctx context.Context, deps Deps) *Overseer {
	cfg := deps.Config
	credentials := goapi.SelectTokenSource(ctx, deps.Getenv, goapi.Clock{Now: deps.Now, NewTimer: deps.NewTimer})

	registry := domain.NewRegistry()
	for _, b := range env.Buckets(ctx, cfg, deps.Getenv, credentials.Source, env.Clock{Now: deps.Now, NewTicker: deps.NewTicker, NewTimer: deps.NewTimer}) {
		registry.Register(b)
	}

	static, err := webui.FS()
	if err != nil {
		slog.ErrorContext(ctx, "overseer: embedded SPA unavailable", logging.KeyError, err)
		static = embed.FS{}
	}
	store := history.Open(ctx, cfg.HistoryPath, deps.Now, deps.NewTicker, history.Settings{SchemaTimeout: cfg.HistorySchemaTimeout})

	server := &httpServer{cfg: cfg}
	collector := service.NewCollector(service.CollectorDeps{
		Registry:       registry,
		History:        store,
		Server:         server,
		BucketTimeout:  cfg.BucketTimeout,
		TickInterval:   cfg.TickInterval,
		ShutdownBudget: cfg.ShutdownBudget,
		Now:            deps.Now,
		NewTicker:      deps.NewTicker,
	})
	server.srv = &http.Server{
		Addr: fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Handler: handler.New(handler.Deps{
			Registry:         registry,
			Verifier:         supabase.New(cfg.JWKSURL(), cfg.IssuerURL(), cfg.SupabaseJWTSecret, nil, deps.Now),
			OwnerUserID:      cfg.OwnerUserID,
			Static:           static,
			ClientConfig:     handler.ClientConfig{SupabaseURL: cfg.SupabaseURL, SupabaseAnonKey: cfg.SupabaseAnonKey},
			StreamInterval:   streamInterval,
			CollectStatus:    collector.Status,
			CredentialHealth: credentials.Health,
			History:          store,
			Now:              deps.Now,
			NewTicker:        deps.NewTicker,
		}).Router(),
		ReadHeaderTimeout: readHeaderTimeout,
	}
	return &Overseer{collector: collector, server: server}
}

func (o *Overseer) Run(ctx context.Context) error {
	slog.InfoContext(ctx, "overseer listening", "addr", o.server.srv.Addr, "config", o.server.cfg)
	if err := o.collector.Run(ctx); err != nil {
		return fmt.Errorf("overseer run: %w", err)
	}
	return nil
}

type httpServer struct {
	srv *http.Server
	cfg *Config
}

func (s *httpServer) Serve() error {
	if err := s.srv.ListenAndServe(); err != nil {
		return fmt.Errorf("overseer serve: %w", err)
	}
	return nil
}

func (s *httpServer) Shutdown(ctx context.Context) error {
	if err := s.srv.Shutdown(ctx); err != nil {
		return fmt.Errorf("overseer shutdown: %w", err)
	}
	return nil
}
