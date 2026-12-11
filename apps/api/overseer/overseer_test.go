package overseer_test

import (
	"altune/api/overseer"
	"altune/api/overseer/internal/adapters/env"
	"altune/api/shared/clock"
	"altune/api/shared/timingtest"
	"context"
	"fmt"
	"net"
	"net/http"
	"path/filepath"
	"testing"
	"time"
)

const (
	serveWait = 5 * time.Second
	stopWait  = 10 * time.Second
)

var httpClient = &http.Client{Timeout: 2 * time.Second}

func freePort(t *testing.T) int {
	t.Helper()
	l := timingtest.Listen(t)
	port := l.Addr().(*net.TCPAddr).Port
	if err := l.Close(); err != nil {
		t.Fatalf("release the probe port: %v", err)
	}
	return port
}

func health(ctx context.Context, url string) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return false
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return false
	}
	return resp.Body.Close() == nil
}

func TestRunReturnsNilWhenItsContextIsCancelledAfterServing(t *testing.T) {
	port := freePort(t)
	cfg := &env.Config{
		Host:                 "127.0.0.1",
		Port:                 port,
		OwnerUserID:          "owner-sub",
		AuthURL:              "https://x.auth.test",
		AuthJWKSURL:          "https://x.auth.test/jwks",
		TickInterval:         time.Hour,
		BucketTimeout:        time.Second,
		ShutdownBudget:       serveWait,
		HistoryPath:          filepath.Join(t.TempDir(), "history.db"),
		HistorySchemaTimeout: time.Minute,
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	app := overseer.New(ctx, overseer.Deps{
		Config:    cfg,
		Getenv:    func(string) string { return "" },
		Now:       clock.Now,
		NewTicker: clock.NewTicker,
		NewTimer:  clock.NewTimer,
	})
	done := make(chan error, 1)
	go func() { done <- app.Run(ctx) }()

	url := fmt.Sprintf("http://127.0.0.1:%d/health", port)
	if !timingtest.Within(serveWait, func() bool { return health(ctx, url) }) {
		t.Fatalf("the app did not answer /health within %v", serveWait)
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run after a clean shutdown returned %v, want nil", err)
		}
	case <-timingtest.After(stopWait):
		t.Fatalf("Run did not return within %v of its context being cancelled", stopWait)
	}
}
