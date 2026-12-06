package server

import (
	"altune/api/app/internal/shutdown"
	"altune/api/platform/requestmetrics"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/httpserver"
	"altune/api/shared/telemetry"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
)

const maxBodyBytes = 1 << 20

type RouterSettings struct {
	WriteTimeout time.Duration
	CORSOrigins  []string
	Development  bool
	Latency      *requestmetrics.Registry
	CodeSpelling httpserver.CodeSpelling
}

func BuildRouter(s RouterSettings) *chi.Mux {
	r := BuildOpenRouter(s)
	r.Use(corsHandler(s))
	return r
}

func BuildOpenRouter(s RouterSettings) *chi.Mux {
	r := chi.NewRouter()

	r.Use(httpserver.CorrelationID)
	r.Use(httpserver.ObserveRequests(clock.Now,
		requestmetrics.Observer(s.Latency.Observe),
		httpserver.LogRequest,
	))
	r.Use(httpserver.WriteDeadline(clock.Now, s.WriteTimeout))
	r.Use(s.CodeSpelling.Middleware)
	r.Use(httpserver.Recoverer)
	r.Use(httpserver.MaxBodySize(maxBodyBytes))
	return r
}

const (
	lastEventIDHeader = "Last-Event-ID"
	retryAfterHeader  = "Retry-After"

	corsPreflightMaxAgeSeconds = 300
)

func corsHandler(s RouterSettings) func(http.Handler) http.Handler {
	headers := []string{
		"Accept", "Authorization", "Content-Type", httpserver.IdempotencyKeyHeader,
		httpserver.CorrelationIDHeader, lastEventIDHeader,
		telemetry.AppVersionHeader, telemetry.PlatformHeader,
	}
	if s.Development {
		headers = append(headers, "ngrok-skip-browser-warning")
	}
	return cors.Handler(cors.Options{
		AllowedOrigins: s.CORSOrigins,
		AllowedMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders: headers,
		ExposedHeaders: []string{"Content-Length", httpserver.CorrelationIDHeader, retryAfterHeader},
		MaxAge:         corsPreflightMaxAgeSeconds,
	})
}

func V1ResponseHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

type V1Routes struct {
	Bounded   func(chi.Router)
	LongLived func(chi.Router)
}

func MountV1(r chi.Router, requestTimeout time.Duration, v1 V1Routes) {
	r.Route("/v1", func(r chi.Router) {
		r.Use(V1ResponseHeaders)
		r.Group(func(r chi.Router) {
			r.Use(httpserver.RequestTimeout(requestTimeout), httpserver.ObserveRoutes(telemetry.RequestSpan(spanEveryRequest)))
			v1.Bounded(r)
		})
		r.Group(v1.LongLived)
	})
}

func spanEveryRequest(*http.Request) bool { return false }

const (
	readHeaderTimeout = 10 * time.Second
	readTimeout       = 30 * time.Second
	idleTimeout       = 120 * time.Second
)

func NewHTTPServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		IdleTimeout:       idleTimeout,
	}
}

var errServerStopped = errors.New("http server goroutine ended before shutdown")

func Serve(ctx context.Context, httpServer *http.Server) error {
	errCh := make(chan error, 1)
	listenDone := background.Go(ctx, "app.server_panic", func() {
		slog.InfoContext(ctx, "server listening", "addr", httpServer.Addr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
	})

	select {
	case err := <-errCh:
		return err
	case <-listenDone:
		select {
		case err := <-errCh:
			return err
		default:
			return errServerStopped
		}
	case <-ctx.Done():
		slog.InfoContext(ctx, "shutting down")
	}

	drainCtx, endDrain := background.DetachCancelable(ctx)
	defer endDrain()
	shutdown.DrainServer(drainCtx, httpServer, shutdown.ServerDrainTimeout)
	return nil
}
