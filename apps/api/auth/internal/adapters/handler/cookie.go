package handler

import (
	"altune/api/auth/internal/domain"
	"altune/api/auth/internal/service"
	"errors"
	"fmt"
	"net/http"
	"time"
)

const (
	SessionModeHeader = "X-Session-Mode"
	sessionModeCookie = "cookie"

	refreshCookieName = "__Secure-refresh"
	refreshCookiePath = "/auth/v1"
)

func wantsCookie(r *http.Request) bool {
	return r.Header.Get(SessionModeHeader) == sessionModeCookie
}

func (h *Handler) refreshCookie(token string) *http.Cookie {
	return &http.Cookie{
		Name: refreshCookieName, Value: token, Path: refreshCookiePath,
		MaxAge:   int(h.svc.Settings.SessionInactivity / time.Second),
		HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode,
	}
}

func clearedRefreshCookie() *http.Cookie {
	return &http.Cookie{
		Name: refreshCookieName, Path: refreshCookiePath, MaxAge: -1,
		HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode,
	}
}

func (h *Handler) writeGrant(w http.ResponseWriter, r *http.Request, grant service.TokenGrant) {
	body := toTokenBody(grant)
	w.Header().Add("Vary", SessionModeHeader)
	if wantsCookie(r) {
		http.SetCookie(w, h.refreshCookie(body.RefreshToken))
		body.RefreshToken = ""
	}
	writeJSON(w, http.StatusOK, body)
}

func refreshTokenOf(r *http.Request, fromBody string) (string, error) {
	if fromBody != "" {
		return fromBody, nil
	}
	cookie, err := r.Cookie(refreshCookieName)
	if errors.Is(err, http.ErrNoCookie) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read the refresh cookie: %w", err)
	}
	if !wantsCookie(r) {
		return "", domain.Reject(domain.KindValidation, "A refresh that relies on a cookie needs the "+SessionModeHeader+" header")
	}
	return cookie.Value, nil
}
