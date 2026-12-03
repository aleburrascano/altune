package goapi_test

import (
	"altune/go-api/internal/overseer/internal/adapters/goapi"
	"altune/go-api/internal/overseer/internal/domain"
	"altune/go-api/internal/shared/timingtest"
	"context"
	"errors"
	"io"
	"net/http"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

const (
	reconnectGrace    = 10 * time.Second
	streamIdleTimeout = 60 * time.Second
	reasonConnecting  = "connecting"
)

type fixedBackoff time.Duration

func (b fixedBackoff) Backoff(int) time.Duration { return time.Duration(b) }

func startConsumer(t *testing.T, c streamConsumer) func() {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = c.Run(ctx)
	}()
	return func() {
		cancel()
		<-done
	}
}

func waitUntil(t *testing.T, cond func() bool, what string) {
	t.Helper()
	timingtest.Until(t, 5*time.Second, what, cond)
}

type pipeTransport struct {
	mu       sync.Mutex
	dials    int
	refusing bool
	hangUp   bool
	writers  []*io.PipeWriter
}

func (p *pipeTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.dials++
	if p.refusing {
		return nil, errors.New("dial tcp: connection refused")
	}
	if p.hangUp {
		return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody, Request: req}, nil
	}
	body, writer := io.Pipe()
	p.writers = append(p.writers, writer)
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": {"text/event-stream"}},
		Body:       body,
		Request:    req,
	}, nil
}

func (p *pipeTransport) refuse(refusing bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.refusing = refusing
}

func (p *pipeTransport) acceptThenHangUp() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.hangUp = true
}

func (p *pipeTransport) dialCount() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.dials
}

func (p *pipeTransport) latestStream() *io.PipeWriter {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.writers[len(p.writers)-1]
}

type streamConsumer interface {
	Run(ctx context.Context) error
	Status() domain.Status
	LastError() error
	Health() (domain.Status, error)
}

type consumerCase struct {
	name  string
	build func(t *testing.T, transport *pipeTransport) streamConsumer
}

func streamConsumerCases() []consumerCase {
	return []consumerCase{
		{"events", func(t *testing.T, transport *pipeTransport) streamConsumer {
			t.Helper()
			c, err := goapi.NewConsumer("https://api.altune.test", domain.StaticTokenSource("op-token"), testClock(), goapi.DefaultBackoff(), goapi.StreamSettings{HTTPClient: &http.Client{Transport: transport}})
			if err != nil {
				t.Fatalf("NewConsumer: %v", err)
			}
			return c
		}},
		{"logs", func(t *testing.T, transport *pipeTransport) streamConsumer {
			t.Helper()
			c, err := goapi.NewLogsConsumer("https://api.altune.test", domain.StaticTokenSource("op-token"), testClock(), goapi.DefaultBackoff(), goapi.StreamSettings{HTTPClient: &http.Client{Transport: transport}})
			if err != nil {
				t.Fatalf("NewLogsConsumer: %v", err)
			}
			return c
		}},
	}
}

func runStreamConsumer(t *testing.T, c streamConsumer) func() {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = c.Run(ctx)
	}()
	synctest.Wait()
	if got := c.Status(); got != domain.StatusUp {
		t.Fatalf("status after first connect = %v, want up", got)
	}
	return func() {
		cancel()
		<-done
	}
}

func streamPanelReason(c streamConsumer) string {
	return c.Status().PanelReason(domain.Classify(c.LastError()))
}

func startStreamCase(t *testing.T, tc consumerCase) (*pipeTransport, streamConsumer, func()) {
	t.Helper()
	transport := &pipeTransport{}
	c := tc.build(t, transport)
	return transport, c, runStreamConsumer(t, c)
}

func requireStatus(t *testing.T, c streamConsumer, want domain.Status, when string) {
	t.Helper()
	if got := c.Status(); got != want {
		t.Fatalf("%s: status %v, want %v", when, got, want)
	}
}

