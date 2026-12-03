package handler_test

import (
	"altune/go-api/internal/platform/monitoring/internal/adapters/handler"
	"altune/go-api/internal/platform/monitoring/internal/domain"
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"
)

type fakeClientSLI struct {
	counts   domain.ClientSLICounts
	err      error
	gotSince time.Time
	gotUntil time.Time
	called   bool
}

func (f *fakeClientSLI) ClientSLI(_ context.Context, since, until time.Time) (domain.ClientSLICounts, error) {
	f.called = true
	f.gotSince, f.gotUntil = since, until
	return f.counts, f.err
}

const (
	sliSinceMs = "1796205600000"
	sliUntilMs = "1796205660000"
)

func TestContract_ClientSLIMatchesFixture(t *testing.T) {
	reader := &fakeClientSLI{counts: domain.ClientSLICounts{PlayAttempt: 40, PlayOK: 38, SignInOK: 12, AuthFailed: 3}}

	rec := serveRead(t, handler.Deps{ClientSLI: reader}, "/slis/client?since_ms="+sliSinceMs+"&until_ms="+sliUntilMs)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	assertMatchesFixture(t, "observe_slis_client.json", rec.Body.Bytes())
	if reader.gotSince.UnixMilli() != 1796205600000 || reader.gotUntil.UnixMilli() != 1796205660000 {
		t.Errorf("window read = [%v, %v), want the requested one", reader.gotSince, reader.gotUntil)
	}
}

func TestClientSLI_RefusesABadWindowWithoutReadingAnything(t *testing.T) {
	cases := map[string]string{
		"no since":            "/slis/client",
		"since not a number":  "/slis/client?since_ms=yesterday&until_ms=" + sliUntilMs,
		"until not a number":  "/slis/client?since_ms=" + sliSinceMs + "&until_ms=soon",
		"until before since":  "/slis/client?since_ms=" + sliUntilMs + "&until_ms=" + sliSinceMs,
		"empty window":        "/slis/client?since_ms=" + sliSinceMs + "&until_ms=" + sliSinceMs,
		"more than a day":     "/slis/client?since_ms=" + sliSinceMs + "&until_ms=1796292100000",
		"negative since":      "/slis/client?since_ms=-5&until_ms=" + sliUntilMs,
		"absurdly large time": "/slis/client?since_ms=99999999999999999&until_ms=" + sliUntilMs,
	}
	for name, path := range cases {
		t.Run(name, func(t *testing.T) {
			reader := &fakeClientSLI{}

			rec := serveRead(t, handler.Deps{ClientSLI: reader}, path)

			if rec.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want 400 (body %s)", rec.Code, rec.Body.String())
			}
			if !strings.Contains(rec.Body.String(), `"code":"discovery.invalid_param"`) {
				t.Errorf("body = %s, want the invalid_param code", rec.Body.String())
			}
			if reader.called {
				t.Error("the reader was called for a refused window")
			}
		})
	}
}

func TestClientSLI_ReportsASourceFailureAndAnAbsentSourceAsEmpty(t *testing.T) {
	failing := &fakeClientSLI{err: errors.New("db down")}

	rec := serveRead(t, handler.Deps{ClientSLI: failing}, "/slis/client?since_ms="+sliSinceMs+"&until_ms="+sliUntilMs)
	if rec.Code < http.StatusInternalServerError {
		t.Errorf("failing source: status = %d, want a 5xx (body %s)", rec.Code, rec.Body.String())
	}

	rec = serveRead(t, handler.Deps{}, "/slis/client?since_ms="+sliSinceMs+"&until_ms="+sliUntilMs)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"play_attempt":0`) {
		t.Errorf("absent source: status = %d body = %s, want 200 with zero counts", rec.Code, rec.Body.String())
	}
}
