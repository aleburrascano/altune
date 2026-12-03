package goapi_test

import (
	"altune/go-api/internal/overseer/internal/adapters/goapi"
	"altune/go-api/internal/overseer/internal/domain"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func serveFrames(t *testing.T, frames string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, frames)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestDrainPendingTakesAConsumersOwnDrainNotTheChannelItIsHanded(t *testing.T) {
	url := serveFrames(t, "data: {\"type\":\"streamed\",\"subject\":\"1\"}\n\ndata: {\"type\":\"streamed\",\"subject\":\"2\"}\n\n")
	c, err := goapi.NewConsumer(url, domain.StaticTokenSource("op-token"), testClock(), fixedBackoff(time.Hour), goapi.StreamSettings{})
	if err != nil {
		t.Fatalf("NewConsumer: %v", err)
	}
	stop := startConsumer(t, c)
	defer stop()
	waitUntil(t, func() bool { return len(c.Events()) == 2 }, "both frames to be buffered")

	got := c.Drain()

	if len(got) != 2 || got[0].Subject != "1" || got[1].Subject != "2" {
		t.Fatalf("Drain() = %+v, want the consumer's two buffered events", got)
	}
	if left := len(c.Events()); left != 0 {
		t.Fatalf("%d events left in the consumer after DrainPending, want none", left)
	}
}

func TestDrainPendingTakesALogsConsumersOwnDrainNotTheChannelItIsHanded(t *testing.T) {
	url := serveFrames(t, "data: {\"level\":\"INFO\",\"msg\":\"one\"}\n\ndata: {\"level\":\"WARN\",\"msg\":\"two\"}\n\n")
	c, err := goapi.NewLogsConsumer(url, domain.StaticTokenSource("op-token"), testClock(), fixedBackoff(time.Hour), goapi.StreamSettings{})
	if err != nil {
		t.Fatalf("NewLogsConsumer: %v", err)
	}
	stop := startConsumer(t, c)
	defer stop()
	waitUntil(t, func() bool { return len(c.Records()) == 2 }, "both records to be buffered")

	got := c.Drain()

	if len(got) != 2 || got[0].Message != "one" || got[1].Message != "two" {
		t.Fatalf("Drain() = %+v, want the consumer's two buffered records", got)
	}
	if left := len(c.Records()); left != 0 {
		t.Fatalf("%d records left in the logs consumer after DrainPending, want none", left)
	}
}
