package goapi

import (
	"altune/api/overseer/internal/domain"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/logging"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	tokenFileMode = 0o600
	jwtParts      = 3
)

const refreshGrantPath = "/auth/v1/token"

const maxTokenResponseBytes = 1 << 16

const refreshHTTPTimeout = 10 * time.Second

const (
	storeLockWait  = 3 * refreshHTTPTimeout
	storeLockRetry = 50 * time.Millisecond
)

const (
	refreshLeadNum = 4
	refreshLeadDen = 5
)

const maxAcceptedLifetime = 24 * time.Hour

const minRefreshInterval = 5 * time.Second

const (
	refreshBackoffBase = 1 * time.Second
	refreshBackoffMax  = 5 * time.Minute
)

const (
	envAuthURL              = "OVERSEER_AUTH_URL"
	envReadOnlyRefreshToken = "OVERSEER_GOAPI_READONLY_REFRESH_TOKEN"
	envReadOnlyRefreshFile  = "OVERSEER_GOAPI_READONLY_REFRESH_TOKEN_FILE"
	envReadOnlyToken        = "OVERSEER_GOAPI_READONLY_TOKEN"
	envReadOnlyEmail        = "OVERSEER_GOAPI_READONLY_EMAIL"
	envReadOnlyPassword     = "OVERSEER_GOAPI_READONLY_PASSWORD"
	logRefreshSource        = "goapi: token source selection"
)

const (
	envLegacyOperatorRefreshToken = "OVERSEER_GOAPI_REFRESH_TOKEN"
	envLegacyOperatorToken        = "OVERSEER_GOAPI_TOKEN"
)

const defaultRefreshTokenPath = "/var/lib/overseer/readonly_refresh_token"

var (
	errMalformedAccessToken = errors.New("malformed access token")
	errMissingExpClaim      = errors.New("access token missing exp claim")
	errExpiredAccessToken   = errors.New("access token already expired")
	errMissingAccessToken   = errors.New("token response missing access_token")
	errRefreshRejected      = errors.New("token endpoint rejected the refresh grant")
	errStoreLockUnavailable = errors.New("refresh token file lock not acquired")
	errNoRefreshToken       = errors.New("no refresh token held")
)

type TokenRefreshError struct {
	Stage  string
	Status int
	Err    error
}

func (e *TokenRefreshError) Error() string {
	if e.Status != 0 {
		return fmt.Sprintf("goapi: read-only token refresh failed at %s: status %d", e.Stage, e.Status)
	}
	return fmt.Sprintf("goapi: read-only token refresh failed at %s: %v", e.Stage, e.Err)
}

func (e *TokenRefreshError) Unwrap() error { return e.Err }

type RefreshingTokenSource struct {
	endpoint       string
	signInEndpoint string
	signIn         *passwordCredentials
	http           *http.Client
	now            clock.Func

	store RefreshTokenStore

	mu          sync.Mutex
	accessToken string
	refreshTok  string
	refreshAt   time.Time
	expAt       time.Time
	inflight    *refreshCall

	backoff   Backoff
	failCount int
	retryAt   time.Time
	lastErr   error

	storedTok     string
	persistFailed bool
	refreshedAt   time.Time
}

type refreshCall struct {
	done  chan struct{}
	token string
	err   error
}

type RefreshSettings struct {
	HTTPClient    *http.Client
	GrantEmail    string
	GrantPassword string
}

type passwordCredentials struct {
	email    string
	password string
}

func passwordGrantComplete(email, password string) bool {
	return strings.TrimSpace(email) != "" && password != ""
}

type RefreshTokenStore interface {
	Lock(ctx context.Context) (release func(), err error)
	Load() (string, error)
	Save(token string) error
}

