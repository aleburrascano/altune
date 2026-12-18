package egress

import (
	"altune/api/platform/outbound/internal/domain"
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

func (e StatusError) Refused() bool { return domain.IsRefusal(e.Host, e.Status) }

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

func hostOf(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	return parsed.Host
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
	payload, over, readErr := readBody(resp.Body, limit)
	switch {
	case readErr != nil:
		return resp.StatusCode, nil, readErr
	case over && succeeded(resp.StatusCode):
		return resp.StatusCode, nil, tooLarge(req, limit)
	}
	return resp.StatusCode, payload, nil
}

func succeeded(status int) bool {
	return status >= http.StatusOK && status < http.StatusMultipleChoices
}

func readBody(body io.Reader, limit int64) ([]byte, bool, error) {
	payload, err := io.ReadAll(io.LimitReader(body, limit+1))
	if err != nil {
		return nil, false, fmt.Errorf("read the response body: %w", err)
	}
	if int64(len(payload)) > limit {
		return payload[:limit], true, nil
	}
	return payload, false, nil
}

func tooLarge(req *http.Request, limit int64) error {
	return fmt.Errorf("read the response body from %s past %d bytes: %w", req.URL.Host, limit, ErrBodyTooLarge)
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
	payload, over, readErr := readBody(resp.Body, BodyCap)
	switch {
	case readErr != nil:
		return resp.StatusCode, readErr
	case over:
		return resp.StatusCode, tooLarge(req, BodyCap)
	}
	if err := json.NewDecoder(bytes.NewReader(payload)).Decode(dst); err != nil {
		return resp.StatusCode, BadPayloadError{Cause: err}
	}
	return resp.StatusCode, nil
}

func GetBytes(ctx context.Context, client *http.Client, rawURL string, opts ...ReqOption) (int, []byte, error) {
	return GetBytesCapped(ctx, client, rawURL, BodyCap, opts...)
}

func GetBytesCapped(ctx context.Context, client *http.Client, rawURL string, limit int64, opts ...ReqOption) (int, []byte, error) {
	status, body, over, err := getBytes(ctx, client, rawURL, limit, opts...)
	if err == nil && over {
		return status, nil, fmt.Errorf("read %s past %d bytes: %w", withoutQuery(rawURL), limit, ErrBodyTooLarge)
	}
	return status, body, err
}

func getBytes(ctx context.Context, client *http.Client, rawURL string, limit int64, opts ...ReqOption) (int, []byte, bool, error) {
	req, err := newGetRequest(ctx, rawURL, opts...)
	if err != nil {
		return 0, nil, false, err
	}
	resp, err := Send(client, req)
	if err != nil {
		return 0, nil, false, err
	}
	defer func() { _ = resp.Body.Close() }()
	body, over, readErr := readBody(resp.Body, limit)
	if resp.StatusCode != http.StatusOK {
		return resp.StatusCode, body, false, StatusError{Status: resp.StatusCode, Host: req.URL.Host}
	}
	if readErr != nil {
		return resp.StatusCode, nil, false, readErr
	}
	return resp.StatusCode, body, over, nil
}

func GetBytesPrefix(ctx context.Context, client *http.Client, rawURL string, limit int64, opts ...ReqOption) (int, []byte, error) {
	status, body, _, err := getBytes(ctx, client, rawURL, limit, opts...)
	return status, body, err
}

func GetText(ctx context.Context, client *http.Client, rawURL string, limit int64, userAgent string) (string, error) {
	_, body, err := GetBytesCapped(ctx, client, rawURL, limit, WithHeader("User-Agent", userAgent))
	var statusErr StatusError
	if errors.As(err, &statusErr) {
		return "", fmt.Errorf("GET %s: %w", withoutQuery(rawURL), err)
	}
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func PostBytesCappedOK(ctx context.Context, client *http.Client, rawURL string, body io.Reader, limit int64, opts ...ReqOption) (int, []byte, error) {
	status, payload, err := PostBytesCapped(ctx, client, rawURL, body, limit, opts...)
	if err == nil && status != http.StatusOK {
		err = StatusError{Status: status, Host: hostOf(rawURL)}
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
