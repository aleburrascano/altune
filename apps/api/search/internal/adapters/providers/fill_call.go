package providers

import (
	"altune/api/platform/outbound"
	"altune/api/search/internal/core/store"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const fillBodyCap = 2 << 20

type FillAnswer struct {
	Status   int
	Body     []byte
	Location string
	Header   http.Header
}

func FillCall(client *http.Client, req *http.Request) (FillAnswer, error) {
	resp, err := outbound.Send(client, req)
	switch {
	case errors.Is(err, outbound.ErrBackgroundHalted):
		return FillAnswer{}, &store.RefusedError{Err: err}
	case errors.Is(err, outbound.ErrNoSpareCapacity):
		return FillAnswer{}, fmt.Errorf("%w: %w", store.ErrBusy, err)
	case err != nil:
		return FillAnswer{}, fmt.Errorf("send %s: %w", req.URL.Host, err)
	}
	defer func() { _ = resp.Body.Close() }()
	answer := FillAnswer{Status: resp.StatusCode, Location: resp.Header.Get("Location"), Header: resp.Header}
	if outbound.HostRefused(req.URL.Host, resp.StatusCode) {
		return answer, &store.RefusedError{RetryAfter: retryAfterOf(resp.Header.Get("Retry-After")), Err: outbound.StatusError{Status: resp.StatusCode, Host: req.URL.Host}}
	}
	if resp.StatusCode >= http.StatusInternalServerError || (resp.StatusCode >= http.StatusBadRequest && resp.StatusCode != http.StatusNotFound) {
		return answer, outbound.StatusError{Status: resp.StatusCode, Host: req.URL.Host}
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, fillBodyCap+1))
	if err != nil {
		return answer, fmt.Errorf("read %s: %w", req.URL.Host, err)
	}
	if len(body) > fillBodyCap {
		return answer, fmt.Errorf("read %s past %d bytes: %w", req.URL.Host, fillBodyCap, outbound.ErrBodyTooLarge)
	}
	answer.Body = body
	return answer, nil
}

func retryAfterOf(header string) time.Duration {
	seconds, err := strconv.Atoi(strings.TrimSpace(header))
	if err != nil || seconds <= 0 {
		return 0
	}
	return time.Duration(min(seconds, int(store.RetryCap/time.Second))) * time.Second
}
