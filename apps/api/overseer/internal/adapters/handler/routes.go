package handler

import (
	"altune/api/overseer/internal/domain"
	"altune/api/overseer/internal/service"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"context"
	"encoding/json"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
)

type Registry interface {
	Buckets() []domain.Bucket
	Get(id domain.BucketID) (domain.Bucket, bool)
}

type ClientConfig struct {
	AuthURL string
}

type Deps struct {
	Registry         Registry
	Verifier         Verifier
	OwnerUserID      string
	Static           fs.FS
	ClientConfig     ClientConfig
	StreamInterval   time.Duration
	CollectStatus    func() domain.CollectStatus
	CredentialHealth func() (domain.CredentialHealth, bool)
	History          History
	Now              clock.Func
	NewTicker        clock.TickerFunc
}

type Handler struct {
	deps           Deps
	seriesEndpoint *seriesEndpoint
	sparkSource    *sparkSource
}

func New(deps Deps) *Handler {
	return &Handler{
		deps:           deps,
		seriesEndpoint: &seriesEndpoint{registry: deps.Registry, history: deps.History, now: deps.Now},
		sparkSource:    &sparkSource{cache: NewSparkCache(deps.Now), history: deps.History, now: deps.Now},
	}
}

func (h *Handler) Router() http.Handler {
	r := chi.NewRouter()
	r.Get("/health", h.handleHealth)
	r.Get("/config.json", h.handleConfig)
	r.Group(func(r chi.Router) {
		r.Use(OwnerOnly(h.deps.Verifier, h.deps.OwnerUserID))
		r.Get("/api/buckets", h.handleBuckets)
		r.Get("/api/buckets/{id}/series", h.seriesEndpoint.handleSeries)
		r.Get("/api/stream", h.handleStream)
		r.Get("/api/health", h.handleOwnerHealth)
	})
	r.Get("/*", h.handleStatic)
	return r
}

func (h *Handler) handleHealth(w http.ResponseWriter, _ *http.Request) {
	status := h.deps.CollectStatus()
	body := toHealthDTO(status)
	if !status.Healthy {
		body.Status = "collect_stalled"
		writeJSON(w, http.StatusServiceUnavailable, body)
		return
	}
	writeJSON(w, http.StatusOK, body)
}

func (h *Handler) handleConfig(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, toClientConfigDTO(h.deps.ClientConfig))
}

func (h *Handler) handleOwnerHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, toOwnerHealthDTO(h.deps.CollectStatus(), h.deps.CredentialHealth))
}

func (h *Handler) handleBuckets(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, bucketsDTO{Buckets: toSnapshotDTOs(h.snapshots(r.Context()))})
}

func (h *Handler) handleStream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming unsupported")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	ctx := r.Context()
	h.emitAll(ctx, w, flusher)

	ticks, stop := h.deps.NewTicker(h.deps.StreamInterval)
	defer stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticks:
			if !h.emitAll(ctx, w, flusher) {
				return
			}
		}
	}
}

func (h *Handler) emitAll(ctx context.Context, w http.ResponseWriter, flusher http.Flusher) bool {
	for _, snap := range toSnapshotDTOs(h.snapshots(ctx)) {
		payload, err := json.Marshal(snap)
		if err != nil {
			continue
		}
		if _, err := w.Write([]byte("data: ")); err != nil {
			return false
		}
		if _, err := w.Write(payload); err != nil {
			return false
		}
		if _, err := w.Write([]byte("\n\n")); err != nil {
			return false
		}
	}
	flusher.Flush()
	return true
}

func (h *Handler) snapshots(ctx context.Context) []domain.Snapshot {
	buckets := h.deps.Registry.Buckets()
	out := make([]domain.Snapshot, 0, len(buckets))
	for _, b := range buckets {
		snap := safeSnapshot(ctx, b)
		snap.Spark = h.sparkSource.spark(ctx, b, snap.ID)
		out = append(out, snap)
	}
	return out
}

func safeSnapshot(ctx context.Context, b domain.Bucket) domain.Snapshot {
	meta := b.Meta()
	var snap domain.Snapshot
	panicked := true
	_ = background.SafeRun(ctx, "overseer.shell.snapshot_panic", func() {
		snap = b.Snapshot()
		panicked = false
	}, "bucket", meta.ID)
	if !panicked {
		return snap
	}
	return domain.Snapshot{
		ID:       meta.ID,
		Title:    meta.Title,
		State:    domain.StateSourceDown,
		Reason:   domain.ReasonDown,
		Severity: domain.SeverityCritical,
		Headline: service.PanelUnavailable,
		Data:     service.UnavailableData{},
	}
}

func (h *Handler) handleStatic(w http.ResponseWriter, r *http.Request) {
	setSecurityHeaders(w)
	clean := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	if clean == "" || clean == "." {
		h.serveIndex(w)
		return
	}
	f, err := h.deps.Static.Open(clean)
	if err != nil {
		h.serveIndex(w)
		return
	}
	_ = f.Close()
	http.FileServerFS(h.deps.Static).ServeHTTP(w, r)
}

func (h *Handler) serveIndex(w http.ResponseWriter) {
	page, err := fs.ReadFile(h.deps.Static, "index.html")
	if err != nil {
		writeError(w, http.StatusNotFound, "404 page not found")
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(page)
}

func setSecurityHeaders(w http.ResponseWriter) {
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Content-Security-Policy", "frame-ancestors 'none'")
	w.Header().Set("X-Content-Type-Options", "nosniff")
}
