package egress

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"
)

var (
	ErrClientTimeoutRequired = errors.New("outbound client needs a positive timeout")
	ErrClientNameRequired    = errors.New("outbound client needs a name")
	ErrClientRetryRequired   = errors.New("outbound client needs a retry mode: RetryNone, RetryByTransport or RetryByCaller")
	ErrClientBreakerRequired = errors.New("outbound client needs a breaker mode: BreakerNone or BreakerByCaller")
)

type RetryMode int

const (
	RetryNone RetryMode = iota + 1
	RetryByTransport
	RetryByCaller
)

type BreakerMode int

const (
	BreakerNone BreakerMode = iota + 1
	BreakerByCaller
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
	if p.Retry < RetryNone || p.Retry > RetryByCaller {
		return ErrClientRetryRequired
	}
	if p.Breaker < BreakerNone || p.Breaker > BreakerByCaller {
		return ErrClientBreakerRequired
	}
	return nil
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
	return &http.Client{Timeout: policy.Timeout, Transport: transport}, nil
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
	return &http.Client{Timeout: policy.Timeout, Transport: newBodyCapTransport(transport, bodyCap)}, nil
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
