package overseer

import (
	"altune/api/overseer/internal/adapters/env"
	"altune/api/overseer/internal/adapters/goapi"
	"altune/api/overseer/internal/adapters/handler"
	"altune/api/overseer/internal/adapters/history"
	"altune/api/overseer/internal/adapters/tokenverify"
	"altune/api/overseer/internal/adapters/webui"
	"altune/api/overseer/internal/domain"
	"altune/api/overseer/internal/service"
	"altune/api/shared/clock"
	"altune/api/shared/logging"
	"context"
	"embed"
	"errors"
	"fmt"
	"log/slog"
	"net"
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
	Listener  net.Listener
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

	server := &httpServer{cfg: cfg, serve: serveOn(deps.Listener)}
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
			Verifier:         tokenverify.New(cfg.JWKSURL(), cfg.IssuerURL(), nil, deps.Now),
			OwnerUserID:      cfg.OwnerUserID,
			Static:           static,
			ClientConfig:     handler.ClientConfig{AuthURL: cfg.AuthURL},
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
	srv   *http.Server
	cfg   *Config
	serve func(*http.Server) error
}

func (s *httpServer) Serve() error {
	if err := s.serve(s.srv); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func serveOn(ln net.Listener) func(*http.Server) error {
	if ln == nil {
		return func(srv *http.Server) error { return wrapServe(srv.ListenAndServe()) }
	}
	return func(srv *http.Server) error { return wrapServe(srv.Serve(ln)) }
}

func wrapServe(err error) error {
	if err != nil {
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
