package handler

import (
	"altune/api/auth/internal/domain"
	"altune/api/auth/internal/service"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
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

type sessionCookies struct {
	inactivity time.Duration
}

func (c sessionCookies) refreshCookie(token string) *http.Cookie {
	return &http.Cookie{
		Name: refreshCookieName, Value: token, Path: refreshCookiePath,
		MaxAge:   int(c.inactivity / time.Second),
		HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode,
	}
}

func clearedRefreshCookie() *http.Cookie {
	return &http.Cookie{
		Name: refreshCookieName, Path: refreshCookiePath, MaxAge: -1,
		HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode,
	}
}

func (c sessionCookies) writeGrant(w http.ResponseWriter, r *http.Request, grant service.TokenGrant) {
	body := toTokenBody(grant)
	if wantsCookie(r) {
		w.Header().Add("Vary", SessionModeHeader)
		http.SetCookie(w, c.refreshCookie(body.RefreshToken))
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
	if err := requireOwnOrigin(r); err != nil {
		return "", err
	}
	return cookie.Value, nil
}

func clearRefreshCookieFor(w http.ResponseWriter, r *http.Request, scope service.LogoutScope) error {
	if !wantsCookie(r) {
		return nil
	}
	if err := requireOwnOrigin(r); err != nil {
		return err
	}
	if scope != service.ScopeOthers {
		http.SetCookie(w, clearedRefreshCookie())
	}
	return nil
}

func requireOwnOrigin(r *http.Request) error {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return nil
	}
	parsed, err := url.Parse(origin)
	if err != nil || parsed.Host == "" || !strings.EqualFold(parsed.Host, r.Host) {
		return domain.Reject(domain.KindValidation, "The request comes from another origin")
	}
	return nil
}
