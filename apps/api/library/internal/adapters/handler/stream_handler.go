package handler

import (
	"altune/api/library/internal/domain"
	"altune/api/library/internal/ports"
	"altune/api/library/internal/service"
	"altune/api/shared/apispec"
	"altune/api/shared/clock"
	"altune/api/shared/httpserver"
	"altune/api/shared/logging"
	"altune/api/shared/requestuser"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

const audioWriteIdleTimeout = 30 * time.Second

type StreamHandler struct {
	svc              *service.StreamTrackService
	writeIdleTimeout time.Duration
	now              clock.Func
	limiter          rateLimitMiddleware
}

type StreamSettings struct {
	WriteIdleTimeout time.Duration
}

func NewStreamHandler(svc *service.StreamTrackService, now clock.Func, settings StreamSettings) (*StreamHandler, error) {
	if now == nil {
		return nil, fmt.Errorf("NewStreamHandler: %w", domain.ErrHandlerClockRequired)
	}
	h := &StreamHandler{svc: svc, writeIdleTimeout: audioWriteIdleTimeout, now: now}
	if settings.WriteIdleTimeout > 0 {
		h.writeIdleTimeout = settings.WriteIdleTimeout
	}
	h.limiter = newAudioRateLimiter(streamRateLimit, h.now)
	return h, nil
}

func MustNewStreamHandler(svc *service.StreamTrackService, now clock.Func, settings StreamSettings) *StreamHandler {
	h, err := NewStreamHandler(svc, now, settings)
	if err != nil {
		panic(err)
	}
	return h
}

func (h *StreamHandler) HandleStreamAudio(w http.ResponseWriter, r *http.Request) {
	start := h.now()
	w = httpserver.ExtendWriteDeadlineOnWrite(h.now, w, h.writeIdleTimeout)
	userId := requestuser.UserID(r)

	trackId, ok := httpserver.PathID(w, r, "trackId", domain.ParseTrackId, "invalid track ID")
	if !ok {
		return
	}

	out, err := h.svc.Execute(r.Context(), userId, trackId)
	if err != nil {
		HandleError(w, r, err)
		return
	}
	defer func() { _ = out.Reader.Close() }()

	slog.InfoContext(r.Context(), "stream.serving",
		logging.KeyTrackID, trackId.String(),
		"size_bytes", out.Size,
		"setup_ms", h.now().Sub(start).Milliseconds(),
	)

	setAudioBodyHeaders(w, *out.Track.AudioRef())
	body := &countedAudioBody{stream: out.Reader}
	http.ServeContent(w, r, "", time.Time{}, body)

	logStreamOutcome(r.Context(), trackId, body, h.now().Sub(start))
}

func setAudioBodyHeaders(w http.ResponseWriter, audioRef string) {
	w.Header().Set("Content-Type", ports.AudioContentType(audioRef))
	w.Header().Set("Cache-Control", "private")
}

func logStreamOutcome(ctx context.Context, trackId domain.TrackId, body *countedAudioBody, elapsed time.Duration) {
	outcome := streamOutcome(ctx, body.readErr)
	attrs := []any{
		logging.KeyTrackID, trackId.String(),
		"outcome", outcome,
		logging.KeyBytes, body.read,
		"total_ms", elapsed.Milliseconds(),
	}
	if outcome != streamOutcomeError {
		slog.InfoContext(ctx, "stream.served", attrs...)
		return
	}
	slog.WarnContext(ctx, "stream.served", append(attrs, logging.KeyError, body.readErr)...)
}

const (
	streamOutcomeOK      = "ok"
	streamOutcomeAborted = "aborted"
	streamOutcomeError   = "error"
)

func streamOutcome(ctx context.Context, readErr error) string {
	switch {
	case ctx.Err() != nil:
		return streamOutcomeAborted
	case readErr != nil:
		return streamOutcomeError
	default:
		return streamOutcomeOK
	}
}

type countedAudioBody struct {
	stream  ports.AudioStream
	read    int64
	readErr error
	failed  bool
}

func (b *countedAudioBody) Read(p []byte) (int, error) {
	n, err := b.stream.Read(p)
	b.read += int64(n)
	if err != nil && !errors.Is(err, io.EOF) && !b.failed {
		b.failed = true
		b.readErr = err
	}
	return n, err
}

func (b *countedAudioBody) Seek(offset int64, whence int) (int64, error) {
	pos, err := b.stream.Seek(offset, whence)
	if err != nil {
		return pos, fmt.Errorf("seek audio stream: %w", err)
	}
	return pos, nil
}

func (h *StreamHandler) HandleRecover(w http.ResponseWriter, r *http.Request) {
	userId := requestuser.UserID(r)

	trackId, ok := httpserver.PathID(w, r, "trackId", domain.ParseTrackId, "invalid track ID")
	if !ok {
		return
	}

	if err := h.svc.RecoverIfMissing(r.Context(), userId, trackId); err != nil {
		HandleError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusAccepted)
}

func (h *StreamHandler) Routes(r chi.Router) {
	h.StreamRoute(r)
	h.RecoverRoute(r)
}

func (h *StreamHandler) StreamRoute(r chi.Router) {
	apispec.Stream(r.With(h.limiter), "/tracks/{trackId}/audio", h.HandleStreamAudio, audioMedia,
		asUser(), apispec.Rate(rateAudioStream), apispec.Status(http.StatusPartialContent), audioErrors())
}

func (h *StreamHandler) RecoverRoute(r chi.Router) {
	apispec.Post(r.With(h.limiter), "/tracks/{trackId}/audio/recover", h.HandleRecover,
		asUser(), apispec.Rate(rateAudioStream), natural(), apispec.NoBody(), apispec.Status(http.StatusAccepted), audioErrors())
}
