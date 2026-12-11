package handler

import (
	"altune/api/library/internal/domain"
	"altune/api/library/internal/service"
	"altune/api/shared/apierror"
	"altune/api/shared/apispec"
	"altune/api/shared/clock"
	"altune/api/shared/httpserver"
	"altune/api/shared/logging"
	"altune/api/shared/requestuser"
	"altune/api/shared/telemetry"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

const maxAudioURLBatch = 200

type AudioURLHandler struct {
	svc             *service.AudioLinkService
	prefetchEnabled bool
	now             clock.Func
	limiter         rateLimitMiddleware
}

type AudioURLSettings struct {
	PrefetchDisabled bool
}

func NewAudioURLHandler(svc *service.AudioLinkService, now clock.Func, settings AudioURLSettings) (*AudioURLHandler, error) {
	if now == nil {
		return nil, fmt.Errorf("NewAudioURLHandler: %w", domain.ErrHandlerClockRequired)
	}
	h := &AudioURLHandler{svc: svc, prefetchEnabled: !settings.PrefetchDisabled, now: now}
	h.limiter = newAudioRateLimiter(audioURLRateLimit, h.now)
	return h, nil
}

func MustNewAudioURLHandler(svc *service.AudioLinkService, now clock.Func, settings AudioURLSettings) *AudioURLHandler {
	h, err := NewAudioURLHandler(svc, now, settings)
	if err != nil {
		panic(err)
	}
	return h
}

func (h *AudioURLHandler) HandleResolve(w http.ResponseWriter, r *http.Request) {
	start := h.now()
	userId := requestuser.UserID(r)

	var body resolveAudioURLsRequest
	if !httpserver.DecodeJSON(w, r, &body) {
		return
	}
	if len(body.TrackIDs) > maxAudioURLBatch {
		HandleError(w, r, domain.ErrBatchTooLarge)
		return
	}

	ids := make([]domain.TrackId, 0, len(body.TrackIDs))
	for _, raw := range body.TrackIDs {
		id, err := domain.ParseTrackId(string(raw))
		if err != nil {
			HandleError(w, r, domain.ErrInvalidTrackID)
			return
		}
		ids = append(ids, id)
	}

	resolved, err := h.svc.Resolve(r.Context(), userId, ids)
	if err != nil {
		HandleError(w, r, err)
		return
	}

	urls := make([]audioURLDTO, 0, len(resolved))
	for _, ru := range resolved {
		urls = append(urls, audioURLDTO{
			TrackID:   ru.TrackID.UUID(),
			URL:       ru.URL,
			Version:   ru.Version,
			ExpiresAt: ru.ExpiresAt.Format(time.RFC3339),
		})
	}
	client := telemetry.ClientOf(r)
	slog.InfoContext(r.Context(), "audio_urls.handled",
		"requested", len(ids),
		"resolved", len(urls),
		"platform", client.Platform,
		"app_version", client.AppVersion,
		logging.KeyDurationMS, h.now().Sub(start).Milliseconds(),
	)
	w.Header().Set("Cache-Control", httpserver.CacheControlPrivateNoStore)
	httpserver.WriteJSON(w, http.StatusOK, resolveAudioURLsResponse{URLs: urls, PrefetchEnabled: h.prefetchEnabled})
}

func (h *AudioURLHandler) Routes(r chi.Router) {
	apispec.Post(r.With(h.limiter), "/audio-urls", h.HandleResolve, apispec.Body[resolveAudioURLsRequest](),
		asUser(), apispec.Rate(rateAudioURLs), apispec.Write(apispec.WriteNoop),
		apispec.Returns[resolveAudioURLsResponse](http.StatusOK),
		bodyErrors(apierror.CodeCatalogAudioRateLimited, apierror.CodeCatalogBatchTooLarge, apierror.CodeCatalogInvalidTrackID))
}
