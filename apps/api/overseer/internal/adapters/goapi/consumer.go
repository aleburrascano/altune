package goapi

import (
	"altune/api/overseer/internal/domain"
	"altune/api/platform/outbound"
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"time"
)

const observeEventStreamPath = "/observe/events/stream"

const defaultEventBuffer = 256

const connectTimeout = 10 * time.Second

type Consumer struct {
	base    *url.URL
	path    string
	tokens  domain.TokenSource
	http    *http.Client
	backoff Backoff
	clk     Clock
	bufSize int
	events  *DropOldestQueue[domain.Event]

	started atomic.Bool
	health  healthCell
	outage  outage
}

type StreamSettings struct {
	HTTPClient *http.Client
	StreamPath string
}

func NewConsumer(baseURL string, tokens domain.TokenSource, clk Clock, backoff Backoff, settings StreamSettings) (*Consumer, error) {
	if tokens == nil {
		return nil, errors.New("goapi: nil TokenSource")
	}
	base, err := parseBaseURL(baseURL)
	if err != nil {
		return nil, err
	}
	c := &Consumer{
		base:    base,
		path:    observeEventStreamPath,
		tokens:  tokens,
		http:    defaultSSEClient(),
		backoff: backoff,
		clk:     clk,
		outage:  outage{clk: clk},
		bufSize: defaultEventBuffer,
	}
	if settings.HTTPClient != nil {
		c.http = settings.HTTPClient
	}
	if strings.TrimSpace(settings.StreamPath) != "" {
		c.path = settings.StreamPath
	}
	c.events = NewDropOldestQueue[domain.Event](c.bufSize)
	return c, nil
}

func defaultSSEClient() *http.Client {
	transport := outbound.NewTransport(outbound.TransportOptions{
		DialTimeout:           connectTimeout,
		TLSHandshakeTimeout:   connectTimeout,
		ResponseHeaderTimeout: connectTimeout,
	})
	transport.Proxy = http.ProxyFromEnvironment
	client := outbound.MustNewClient("overseer-goapi-stream", outbound.Policy{Timeout: connectTimeout, Retry: outbound.RetryByCaller, Breaker: outbound.BreakerNone}, transport)
	client.Timeout = 0
	client.CheckRedirect = refuseRedirect
	return client
}

func (c *Consumer) Events() <-chan domain.Event { return c.events.pending }

func (c *Consumer) Status() domain.Status { return c.health.load().status }

func (c *Consumer) LastError() error {
	return c.health.load().err
}

func (c *Consumer) Health() (domain.Status, error) {
	current := c.health.load()
	return current.status, current.err
}

func (c *Consumer) Run(ctx context.Context) error {
	if !c.started.CompareAndSwap(false, true) {
		return errors.New("goapi: consumer already running")
	}
	defer close(c.events.pending)
	attempt := 0
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		if c.stream(ctx) {
			attempt = 0
		}
		attempt++
		if err := c.wait(ctx, attempt); err != nil {
			return err
		}
	}
}

func (c *Consumer) stream(ctx context.Context) bool {
	resp, err := c.connect(ctx)
	if err != nil {
		c.markFailed(err)
		return false
	}
	defer func() { _ = resp.Body.Close() }()
	c.markUp()
	c.pump(ctx, resp.Body)
	return true
}

func (c *Consumer) pump(ctx context.Context, body io.ReadCloser) {
	watchdog := watchIdle(ctx, c.clk.NewTimer, body)
	defer watchdog.stop()
	dec := newSSEDecoder(watchdog)
	for {
		ev, err := dec.next()
		if err != nil && ctx.Err() == nil {
			c.markDropped(&domain.SourceDownError{Op: c.op(), Err: watchdog.cause(err)})
		}
		if err != nil {
			return
		}
		if !c.emit(ctx, ev) {
			return
		}
	}
}

func (c *Consumer) emit(ctx context.Context, ev domain.Event) bool {
	c.events.Push(ev)
	return ctx.Err() == nil
}

func (c *Consumer) Dropped() int { return c.events.Dropped() }

func (c *Consumer) Drain() []domain.Event { return c.events.Drain() }

func (c *Consumer) connect(ctx context.Context) (*http.Response, error) {
	reqURL := c.base.JoinPath(c.path).String()
	req, err := bearerRequest(ctx, c.tokens, reqURL, "text/event-stream")
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, &domain.SourceDownError{Op: c.op(), Err: err}
	}
	if resp == nil {
		return nil, &domain.SourceDownError{Op: c.op(), Err: errors.New("nil response")}
	}
	if resp.StatusCode != http.StatusOK {
		return nil, c.rejectStatus(resp, presentedToken(req))
	}
	return resp, nil
}

func (c *Consumer) rejectStatus(resp *http.Response, presented string) error {
	defer func() { _ = resp.Body.Close() }()
	invalidateOn401(c.tokens, resp.StatusCode, presented)
	snippet, _ := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
	return &domain.APIError{Op: c.op(), StatusCode: resp.StatusCode, Body: strings.TrimSpace(string(snippet))}
}

func (c *Consumer) wait(ctx context.Context, attempt int) error {
	return sleepThroughOutage(ctx, c.backoff.Backoff(attempt), &c.outage, &c.health)
}

func (c *Consumer) op() string { return "GET " + c.path }

func (c *Consumer) markFailed(err error) {
	c.health.publish(c.outage.status(), err)
}

func (c *Consumer) markDropped(err error) {
	c.health.publish(c.outage.dropped(), err)
}

func (c *Consumer) markUp() {
	c.outage.connected()
	c.health.publish(domain.StatusUp, nil)
}