func NewRefreshingTokenSource(ctx context.Context, authURL, refreshToken string, now clock.Func, store RefreshTokenStore, settings RefreshSettings) (*RefreshingTokenSource, error) {
	base, err := parseBaseURL(authURL)
	if err != nil {
		return nil, err
	}

	s := &RefreshingTokenSource{
		endpoint:       grantEndpoint(base, "refresh_token"),
		signInEndpoint: grantEndpoint(base, "password"),
		refreshTok:     strings.TrimSpace(refreshToken),
		http:           newHTTPClient(refreshHTTPTimeout),
		now:            now,
		store:          store,
		backoff:        newExpBackoff(refreshBackoffBase, refreshBackoffMax),
	}
	if settings.HTTPClient != nil {
		s.http = settings.HTTPClient
	}
	if passwordGrantComplete(settings.GrantEmail, settings.GrantPassword) {
		s.signIn = &passwordCredentials{email: strings.TrimSpace(settings.GrantEmail), password: settings.GrantPassword}
	}
	if s.refreshTok == "" && s.signIn == nil {
		return nil, errors.New("goapi: empty refresh token")
	}
	if err := s.seedFromStore(ctx); err != nil {
		return nil, err
	}
	return s, nil
}

func grantEndpoint(base *url.URL, grantType string) string {
	endpoint := base.JoinPath(refreshGrantPath)
	q := endpoint.Query()
	q.Set("grant_type", grantType)
	endpoint.RawQuery = q.Encode()
	return endpoint.String()
}

func (s *RefreshingTokenSource) seedFromStore(ctx context.Context) error {
	release, err := s.lockStore(ctx)
	if err != nil {
		warnUnpersisted(ctx, s.endpoint, err)
		return nil
	}
	defer release()
	persisted, err := s.store.Load()
	if err != nil {
		warnUnpersisted(ctx, s.endpoint, err)
		s.persistFailed = true
		return nil
	}
	if persisted != "" {
		s.refreshTok = persisted
		s.storedTok = persisted
	}
	return nil
}

func (s *RefreshingTokenSource) lockStore(ctx context.Context) (func(), error) {
	ctx, cancel := context.WithTimeout(ctx, storeLockWait)
	defer cancel()
	release, err := s.store.Lock(ctx)
	if err != nil {
		return nil, fmt.Errorf("goapi lock store: %w", err)
	}
	return release, nil
}

func warnUnpersisted(ctx context.Context, endpoint string, err error) {
	slog.WarnContext(ctx, "goapi: refresh token file unusable, continuing unpersisted", "endpoint", endpoint, logging.KeyError, err)
}

func isLockContention(err error) bool {
	return errors.Is(err, context.DeadlineExceeded) || errors.Is(err, errStoreLockUnavailable)
}

