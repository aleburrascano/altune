package goapi

import (
	"altune/api/overseer/internal/domain"
	"altune/api/platform/outbound"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const defaultTimeout = 10 * time.Second

const maxBodyBytes = 1 << 20

const (
	correlationHeader   = "X-Correlation-ID"
	maxCorrelationIDLen = 64
)

func newCorrelationID() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return ""
	}
	return hex.EncodeToString(b[:])
}

func sanitizeCorrID(id domain.CorrelationID) domain.CorrelationID {
	if id == "" || len(id) > maxCorrelationIDLen || !isWellFormedCorrID(id) {
		return ""
	}
	return id
}

func isWellFormedCorrID(id domain.CorrelationID) bool {
	for _, c := range id {
		if (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') && (c < '0' || c > '9') && c != '-' && c != '_' {
			return false
		}
	}
	return true
}

type Client struct {
	base   *url.URL
	tokens domain.TokenSource
	http   *http.Client
}

type ClientSettings struct {
	Timeout time.Duration
}

func New(baseURL string, tokens domain.TokenSource, settings ClientSettings) (*Client, error) {
	if tokens == nil {
		return nil, errors.New("goapi: nil TokenSource")
	}
	base, err := parseBaseURL(baseURL)
	if err != nil {
		return nil, err
	}
	c := &Client{
		base:   base,
		tokens: tokens,
		http:   newHTTPClient(defaultTimeout),
	}
	if settings.Timeout > 0 {
		c.http.Timeout = settings.Timeout
	}
	return c, nil
}

