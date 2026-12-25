package deezer

import (
	"altune/api/platform/outbound"
	"altune/api/shared/clock"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	tokenFetchTimeout = 10 * time.Second
	tokenEarlyRenewal = time.Minute
	jwtParts          = 3
)

type anonymousTokens struct {
	client  *http.Client
	now     clock.Func
	authURL string

	mu      sync.Mutex
	token   string
	expires time.Time
}

func newAnonymousTokens(client *http.Client, now clock.Func) *anonymousTokens {
	return &anonymousTokens{client: client, now: now, authURL: authAnonymousURL}
}

func (t *anonymousTokens) get(ctx context.Context) (string, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.token != "" && (t.expires.IsZero() || t.now().Before(t.expires)) {
		return t.token, nil
	}
	ctx, cancel := context.WithTimeout(ctx, tokenFetchTimeout)
	defer cancel()
	token, err := t.fetch(ctx)
	if err != nil {
		return "", err
	}
	t.token, t.expires = token, renewalOf(token)
	return token, nil
}

func (t *anonymousTokens) invalidate(refused string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.token == refused {
		t.token, t.expires = "", time.Time{}
	}
}

func (t *anonymousTokens) fetch(ctx context.Context) (string, error) {
	status, body, err := outbound.GetBytesCapped(ctx, t.client, t.authURL, maxBodyBytes)
	if err != nil && status != 0 && status != http.StatusOK {
		return "", fmt.Errorf("deezer anonymous auth returned %d", status)
	}
	if err != nil {
		return "", fmt.Errorf("read deezer anonymous token: %w", err)
	}
	var out struct {
		JWT string `json:"jwt"`
	}
	if err := json.NewDecoder(bytes.NewReader(body)).Decode(&out); err != nil {
		return "", fmt.Errorf("decode deezer anonymous token: %w", err)
	}
	token := strings.TrimSpace(out.JWT)
	if token == "" {
		return "", errEmptyToken
	}
	return token, nil
}

func renewalOf(token string) time.Time {
	parts := strings.Split(token, ".")
	if len(parts) != jwtParts {
		return time.Time{}
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return time.Time{}
	}
	var claims struct {
		Exp int64 `json:"exp"`
	}
	if json.Unmarshal(raw, &claims) != nil || claims.Exp <= 0 {
		return time.Time{}
	}
	return time.Unix(claims.Exp, 0).Add(-tokenEarlyRenewal)
}
