package handler

import (
	"altune/api/playback/internal/ports"
	"altune/api/playback/internal/shell"
	"altune/api/shared/apierror"
	"altune/api/shared/apispec"
	"altune/api/shared/clock"
	"net/http"

	"github.com/go-chi/chi/v5"
)

const (
	rateLyrics    = "lyrics"
	rateOldLyrics = "content"
)

type LyricsHandler struct {
	reader *shell.LyricsReader
}

type LyricsHandlerDeps struct {
	Reader  *shell.LyricsReader
	Clock   clock.Func
	Metrics ports.LyricsMetrics
}

func NewLyricsHandler(d LyricsHandlerDeps) (*LyricsHandler, error) {
	return &LyricsHandler{reader: d.Reader}, nil
}

func (h *LyricsHandler) mount(r chi.Router) {
	apispec.Get(r, "/lyrics", h.handleLyrics, apispec.Query[lyricsQuery](),
		apispec.Auth(apispec.AuthUser), apispec.Rate(rateLyrics),
		apispec.Returns[LyricsResponseDTO](http.StatusOK),
		apispec.Errors(apierror.CodeInternal, apierror.CodePlaybackLyricsRateLimited, apierror.CodePlaybackInvalidLyricsQuery))
}

func (h *LyricsHandler) mountOld(r chi.Router) {
	apispec.Get(r, "/discovery/lyrics", h.handleOldLyrics, apispec.Query[lyricsQuery](),
		apispec.Auth(apispec.AuthUser), apispec.Rate(rateOldLyrics),
		apispec.Returns[LyricsResponseDTO](http.StatusOK),
		apispec.Errors(apierror.CodeInternal, apierror.CodeDiscoveryRateLimited,
			apierror.CodeDiscoveryInvalidKind, apierror.CodeDiscoveryInvalidParam, apierror.CodeEnrichmentUnavailable))
}

func (h *LyricsHandler) handleLyrics(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusNotImplemented)
}

func (h *LyricsHandler) handleOldLyrics(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusNotImplemented)
}