func parseBaseURL(baseURL string) (*url.URL, error) {
	trimmed := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if trimmed == "" {
		return nil, errors.New("goapi: empty baseURL")
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return nil, fmt.Errorf("goapi: invalid baseURL: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, fmt.Errorf("goapi: baseURL must be http(s), got %q", trimmed)
	}
	if u.Host == "" {
		return nil, fmt.Errorf("goapi: baseURL missing host: %q", trimmed)
	}
	return u, nil
}

func (c *Client) Health(ctx context.Context) (domain.Health, error) {
	var out domain.Health
	if err := c.getPublicOnce(ctx, "/health", &out, http.StatusServiceUnavailable); err != nil {
		return domain.Health{}, err
	}
	return out, nil
}

func (c *Client) get(ctx context.Context, path string, out any, readableStatus ...int) error {
	op := "GET " + path
	req, err := c.newRequest(ctx, path)
	if err != nil {
		return err
	}
	err = c.doRead(op, req, out, readableStatus)
	if !c.shouldRefreshRetry(err) {
		return err
	}
	invalidateOn401(c.tokens, http.StatusUnauthorized, presentedToken(req))
	return c.getOnce(ctx, op, path, out, readableStatus...)
}

func (c *Client) shouldRefreshRetry(err error) bool {
	var apiErr *domain.APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusUnauthorized {
		return false
	}
	return c.tokens.Refreshes()
}

func (c *Client) getOnce(ctx context.Context, op, path string, out any, readableStatus ...int) error {
	req, err := c.newRequest(ctx, path)
	if err != nil {
		return err
	}
	return c.doRead(op, req, out, readableStatus)
}

func (c *Client) getPublicOnce(ctx context.Context, path string, out any, readableStatus ...int) error {
	op := "GET " + path
	req, err := c.newPublicRequest(ctx, path)
	if err != nil {
		return err
	}
	return c.doRead(op, req, out, readableStatus)
}

func (c *Client) doRead(op string, req *http.Request, out any, readableStatus []int) error {
	sent := domain.CorrelationID(req.Header.Get(correlationHeader))
	resp, err := c.http.Do(req)
	if err != nil {
		return &domain.SourceDownError{Op: op, Err: err, CorrID: sent}
	}
	if resp == nil {
		return &domain.SourceDownError{Op: op, Err: errors.New("nil response"), CorrID: sent}
	}
	defer func() { _, _ = io.CopyN(io.Discard, resp.Body, maxBodyBytes); _ = resp.Body.Close() }()

	if !isOKStatus(resp.StatusCode, readableStatus) {
		return apiError(op, resp.StatusCode, echoedCorrID(sent, resp), io.LimitReader(resp.Body, maxBodyBytes))
	}
	if err := DecodeCapped(resp.Body, maxBodyBytes, out); err != nil {
		return fmt.Errorf("goapi: %s: decode response: %w", op, err)
	}
	return nil
}

func isOKStatus(status int, readableStatus []int) bool {
	if status >= 200 && status < 300 {
		return true
	}
	for _, s := range readableStatus {
		if status == s {
			return true
		}
	}
	return false
}

func (c *Client) newRequest(ctx context.Context, path string) (*http.Request, error) {
	route, query, _ := strings.Cut(path, "?")
	target := c.base.JoinPath(route)
	target.RawQuery = query
	return bearerRequest(ctx, c.tokens, target.String(), "application/json")
}

func (c *Client) newPublicRequest(ctx context.Context, path string) (*http.Request, error) {
	reqURL := c.base.JoinPath(path).String()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("goapi: build request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	if id := newCorrelationID(); id != "" {
		req.Header.Set(correlationHeader, id)
	}
	return req, nil
}

func bearerRequest(ctx context.Context, tokens domain.TokenSource, reqURL, accept string) (*http.Request, error) {
	token, err := tokens.Token(ctx)
	if err != nil {
		return nil, &domain.TokenError{Op: "acquire read-only token", Err: err}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("goapi: build request: %w", err)
	}
	req.Header.Set("Authorization", bearerPrefix+token)
	req.Header.Set("Accept", accept)
	if id := newCorrelationID(); id != "" {
		req.Header.Set(correlationHeader, id)
	}
	return req, nil
}

const bearerPrefix = "Bearer "

func presentedToken(req *http.Request) string {
	return strings.TrimPrefix(req.Header.Get("Authorization"), bearerPrefix)
}

func newHTTPClient(timeout time.Duration) *http.Client {
	client := outbound.MustNewClient("overseer-goapi", timeout, outbound.DefaultTransport())
	client.CheckRedirect = refuseRedirect
	return client
}

func refuseRedirect(*http.Request, []*http.Request) error {
	return http.ErrUseLastResponse
}

func echoedCorrID(sent domain.CorrelationID, resp *http.Response) domain.CorrelationID {
	if echoed := sanitizeCorrID(domain.CorrelationID(resp.Header.Get(correlationHeader))); echoed != "" {
		return echoed
	}
	return sent
}

func apiError(op string, status int, corrID domain.CorrelationID, body io.Reader) error {
	snippet, _ := io.ReadAll(body)
	return &domain.APIError{Op: op, StatusCode: status, CorrID: corrID, Body: strings.TrimSpace(string(snippet))}
}

func (c *Client) AdminPgHealth(ctx context.Context) (domain.PostgresHealth, error) {
	var out PostgresHealthResponse
	if err := c.get(ctx, observePostgresPath, &out); err != nil {
		return domain.PostgresHealth{}, err
	}
	return fromPostgresHealth(out), nil
}

func (c *Client) AdminHealth(ctx context.Context) (domain.OperatorHealth, error) {
	var out HealthResponse
	if err := c.get(ctx, observeHealthPath, &out, http.StatusServiceUnavailable); err != nil {
		return domain.OperatorHealth{}, err
	}
	return fromHealthResponse(out), nil
}

func (c *Client) AdminMetricsLive(ctx context.Context) (domain.LiveMetrics, error) {
	var out LiveMetricsResponse
	if err := c.get(ctx, observeMetricsLivePath, &out); err != nil {
		return domain.LiveMetrics{}, err
	}
	return fromLiveMetrics(out), nil
}

func (c *Client) AdminProviderUsage(ctx context.Context) (domain.ProviderUsage, error) {
	var out LiveMetricsResponse
	if err := c.get(ctx, observeMetricsLivePath, &out); err != nil {
		return nil, err
	}
	return domain.ProviderUsage(mapMap(out.Providers, fromProviderOutcomes)), nil
}

func (c *Client) AdminEval(ctx context.Context) (domain.EvalStatus, error) {
	var out EvalStatusDTO
	if err := c.get(ctx, observeEvalPath, &out); err != nil {
		return domain.EvalStatus{}, err
	}
	return fromEvalStatus(out), nil
}

func (c *Client) AdminAcquisition(ctx context.Context) (domain.AcquisitionStatus, error) {
	var out AcquisitionStatusDTO
	if err := c.get(ctx, observeAcquisitionPath, &out); err != nil {
		return domain.AcquisitionStatus{}, err
	}
	return fromAcquisitionStatus(out), nil
}

func (c *Client) AdminClientSLI(ctx context.Context, since, until time.Time) (domain.ClientSLICounts, error) {
	var out ClientSLIResponse
	query := url.Values{"since_ms": {strconv.FormatInt(since.UnixMilli(), 10)}, "until_ms": {strconv.FormatInt(until.UnixMilli(), 10)}}
	if err := c.get(ctx, observeClientSLIPath+"?"+query.Encode(), &out); err != nil {
		return domain.ClientSLICounts{}, err
	}
	return fromClientSLI(out), nil
}

func (c *Client) AdminDiscographyQuality(ctx context.Context) (domain.DiscographyQuality, error) {
	var out DiscographyQualityResponse
	if err := c.get(ctx, observeDiscographyQualityPath, &out); err != nil {
		return domain.DiscographyQuality{}, err
	}
	return fromDiscographyQuality(out), nil
}
