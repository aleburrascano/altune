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
)

func NewClient(name string, timeout time.Duration, transport http.RoundTripper) (*http.Client, error) {
	if name == "" {
		return nil, ErrClientNameRequired
	}
	if timeout <= 0 {
		return nil, fmt.Errorf("outbound client %s: %w", name, ErrClientTimeoutRequired)
	}
	return &http.Client{Timeout: timeout, Transport: transport}, nil
}

func NewCappedClient(name string, timeout time.Duration, transport http.RoundTripper, bodyCap int64) (*http.Client, error) {
	if name == "" {
		return nil, ErrClientNameRequired
	}
	if bodyCap <= 0 {
		return nil, fmt.Errorf("outbound client %s: %w", name, ErrBodyCapNotPositive)
	}
	if timeout <= 0 {
		return nil, fmt.Errorf("outbound client %s: %w", name, ErrClientTimeoutRequired)
	}
	return &http.Client{Timeout: timeout, Transport: newBodyCapTransport(transport, bodyCap)}, nil
}

func MustNewClient(name string, timeout time.Duration, transport http.RoundTripper) *http.Client {
	client, err := NewClient(name, timeout, transport)
	if err != nil {
		panic(err)
	}
	return client
}

func MustNewCappedClient(name string, timeout time.Duration, transport http.RoundTripper, bodyCap int64) *http.Client {
	client, err := NewCappedClient(name, timeout, transport, bodyCap)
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