func (s *RefreshingTokenSource) Token(ctx context.Context) (string, error) {
	s.mu.Lock()
	if tok := s.cachedLocked(); tok != "" {
		s.mu.Unlock()
		return tok, nil
	}
	if s.inflight == nil && s.inBackoffLocked() {
		err := s.lastErr
		s.mu.Unlock()
		return "", err
	}
	call := s.joinRefreshLocked(ctx)
	s.mu.Unlock()

	select {
	case <-call.done:
		if call.err == nil {
			return call.token, nil
		}
		s.mu.Lock()
		tok := s.cachedLocked()
		s.mu.Unlock()
		if tok != "" {
			return tok, nil
		}
		return "", call.err
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func (s *RefreshingTokenSource) inBackoffLocked() bool {
	return s.now().Before(s.retryAt)
}

func (s *RefreshingTokenSource) cachedLocked() string {
	if s.accessToken == "" || !s.now().Before(s.expAt) {
		return ""
	}
	if s.now().Before(s.refreshAt) || s.inBackoffLocked() {
		return s.accessToken
	}
	return ""
}

func (s *RefreshingTokenSource) joinRefreshLocked(ctx context.Context) *refreshCall {
	if s.inflight != nil {
		return s.inflight
	}
	call := &refreshCall{done: make(chan struct{})}
	s.inflight = call
	refreshCtx, cancel := background.DetachCancelable(ctx)
	background.Go(refreshCtx, "goapi.token_refresh", func() {
		defer cancel()
		s.runRefresh(refreshCtx, call)
	})
	return call
}

func (s *RefreshingTokenSource) runRefresh(ctx context.Context, call *refreshCall) {
	token, endpoint, err := s.advanceChain(ctx)

	s.mu.Lock()
	s.settleRefreshLocked(ctx, endpoint, err)
	s.inflight = nil
	s.mu.Unlock()

	call.token, call.err = token, err
	close(call.done)
}

func (s *RefreshingTokenSource) settleRefreshLocked(ctx context.Context, endpoint string, err error) {
	if err != nil {
		s.recordFailureLocked(ctx, endpoint, err)
		return
	}
	s.resetBackoffLocked()
	s.refreshedAt = s.now()
}

func (s *RefreshingTokenSource) advanceChain(ctx context.Context) (string, string, error) {
	release, err := s.lockStore(ctx)
	if isLockContention(err) {
		return "", s.endpoint, &TokenRefreshError{Stage: "lock", Err: err}
	}
	if err != nil {
		warnUnpersisted(ctx, s.endpoint, err)
		token, err := s.exchangeHeld(ctx)
		return s.signInIfSpent(ctx, token, err)
	}
	defer release()
	token, exchangeErr := s.exchangeAdoptingStored(ctx)
	return s.signInIfSpent(ctx, token, exchangeErr)
}

func (s *RefreshingTokenSource) exchangeAdoptingStored(ctx context.Context) (string, error) {
	s.adoptStoredIf(ctx, s.rotatedElsewhereLocked)
	token, err := s.exchangeHeld(ctx)
	if !isSpentRefreshToken(err) {
		return token, err
	}
	if !s.adoptStoredIf(ctx, s.differsFromHeldLocked) {
		return token, err
	}
	return s.exchangeHeld(ctx)
}

func (s *RefreshingTokenSource) signInIfSpent(ctx context.Context, token string, err error) (string, string, error) {
	if s.signIn == nil || !needsSignIn(err) {
		return token, s.endpoint, err
	}
	body := passwordGrantBody{Email: s.signIn.email, Password: s.signIn.password}
	token, refreshAt, expAt, rotated, err := s.exchange(ctx, s.signInEndpoint, body)
	if err != nil {
		return "", s.signInEndpoint, asSignInFailure(err)
	}
	s.adoptExchange(ctx, token, refreshAt, expAt, rotated)
	slog.InfoContext(ctx, "goapi: read-only account signed in again with the password grant", "endpoint", s.signInEndpoint)
	return token, s.signInEndpoint, nil
}

func needsSignIn(err error) bool {
	return isSpentRefreshToken(err) || errors.Is(err, errNoRefreshToken)
}

func asSignInFailure(err error) error {
	var refreshErr *TokenRefreshError
	if !errors.As(err, &refreshErr) {
		return &TokenRefreshError{Stage: "password_grant", Err: err}
	}
	return &TokenRefreshError{Stage: "password_grant", Status: refreshErr.Status, Err: refreshErr.Err}
}

func (s *RefreshingTokenSource) exchangeHeld(ctx context.Context) (string, error) {
	s.mu.Lock()
	held := s.refreshTok
	s.mu.Unlock()
	if held == "" {
		return "", &TokenRefreshError{Stage: "seed", Err: errNoRefreshToken}
	}

	token, refreshAt, expAt, rotated, err := s.exchange(ctx, s.endpoint, refreshGrantBody{RefreshToken: held})
	if err != nil {
		return "", err
	}
	s.adoptExchange(ctx, token, refreshAt, expAt, rotated)
	return token, nil
}

func (s *RefreshingTokenSource) adoptExchange(ctx context.Context, token string, refreshAt, expAt time.Time, rotated string) {
	s.mu.Lock()
	s.accessToken = token
	s.refreshAt = refreshAt
	s.expAt = expAt
	if rotated != "" {
		s.refreshTok = rotated
	}
	s.mu.Unlock()

	if rotated != "" {
		s.persistRotation(ctx, rotated)
	}
}

func (s *RefreshingTokenSource) adoptStoredIf(ctx context.Context, shouldAdoptLocked func(stored string) bool) bool {
	stored, err := s.store.Load()
	if err != nil {
		warnUnpersisted(ctx, s.endpoint, err)
		s.mu.Lock()
		s.persistFailed = true
		s.mu.Unlock()
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if stored == "" || !shouldAdoptLocked(stored) {
		return false
	}
	s.refreshTok = stored
	s.storedTok = stored
	slog.InfoContext(ctx, "goapi: adopted the refresh token persisted by another holder", "endpoint", s.endpoint)
	return true
}

func (s *RefreshingTokenSource) rotatedElsewhereLocked(stored string) bool {
	return stored != s.storedTok
}

func (s *RefreshingTokenSource) differsFromHeldLocked(stored string) bool {
	return stored != s.refreshTok
}

func isSpentRefreshToken(err error) bool {
	var refreshErr *TokenRefreshError
	return errors.As(err, &refreshErr) && refreshErr.Status == http.StatusBadRequest
}

func (s *RefreshingTokenSource) resetBackoffLocked() {
	s.failCount = 0
	s.retryAt = time.Time{}
	s.lastErr = nil
}

func (s *RefreshingTokenSource) recordFailureLocked(ctx context.Context, endpoint string, err error) {
	s.failCount++
	wait := s.backoff.Backoff(s.failCount)
	s.retryAt = s.now().Add(wait)
	s.lastErr = err
	slog.WarnContext(ctx, "goapi: read-only token refresh failed, backing off",
		"endpoint", endpoint,
		"consecutive_failures", s.failCount,
		"retry_in", wait,
		logging.KeyError, err,
	)
}

func (s *RefreshingTokenSource) persistRotation(ctx context.Context, rotated string) {
	err := s.store.Save(rotated)

	s.mu.Lock()
	s.persistFailed = err != nil
	if err == nil {
		s.storedTok = rotated
	}
	s.mu.Unlock()

	if err != nil {
		slog.WarnContext(ctx, "goapi: persisting rotated refresh token failed", "endpoint", s.endpoint, logging.KeyError, err)
	}
}

func (s *RefreshingTokenSource) exchange(ctx context.Context, endpoint string, grant any) (string, time.Time, time.Time, string, error) {
	req, err := s.buildRequest(ctx, endpoint, grant)
	if err != nil {
		return "", time.Time{}, time.Time{}, "", &TokenRefreshError{Stage: "build", Err: err}
	}
	resp, err := s.http.Do(req)
	if err != nil {
		return "", time.Time{}, time.Time{}, "", &TokenRefreshError{Stage: "transport", Err: err}
	}
	if resp == nil {
		return "", time.Time{}, time.Time{}, "", &TokenRefreshError{Stage: "transport", Err: errors.New("nil response")}
	}
	defer func() {
		_, _ = io.CopyN(io.Discard, resp.Body, maxTokenResponseBytes)
		_ = resp.Body.Close()
	}()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", time.Time{}, time.Time{}, "", &TokenRefreshError{Stage: "status", Status: resp.StatusCode, Err: errRefreshRejected}
	}
	return s.parseExchange(resp.Body)
}

func (s *RefreshingTokenSource) buildRequest(ctx context.Context, endpoint string, grant any) (*http.Request, error) {
	body, err := json.Marshal(grant)
	if err != nil {
		return nil, fmt.Errorf("goapi build request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("goapi build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	return req, nil
}

func (s *RefreshingTokenSource) parseExchange(body io.Reader) (string, time.Time, time.Time, string, error) {
	var tr tokenResponse
	if err := DecodeCapped(body, maxTokenResponseBytes, &tr); err != nil {
		return "", time.Time{}, time.Time{}, "", &TokenRefreshError{Stage: "decode", Err: err}
	}
	if tr.AccessToken == "" {
		return "", time.Time{}, time.Time{}, "", &TokenRefreshError{Stage: "decode", Err: errMissingAccessToken}
	}
	exp, err := accessTokenExpiry(tr.AccessToken)
	if err != nil {
		return "", time.Time{}, time.Time{}, "", &TokenRefreshError{Stage: "claims", Err: err}
	}
	deadline, err := s.proactiveDeadline(exp)
	if err != nil {
		return "", time.Time{}, time.Time{}, "", &TokenRefreshError{Stage: "claims", Err: err}
	}
	return tr.AccessToken, deadline, exp, tr.RefreshToken, nil
}

func (s *RefreshingTokenSource) proactiveDeadline(exp time.Time) (time.Time, error) {
	now := s.now()
	lifetime := exp.Sub(now)
	if lifetime <= 0 {
		return time.Time{}, errExpiredAccessToken
	}
	if lifetime > maxAcceptedLifetime {
		lifetime = maxAcceptedLifetime
	}
	window := lifetime / refreshLeadDen * refreshLeadNum
	if window < minRefreshInterval {
		window = minRefreshInterval
	}
	return now.Add(window), nil
}

func (s *RefreshingTokenSource) Invalidate(rejected string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if rejected != s.accessToken {
		return
	}
	s.dropCachedLocked()
}

func (s *RefreshingTokenSource) dropCachedLocked() {
	s.accessToken = ""
	s.refreshAt = time.Time{}
	s.expAt = time.Time{}
}

func (s *RefreshingTokenSource) String() string {
	return "goapi.RefreshingTokenSource{endpoint:" + s.endpoint + "}"
}

func (s *RefreshingTokenSource) LogValue() slog.Value {
	s.mu.Lock()
	cached := s.accessToken != ""
	backingOff := s.inBackoffLocked()
	failures := s.failCount
	persistFailed := s.persistFailed
	s.mu.Unlock()
	return slog.GroupValue(
		slog.String("endpoint", s.endpoint),
		slog.Bool("has_cached_token", cached),
		slog.Bool("persisted", true),
		slog.Bool("persist_failed", persistFailed),
		slog.Bool("password_grant", s.signIn != nil),
		slog.Bool("backing_off", backingOff),
		slog.Int("consecutive_failures", failures),
	)
}

type refreshGrantBody struct {
	RefreshToken string `json:"refresh_token"`
}

type passwordGrantBody struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type tokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

func accessTokenExpiry(token string) (time.Time, error) {
	parts := strings.Split(token, ".")
	if len(parts) != jwtParts {
		return time.Time{}, errMalformedAccessToken
	}
	payload, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(parts[1], "="))
	if err != nil {
		return time.Time{}, errMalformedAccessToken
	}
	var claims struct {
		Exp int64 `json:"exp"`
	}
	if err := json.Unmarshal(payload, &claims); err != nil {
		return time.Time{}, errMalformedAccessToken
	}
	if claims.Exp <= 0 {
		return time.Time{}, errMissingExpClaim
	}
	return time.Unix(claims.Exp, 0).UTC(), nil
}

func invalidateOn401(tokens domain.TokenSource, status int, rejected string) {
	if status != http.StatusUnauthorized {
		return
	}
	tokens.Invalidate(rejected)
}

func (s *RefreshingTokenSource) Refreshes() bool { return true }

func (s *RefreshingTokenSource) Health() domain.CredentialHealth {
	s.mu.Lock()
	defer s.mu.Unlock()
	return domain.CredentialHealth{
		LastRefresh:         s.refreshedAt,
		ConsecutiveFailures: s.failCount,
		PersistFailed:       s.persistFailed,
		PasswordGrant:       s.signIn != nil,
		LastError:           refreshFailureClass(s.lastErr),
	}
}