func requireStatusReason(t *testing.T, when string, gotStatus domain.Status, gotReason string, wantStatus domain.Status, wantReason string) {
	t.Helper()
	if gotStatus != wantStatus || gotReason != wantReason {
		t.Fatalf("%s: status %v reason %q, want %v/%q", when, gotStatus, gotReason, wantStatus, wantReason)
	}
}

func requirePanelState(t *testing.T, c streamConsumer, want string) {
	t.Helper()
	if got := c.Status().PanelState(); got != want {
		t.Fatalf("panel state = %q, want %s", got, want)
	}
}

func requireDials(t *testing.T, transport *pipeTransport, c streamConsumer, wantDials int, wantStatus domain.Status, when string) {
	t.Helper()
	if dials := transport.dialCount(); dials != wantDials || c.Status() != wantStatus {
		t.Fatalf("%s: dials %d status %v, want %d/%v", when, dials, c.Status(), wantDials, wantStatus)
	}
}

func requireRedialling(t *testing.T, transport *pipeTransport) {
	t.Helper()
	if transport.dialCount() < 3 {
		t.Fatalf("dials = %d, want reconnect attempts during the outage", transport.dialCount())
	}
}

func requireClosedByWatchdog(t *testing.T, silent *io.PipeWriter) {
	t.Helper()
	if _, err := silent.Write([]byte(": late\n")); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("write to the silent stream = %v, want it closed by the watchdog", err)
	}
}

func requireIdleReconnecting(t *testing.T, c streamConsumer) {
	t.Helper()
	got, err := c.Status(), c.LastError()
	if got != domain.StatusConnecting || !errors.Is(err, goapi.ErrStreamIdle) {
		t.Fatalf("after the idle timeout: status %v lastErr %v, want connecting/%v", got, err, goapi.ErrStreamIdle)
	}
}

func writeKeepalive(t *testing.T, stream *io.PipeWriter) {
	t.Helper()
	if _, err := stream.Write([]byte(": keepalive\n\n")); err != nil {
		t.Fatalf("keepalive write: %v", err)
	}
}

func TestStreamDropReportsConnectingUntilReconnectedNeverSourceDown(t *testing.T) {
	for _, tc := range streamConsumerCases() {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				transport, c, stop := startStreamCase(t, tc)
				defer stop()

				transport.refuse(true)
				_ = transport.latestStream().Close()
				synctest.Wait()
				requireStatusReason(t, "right after the drop", c.Status(), streamPanelReason(c), domain.StatusConnecting, reasonConnecting)

				for elapsed := time.Duration(0); elapsed < 8*time.Second; elapsed += 100 * time.Millisecond {
					time.Sleep(100 * time.Millisecond)
					synctest.Wait()
					requireStatus(t, c, domain.StatusConnecting, elapsed.String()+" into refused reconnects")
				}
				requireRedialling(t, transport)

				transport.refuse(false)
				time.Sleep(10 * time.Second)
				synctest.Wait()
				requireStatusReason(t, "after go-api returns", c.Status(), streamPanelReason(c), domain.StatusUp, "")
				requirePanelState(t, c, "live")
			})
		})
	}
}

func TestStreamReconnectsFailingPastGraceReportDown(t *testing.T) {
	for _, tc := range streamConsumerCases() {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				transport, c, stop := startStreamCase(t, tc)
				defer stop()

				transport.refuse(true)
				_ = transport.latestStream().Close()
				time.Sleep(reconnectGrace - time.Second)
				synctest.Wait()
				requireStatus(t, c, domain.StatusConnecting, "inside the grace window")

				time.Sleep(20 * time.Second)
				synctest.Wait()
				requireStatusReason(t, "after reconnects failed past the grace", c.Status(), streamPanelReason(c), domain.StatusDown, domain.ReasonDown)
				requirePanelState(t, c, "source_down")
			})
		})
	}
}

