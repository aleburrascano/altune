package egress

import (
	"altune/api/platform/outbound/internal/adapters/pacing"
	"altune/api/platform/outbound/internal/adapters/retry"
	"altune/api/shared/clock"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"
)

var (
	ErrClientTimeoutRequired = errors.New("outbound client needs a positive timeout")
	ErrClientNameRequired    = errors.New("outbound client needs a name")
	ErrClientRetryRequired   = errors.New("outbound client needs a retry mode: RetryNone or RetryByTransport")
	ErrClientBreakerRequired = errors.New("outbound client needs a breaker mode: BreakerNone or BreakerByClient")
	ErrTransportRetries      = errors.New("outbound client states RetryNone but its transport retries: state RetryByTransport, or give it a transport that does not retry")
)

type RetryMode int

const (
	RetryNone RetryMode = iota + 1
	RetryByTransport
)

type BreakerMode int

const (
	BreakerNone BreakerMode = iota + 1
	BreakerByClient
)

type Policy struct {
	Timeout time.Duration
	Retry   RetryMode
	Breaker BreakerMode
}

func (p Policy) validate() error {
	if p.Timeout <= 0 {
		return ErrClientTimeoutRequired
	}
	if p.Retry < RetryNone || p.Retry > RetryByTransport {
		return ErrClientRetryRequired
	}
	if p.Breaker < BreakerNone || p.Breaker > BreakerByClient {
		return ErrClientBreakerRequired
	}
	return nil
}

type retrier interface{ RetriesRequests() bool }

func TransportRetries(transport http.RoundTripper) bool {
	r, ok := transport.(retrier)
	return ok && r.RetriesRequests()
}

func (p Policy) transportFor(name string, transport http.RoundTripper) (http.RoundTripper, error) {
	retrying, err := p.withStatedRetry(transport)
	if err != nil {
		return nil, err
	}
	if p.Breaker == BreakerByClient {
		return NewBreakerTransport(name, retrying, clock.Now), nil
	}
	return retrying, nil
}

func (p Policy) withStatedRetry(transport http.RoundTripper) (http.RoundTripper, error) {
	retries := TransportRetries(transport)
	switch {
	case p.Retry == RetryNone && retries:
		return nil, ErrTransportRetries
	case p.Retry == RetryByTransport && !retries:
		return withRetry(transport)
	}
	return transport, nil
}

func withRetry(base http.RoundTripper) (http.RoundTripper, error) {
	if base == nil {
		base = DefaultTransport()
	}
	pacer, err := pacing.New(clock.Now, clock.Sleep)
	if err != nil {
		return nil, fmt.Errorf("build the retry pacer: %w", err)
	}
	wrapped, err := retry.New(base, pacer, retry.SystemOptions())
	if err != nil {
		return nil, fmt.Errorf("build the retry layer: %w", err)
	}
	return wrapped, nil
}

func checkClient(name string, policy Policy) error {
	if name == "" {
		return ErrClientNameRequired
	}
	if err := policy.validate(); err != nil {
		return fmt.Errorf("outbound client %s: %w", name, err)
	}
	return nil
}

func NewClient(name string, policy Policy, transport http.RoundTripper) (*http.Client, error) {
	if err := checkClient(name, policy); err != nil {
		return nil, err
	}
	stated, err := policy.transportFor(name, transport)
	if err != nil {
		return nil, fmt.Errorf("outbound client %s: %w", name, err)
	}
	return &http.Client{Timeout: policy.Timeout, Transport: stated}, nil
}

func NewCappedClient(name string, policy Policy, transport http.RoundTripper, bodyCap int64) (*http.Client, error) {
	if name == "" {
		return nil, ErrClientNameRequired
	}
	if bodyCap <= 0 {
		return nil, fmt.Errorf("outbound client %s: %w", name, ErrBodyCapNotPositive)
	}
	if err := checkClient(name, policy); err != nil {
		return nil, err
	}
	stated, err := policy.transportFor(name, transport)
	if err != nil {
		return nil, fmt.Errorf("outbound client %s: %w", name, err)
	}
	return &http.Client{Timeout: policy.Timeout, Transport: newBodyCapTransport(stated, bodyCap)}, nil
}

func MustNewClient(name string, policy Policy, transport http.RoundTripper) *http.Client {
	client, err := NewClient(name, policy, transport)
	if err != nil {
		panic(err)
	}
	return client
}

func MustNewCappedClient(name string, policy Policy, transport http.RoundTripper, bodyCap int64) *http.Client {
	client, err := NewCappedClient(name, policy, transport, bodyCap)
	if err != nil {
		panic(err)
	}
	return client
}

func DefaultTransport() http.RoundTripper {
	return http.DefaultTransport
}

type TransportOptions struct {
	DialTimeout           time.Duration
	TLSHandshakeTimeout   time.Duration
	ResponseHeaderTimeout time.Duration
	IdleConnTimeout       time.Duration
	MaxIdleConns          int
	MaxIdleConnsPerHost   int
}

func NewTransport(o TransportOptions) *http.Transport {
	return &http.Transport{
		DialContext:           (&net.Dialer{Timeout: o.DialTimeout}).DialContext,
		TLSHandshakeTimeout:   o.TLSHandshakeTimeout,
		ResponseHeaderTimeout: o.ResponseHeaderTimeout,
		IdleConnTimeout:       o.IdleConnTimeout,
		MaxIdleConns:          o.MaxIdleConns,
		MaxIdleConnsPerHost:   o.MaxIdleConnsPerHost,
	}
}
