package httpserver_test

import (
	"altune/api/shared/clock"
	"altune/api/shared/correlation"
	"altune/api/shared/httpserver"
	"altune/api/shared/logging"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestCorrelationID_SetsHeader(t *testing.T) {
	handler := httpserver.CorrelationID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	corrID := rec.Header().Get("X-Correlation-ID")
	if corrID == "" {
		t.Fatal("expected X-Correlation-ID header to be set, got empty")
	}
	if _, err := uuid.Parse(corrID); err != nil {
		t.Errorf("X-Correlation-ID = %q, want a minted UUID: %v", corrID, err)
	}
}

func TestCorrelationID_PropagatesInContext(t *testing.T) {
	var capturedID correlation.ID
	handler := httpserver.CorrelationID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedID = logging.CorrelationIDFromContext(r.Context())
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if capturedID.IsZero() {
		t.Fatal("expected correlation ID in context, got empty")
	}
	headerID := rec.Header().Get("X-Correlation-ID")
	if capturedID.String() != headerID {
		t.Errorf("context ID %q does not match header ID %q", capturedID, headerID)
	}
}

func TestCorrelationID_UniqueBetweenRequests(t *testing.T) {
	handler := httpserver.CorrelationID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	rec1 := httptest.NewRecorder()
	rec2 := httptest.NewRecorder()

	handler.ServeHTTP(rec1, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/a", nil))
	handler.ServeHTTP(rec2, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/b", nil))

	id1 := rec1.Header().Get("X-Correlation-ID")
	id2 := rec2.Header().Get("X-Correlation-ID")
	if id1 == id2 {
		t.Errorf("expected unique correlation IDs between requests, both are %q", id1)
	}
}

func TestGetCorrelationID_EmptyContext(t *testing.T) {
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/test", nil)

	id := logging.CorrelationIDFromContext(req.Context())

	if !id.IsZero() {
		t.Errorf("expected no id for context without correlation ID, got %q", id)
	}
}

func TestCorrelationID_AdoptsInboundHeader(t *testing.T) {
	ring := logging.CaptureRing(t, "info")

	const inbound = "trace-abc12345"
	var capturedID correlation.ID
	handler := httpserver.CorrelationID(httpserver.RequestLogger(clock.Now)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedID = logging.CorrelationIDFromContext(r.Context())
		w.WriteHeader(http.StatusOK)
	})))
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/test", nil)
	req.Header.Set("X-Correlation-ID", inbound)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if capturedID.String() != inbound {
		t.Errorf("context ID = %q, want inbound %q", capturedID, inbound)
	}
	if got := rec.Header().Get("X-Correlation-ID"); got != inbound {
		t.Errorf("response header = %q, want inbound %q", got, inbound)
	}
	sawComplete := false
	for _, r := range ring.Snapshot() {
		if r.Message != "request.complete" {
			continue
		}
		sawComplete = true
		if r.Attrs["corr_id"] != inbound {
			t.Errorf("log corr_id = %q, want inbound %q", r.Attrs["corr_id"], inbound)
		}
	}
	if !sawComplete {
		t.Fatal("expected request.complete log line so the corr_id assertion is meaningful")
	}
}

func TestCorrelationID_MintsWhenHeaderAbsent(t *testing.T) {
	handler := httpserver.CorrelationID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	id := rec.Header().Get("X-Correlation-ID")
	if _, err := uuid.Parse(id); err != nil {
		t.Errorf("minted id %q is not a UUID: %v", id, err)
	}
}

func TestCorrelationID_KeepsEveryIDAClientHasSent(t *testing.T) {
	cases := map[string]string{
		"the old 8-hex server id": "3fa85f64",
		"an Expo 16-hex id":       "0123456789abcdef",
		"a UUID":                  "3fa85f64-5717-4562-b3fc-2c963f66afa6",
		"a hand-named id":         "probe-1",
	}
	for name, inbound := range cases {
		t.Run(name, func(t *testing.T) {
			var seen correlation.ID
			handler := httpserver.CorrelationID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				seen = logging.CorrelationIDFromContext(r.Context())
			}))
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/test", nil)
			req.Header.Set("X-Correlation-ID", inbound)
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if got := rec.Header().Get("X-Correlation-ID"); got != inbound {
				t.Errorf("reply header = %q, want the client's %q echoed", got, inbound)
			}
			if seen.String() != inbound {
				t.Errorf("context id = %q, want %q", seen, inbound)
			}
		})
	}
}

func TestCorrelationID_ReplacesAnIDLongerThanTheLimit(t *testing.T) {
	handler := httpserver.CorrelationID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/test", nil)
	req.Header.Set("X-Correlation-ID", strings.Repeat("a", correlation.MaxLen+1))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if _, err := uuid.Parse(rec.Header().Get("X-Correlation-ID")); err != nil {
		t.Errorf("reply id %q for an over-long inbound id is not a minted UUID", rec.Header().Get("X-Correlation-ID"))
	}
}

func TestCorrelationID_MintsWhenHeaderMalformed(t *testing.T) {
	handler := httpserver.CorrelationID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/test", nil)
	req.Header.Set("X-Correlation-ID", "bad id\nwith spaces")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if got := rec.Header().Get("X-Correlation-ID"); got == "bad id\nwith spaces" {
		t.Errorf("expected a minted id for malformed inbound header, got %q", got)
	}
	if _, err := uuid.Parse(rec.Header().Get("X-Correlation-ID")); err != nil {
		t.Errorf("replacement id is not a minted UUID: %v", err)
	}
}