func TestSilentStreamIsClosedAndRedialledAfterIdleTimeout(t *testing.T) {
	for _, tc := range streamConsumerCases() {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				transport, c, stop := startStreamCase(t, tc)
				defer stop()
				silent := transport.latestStream()

				time.Sleep(streamIdleTimeout - time.Second)
				synctest.Wait()
				requireDials(t, transport, c, 1, domain.StatusUp, "before the idle timeout")

				time.Sleep(time.Second + 100*time.Millisecond)
				synctest.Wait()
				requireClosedByWatchdog(t, silent)
				requireIdleReconnecting(t, c)

				time.Sleep(time.Second)
				synctest.Wait()
				requireDials(t, transport, c, 2, domain.StatusUp, "after redial")
			})
		})
	}
}

func TestKeepaliveCommentsKeepAStreamAlivePastIdleTimeout(t *testing.T) {
	for _, tc := range streamConsumerCases() {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				transport, c, stop := startStreamCase(t, tc)
				defer stop()
				stream := transport.latestStream()

				for range 6 {
					time.Sleep(25 * time.Second)
					writeKeepalive(t, stream)
				}
				synctest.Wait()

				requireDials(t, transport, c, 1, domain.StatusUp, "after 150s of keepalives only")
			})
		})
	}
}

func TestStreamThatDiesOnEveryReconnectReportsDownPastGrace(t *testing.T) {
	for _, tc := range streamConsumerCases() {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				transport, c, stop := startStreamCase(t, tc)
				defer stop()

				transport.acceptThenHangUp()
				_ = transport.latestStream().Close()
				time.Sleep(reconnectGrace - time.Second)
				synctest.Wait()
				requireStatus(t, c, domain.StatusConnecting, "inside the grace window")

				time.Sleep(20 * time.Second)
				synctest.Wait()
				requireStatusReason(t, "after every reconnect died for 20s", c.Status(), domain.Classify(c.LastError()), domain.StatusDown, domain.ReasonDown)
			})
		})
	}
}

const redialBackoff = 30 * time.Second

func newEventsConsumerWithRedial(t *testing.T, transport *pipeTransport) streamConsumer {
	t.Helper()
	c, err := goapi.NewConsumer("https://api.altune.test", domain.StaticTokenSource("op-token"), testClock(), fixedBackoff(redialBackoff), goapi.StreamSettings{HTTPClient: &http.Client{Transport: transport}})
	if err != nil {
		t.Fatalf("NewConsumer: %v", err)
	}
	return c
}

func newLogsConsumerWithRedial(t *testing.T, transport *pipeTransport) streamConsumer {
	t.Helper()
	c, err := goapi.NewLogsConsumer("https://api.altune.test", domain.StaticTokenSource("op-token"), testClock(), fixedBackoff(redialBackoff), goapi.StreamSettings{HTTPClient: &http.Client{Transport: transport}})
	if err != nil {
		t.Fatalf("NewLogsConsumer: %v", err)
	}
	return c
}

func TestOutageLongerThanGraceReportsDownBeforeTheNextRedial(t *testing.T) {
	builds := map[string]func(t *testing.T, transport *pipeTransport) streamConsumer{
		"events": newEventsConsumerWithRedial,
		"logs":   newLogsConsumerWithRedial,
	}
	for name, build := range builds {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				transport := &pipeTransport{}
				c := build(t, transport)
				stop := runStreamConsumer(t, c)
				defer stop()

				transport.refuse(true)
				_ = transport.latestStream().Close()
				time.Sleep(reconnectGrace - time.Second)
				synctest.Wait()
				requireStatus(t, c, domain.StatusConnecting, "inside the grace window")

				time.Sleep(2 * time.Second)
				synctest.Wait()
				requireDials(t, transport, c, 1, domain.StatusDown, "past the grace under a "+redialBackoff.String()+" backoff")
				status, reason := domain.StreamStatus(c)
				requireStatusReason(t, "past the grace with no redial", status, reason, domain.StatusDown, domain.ReasonDown)
			})
		})
	}
}
