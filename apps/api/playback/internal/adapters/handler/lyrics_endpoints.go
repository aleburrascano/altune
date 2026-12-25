package handler

import (
	"altune/api/playback/internal/core"
	"altune/api/playback/internal/ports"
	"altune/api/playback/internal/shell"
	"altune/api/shared/apierror"
	"altune/api/shared/apispec"
	"altune/api/shared/clock"
	"altune/api/shared/httpserver"
	"altune/api/shared/requestuser"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
)

const (
	rateLyrics    = "lyrics"
	rateOldLyrics = "content"
	lyricsKind    = "track"
	lyricsPerUser = 180
)

func lyricsLimit() httpserver.RateLimit {
	return httpserver.RateLimit{Every: time.Minute / lyricsPerUser, Burst: lyricsPerUser}
}

type LyricsHandler struct {
	reader     *shell.LyricsReader
	limiter    func(http.Handler) http.Handler
	oldLimiter func(http.Handler) http.Handler
}

type LyricsHandlerDeps struct {
	Reader  *shell.LyricsReader
	Clock   clock.Func
	Metrics ports.LyricsMetrics
}

func NewLyricsHandler(d LyricsHandlerDeps) (*LyricsHandler, error) {
	switch {
	case d.Reader == nil:
		return nil, fmt.Errorf("NewLyricsHandler: the lyrics reader: %w", core.ErrCollaboratorRequired)
	case d.Clock == nil:
		return nil, fmt.Errorf("NewLyricsHandler: the clock: %w", core.ErrCollaboratorRequired)
	case d.Metrics == nil:
		return nil, fmt.Errorf("NewLyricsHandler: the lyrics metrics: %w", core.ErrCollaboratorRequired)
	}
	return &LyricsHandler{
		reader:     d.Reader,
		limiter:    requestuser.LimitPerUser(lyricsLimit(), d.Clock, errLyricsRateLimited, d.Metrics.LyricsRateLimited),
		oldLimiter: requestuser.LimitPerUser(lyricsLimit(), d.Clock, errOldLyricsRateLimited, d.Metrics.LyricsRateLimited),
	}, nil
}

func (h *LyricsHandler) mount(r chi.Router) {
	apispec.Get(r.With(h.limiter), "/lyrics", h.handleLyrics, apispec.Query[lyricsQuery](),
		apispec.Auth(apispec.AuthUser), apispec.Rate(rateLyrics),
		apispec.Returns[LyricsResponseDTO](http.StatusOK),
		apispec.Errors(apierror.CodeInternal, apierror.CodePlaybackLyricsRateLimited, apierror.CodePlaybackInvalidLyricsQuery))
}

func (h *LyricsHandler) mountOld(r chi.Router) {
	apispec.Get(r.With(h.oldLimiter), "/discovery/lyrics", h.handleOldLyrics, apispec.Query[lyricsQuery](),
		apispec.Auth(apispec.AuthUser), apispec.Rate(rateOldLyrics),
		apispec.Returns[LyricsResponseDTO](http.StatusOK),
		apispec.Errors(apierror.CodeInternal, apierror.CodeDiscoveryRateLimited,
			apierror.CodeDiscoveryInvalidKind, apierror.CodeDiscoveryInvalidParam, apierror.CodeEnrichmentUnavailable))
}

func (h *LyricsHandler) handleLyrics(w http.ResponseWriter, r *http.Request) {
	if strings.TrimSpace(httpserver.QueryString(r, "kind")) != lyricsKind {
		httpserver.HandleServiceError(w, r, errOnlyATrackHasLyrics)
		return
	}
	h.answer(w, r, apierror.CodePlaybackInvalidLyricsQuery)
}

func (h *LyricsHandler) handleOldLyrics(w http.ResponseWriter, r *http.Request) {
	h.answer(w, r, apierror.CodeDiscoveryInvalidParam)
}

func (h *LyricsHandler) answer(w http.ResponseWriter, r *http.Request, refusedAs apierror.Code) {
	q, err := core.NewLyricsQuery(httpserver.QueryString(r, "title"), httpserver.QueryString(r, "subtitle"))
	if err != nil {
		httpserver.HandleServiceError(w, r, mapLyricsQueryError(err, refusedAs))
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, lyricsResponseOf(h.reader.Read(r.Context(), q)))
}
