package egress

import (
	"altune/api/platform/outbound/internal/adapters/pacing"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const BodyCap = 2 << 20

type StatusError struct {
	Status int
	Host   string
}

func (e StatusError) Error() string { return fmt.Sprintf("http status %d from %s", e.Status, e.Host) }

func (e StatusError) UpstreamStatus() int { return e.Status }

func (e StatusError) Refused() bool { return pacing.Refused(e.Host, e.Status) }

func (e StatusError) RateLimited() bool { return e.Status == http.StatusTooManyRequests }

func (e StatusError) ServerFailure() bool { return e.Status >= http.StatusInternalServerError }

type PersistentAuthError struct{ Cause error }

func (e PersistentAuthError) Error() string { return e.Cause.Error() }

func (e PersistentAuthError) Unwrap() error { return e.Cause }

func (PersistentAuthError) PersistentAuthFailure() bool { return true }

type BadPayloadError struct{ Cause error }

func (e BadPayloadError) Error() string { return e.Cause.Error() }

func (e BadPayloadError) Unwrap() error { return e.Cause }

func (BadPayloadError) BadPayload() bool { return true }

func IsAuthStatus(status int) bool {
	return status == http.StatusUnauthorized || status == http.StatusForbidden
}

type ReqOption func(*http.Request)

func WithHeader(key, value string) ReqOption {
	return func(r *http.Request) {
		if value != "" {
			r.Header.Set(key, value)
		}
	}
}

func newRequest(ctx context.Context, method, rawURL string, body io.Reader, opts []ReqOption) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, method, rawURL, body)
	if err != nil {
		return nil, fmt.Errorf("build the %s request: %w", method, err)
	}
	for _, opt := range opts {
		opt(req)
	}
	return req, nil
}

func newGetRequest(ctx context.Context, rawURL string, opts ...ReqOption) (*http.Request, error) {
	return newRequest(ctx, http.MethodGet, rawURL, http.NoBody, opts)
}

func NewHeadRequest(ctx context.Context, rawURL string, opts ...ReqOption) (*http.Request, error) {
	return newRequest(ctx, http.MethodHead, rawURL, http.NoBody, opts)
}

func newPostRequest(ctx context.Context, rawURL string, body io.Reader, opts ...ReqOption) (*http.Request, error) {
	return newRequest(ctx, http.MethodPost, rawURL, body, opts)
}

func Send(client *http.Client, req *http.Request) (*http.Response, error) {
	resp, err := client.Do(req)
	if err != nil {
		return nil, errWithoutURLQuery(err)
	}
	return resp, nil
}

func errWithoutURLQuery(err error) error {
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		urlErr.URL = withoutQuery(urlErr.URL)
	}
	return err
}

func withoutQuery(rawURL string) string {
	if queryStart := strings.IndexByte(rawURL, '?'); queryStart >= 0 {
		return rawURL[:queryStart]
	}
	return rawURL
}

func DoCapped(client *http.Client, req *http.Request, limit int64) (int, []byte, error) {
	resp, err := Send(client, req)
	if err != nil {
		return 0, nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	payload, readErr := io.ReadAll(io.LimitReader(resp.Body, limit))
	if readErr != nil {
		return resp.StatusCode, nil, fmt.Errorf("read the response body: %w", readErr)
	}
	return resp.StatusCode, payload, nil
}

func GetJSON(ctx context.Context, client *http.Client, rawURL string, dst any, opts ...ReqOption) error {
	_, err := GetJSONWithStatus(ctx, client, rawURL, dst, opts...)
	return err
}

func GetJSONWithStatus(ctx context.Context, client *http.Client, rawURL string, dst any, opts ...ReqOption) (int, error) {
	req, err := newGetRequest(ctx, rawURL, opts...)
	if err != nil {
		return 0, err
	}
	return doJSON(client, req, dst)
}

func PostJSON(ctx context.Context, client *http.Client, rawURL string, body []byte, dst any, opts ...ReqOption) (int, error) {
	req, err := newPostRequest(ctx, rawURL, bytes.NewReader(body), opts...)
	if err != nil {
		return 0, err
	}
	return doJSON(client, req, dst)
}

func doJSON(client *http.Client, req *http.Request, dst any) (int, error) {
	resp, err := Send(client, req)
	if err != nil {
		return 0, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return resp.StatusCode, StatusError{Status: resp.StatusCode, Host: req.URL.Host}
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, BodyCap)).Decode(dst); err != nil {
		return resp.StatusCode, BadPayloadError{Cause: err}
	}
	return resp.StatusCode, nil
}

func GetBytes(ctx context.Context, client *http.Client, rawURL string, opts ...ReqOption) (int, []byte, error) {
	return GetBytesCapped(ctx, client, rawURL, BodyCap, opts...)
}

func GetBytesCapped(ctx context.Context, client *http.Client, rawURL string, limit int64, opts ...ReqOption) (int, []byte, error) {
	req, err := newGetRequest(ctx, rawURL, opts...)
	if err != nil {
		return 0, nil, err
	}
	resp, err := Send(client, req)
	if err != nil {
		return 0, nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	body, readErr := io.ReadAll(io.LimitReader(resp.Body, limit))
	if resp.StatusCode != http.StatusOK {
		return resp.StatusCode, body, StatusError{Status: resp.StatusCode, Host: req.URL.Host}
	}
	if readErr != nil {
		return resp.StatusCode, nil, fmt.Errorf("read the response body: %w", readErr)
	}
	return resp.StatusCode, body, nil
}

func GetText(ctx context.Context, client *http.Client, rawURL string, limit int64, userAgent string) (string, error) {
	status, body, err := GetBytesCapped(ctx, client, rawURL, limit, WithHeader("User-Agent", userAgent))
	if err != nil && status != 0 {
		return "", fmt.Errorf("GET %s: %w", withoutQuery(rawURL), err)
	}
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func PostBytesCappedOK(ctx context.Context, client *http.Client, rawURL string, body io.Reader, limit int64, opts ...ReqOption) (int, []byte, error) {
	req, err := newPostRequest(ctx, rawURL, body, opts...)
	if err != nil {
		return 0, nil, err
	}
	status, payload, err := DoCapped(client, req, limit)
	if err == nil && status != http.StatusOK {
		err = StatusError{Status: status, Host: req.URL.Host}
	}
	return status, payload, err
}

func PostBytesCapped(ctx context.Context, client *http.Client, rawURL string, body io.Reader, limit int64, opts ...ReqOption) (int, []byte, error) {
	req, err := newPostRequest(ctx, rawURL, body, opts...)
	if err != nil {
		return 0, nil, err
	}
	return DoCapped(client, req, limit)
}
