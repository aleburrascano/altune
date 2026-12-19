package goapi

import (
	"altune/api/overseer/internal/core"
	"altune/api/platform/outbound"
	"altune/api/shared/correlation"
	"altune/api/shared/httpserver"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const defaultTimeout = 10 * time.Second

const maxBodyBytes = 1 << 20

func newCorrelationID() string {
	return correlation.New().String()
}

func sanitizeCorrID(id core.CorrelationID) core.CorrelationID {
	return core.CorrelationID(correlation.Lenient(string(id)))
}

type Client struct {
	base   *url.URL
	tokens core.TokenSource
	http   *http.Client
}

type ClientSettings struct {
	Timeout time.Duration
}

func New(baseURL string, tokens core.TokenSource, settings ClientSettings) (*Client, error) {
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

func (c *Client) Health(ctx context.Context) (core.Health, error) {
	var out core.Health
	if err := c.getPublicOnce(ctx, "/health", &out, http.StatusServiceUnavailable); err != nil {
		return core.Health{}, err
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
	var apiErr *core.APIError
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
	sent := core.CorrelationID(req.Header.Get(httpserver.CorrelationIDHeader))
	resp, err := c.http.Do(req)
	if err != nil {
		return &core.SourceDownError{Op: op, Err: err, CorrID: sent}
	}
	if resp == nil {
		return &core.SourceDownError{Op: op, Err: errors.New("nil response"), CorrID: sent}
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
		req.Header.Set(httpserver.CorrelationIDHeader, id)
	}
	return req, nil
}

func bearerRequest(ctx context.Context, tokens core.TokenSource, reqURL, accept string) (*http.Request, error) {
	token, err := tokens.Token(ctx)
	if err != nil {
		return nil, &core.TokenError{Op: "acquire read-only token", Err: err}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("goapi: build request: %w", err)
	}
	req.Header.Set("Authorization", bearerPrefix+token)
	req.Header.Set("Accept", accept)
	if id := newCorrelationID(); id != "" {
		req.Header.Set(httpserver.CorrelationIDHeader, id)
	}
	return req, nil
}

const bearerPrefix = "Bearer "

func presentedToken(req *http.Request) string {
	return strings.TrimPrefix(req.Header.Get("Authorization"), bearerPrefix)
}

func newHTTPClient(timeout time.Duration) *http.Client {
	client := outbound.MustNewClient("overseer-goapi", outbound.Policy{Timeout: timeout, Retry: outbound.RetryNone, Breaker: outbound.BreakerNone}, outbound.DefaultTransport())
	client.CheckRedirect = refuseRedirect
	return client
}

func refuseRedirect(*http.Request, []*http.Request) error {
	return http.ErrUseLastResponse
}

func echoedCorrID(sent core.CorrelationID, resp *http.Response) core.CorrelationID {
	if echoed := sanitizeCorrID(core.CorrelationID(resp.Header.Get(httpserver.CorrelationIDHeader))); echoed != "" {
		return echoed
	}
	return sent
}

func apiError(op string, status int, corrID core.CorrelationID, body io.Reader) error {
	snippet, _ := io.ReadAll(body)
	return &core.APIError{Op: op, StatusCode: status, CorrID: corrID, Body: strings.TrimSpace(string(snippet))}
}

func (c *Client) AdminPgHealth(ctx context.Context) (core.PostgresHealth, error) {
	var out PostgresHealthResponse
	if err := c.get(ctx, observePostgresPath, &out); err != nil {
		return core.PostgresHealth{}, err
	}
	return fromPostgresHealth(out), nil
}

func (c *Client) AdminHealth(ctx context.Context) (core.OperatorHealth, error) {
	var out HealthResponse
	if err := c.get(ctx, observeHealthPath, &out, http.StatusServiceUnavailable); err != nil {
		return core.OperatorHealth{}, err
	}
	return fromHealthResponse(out), nil
}

func (c *Client) AdminMetricsLive(ctx context.Context) (core.LiveMetrics, error) {
	var out LiveMetricsResponse
	if err := c.get(ctx, observeMetricsLivePath, &out); err != nil {
		return core.LiveMetrics{}, err
	}
	return fromLiveMetrics(out), nil
}

func (c *Client) AdminProviderUsage(ctx context.Context) (core.ProviderUsage, error) {
	var out LiveMetricsResponse
	if err := c.get(ctx, observeMetricsLivePath, &out); err != nil {
		return nil, err
	}
	return core.ProviderUsage(mapMap(out.Providers, fromProviderOutcomes)), nil
}

func (c *Client) AdminEval(ctx context.Context) (core.EvalStatus, error) {
	var out EvalStatusDTO
	if err := c.get(ctx, observeEvalPath, &out); err != nil {
		return core.EvalStatus{}, err
	}
	return fromEvalStatus(out), nil
}

func (c *Client) AdminAcquisition(ctx context.Context) (core.AcquisitionStatus, error) {
	var out AcquisitionStatusDTO
	if err := c.get(ctx, observeAcquisitionPath, &out); err != nil {
		return core.AcquisitionStatus{}, err
	}
	return fromAcquisitionStatus(out), nil
}

func (c *Client) AdminSLOs(ctx context.Context) (core.SLOReport, error) {
	var out SlosResponse
	if err := c.get(ctx, observeSLOsPath, &out); err != nil {
		return core.SLOReport{}, err
	}
	return fromSLOs(out), nil
}

func (c *Client) AdminDiscographyQuality(ctx context.Context) (core.DiscographyQuality, error) {
	var out DiscographyQualityResponse
	if err := c.get(ctx, observeDiscographyQualityPath, &out); err != nil {
		return core.DiscographyQuality{}, err
	}
	return fromDiscographyQuality(out), nil
}
