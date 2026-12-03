package goapi_test

import (
	"altune/go-api/internal/overseer/internal/adapters/goapi"
	"altune/go-api/internal/overseer/internal/domain"
	"altune/go-api/internal/shared/timingtest"
	"context"
	"errors"
	"net/http"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

const (
	goAPIDialsPastGrace = 20
	goAPIFlipsToWatch   = 20000
)

type goAPISwitchBackoff struct {
	wait atomic.Int64
}

func (b *goAPISwitchBackoff) Backoff(int) time.Duration { return time.Duration(b.wait.Load()) }

type goAPIFlappingTransport struct {
	dials   atomic.Int64
	backoff *goAPISwitchBackoff
	tight   chan struct{}
}

func goAPINewFlappingTransport() *goAPIFlappingTransport {
	f := &goAPIFlappingTransport{backoff: &goAPISwitchBackoff{}, tight: make(chan struct{})}
	f.backoff.wait.Store(int64(time.Second))
	return f
}

func (f *goAPIFlappingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	n := f.dials.Add(1)
	if n == goAPIDialsPastGrace {
		f.backoff.wait.Store(0)
		close(f.tight)
	}
	if n%2 == 0 {
		return nil, errors.New("dial tcp: connection refused")
	}
	return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody, Request: req}, nil
}

func TestLogsStreamStatusNeverPairsAStatusWithTheWrongReason(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		transport := goAPINewFlappingTransport()
		c, err := goapi.NewLogsConsumer("https://api.altune.test", domain.StaticTokenSource("op-token"), testClock(), transport.backoff, goapi.StreamSettings{HTTPClient: &http.Client{Transport: transport}})
		if err != nil {
			t.Fatalf("NewLogsConsumer: %v", err)
		}
		ctx, cancel := context.WithCancel(t.Context())
		done := make(chan struct{})
		go func() {
			defer close(done)
			_ = c.Run(ctx)
		}()
		defer func() { cancel(); <-done }()
		<-transport.tight

		var mismatches, downs atomic.Int64
		readers := timingtest.NewGroup(t)
		for range 2 {
			readers.Go(t.Context(), func() {
				for transport.dials.Load() < goAPIDialsPastGrace+goAPIFlipsToWatch {
					status, reason := domain.StreamStatus(c)
					if status == domain.StatusDown {
						downs.Add(1)
					}
					if (status == domain.StatusUp) != (status.PanelReason(reason) == "") {
						mismatches.Add(1)
					}
				}
			})
		}
		readers.Wait()
		if n := mismatches.Load(); n > 0 {
			t.Fatalf("readers saw %d status/reason pairs that never coexisted", n)
		}
		if downs.Load() == 0 {
			t.Fatal("readers never saw the stream down; the flapping never left the grace window")
		}
	})
}
