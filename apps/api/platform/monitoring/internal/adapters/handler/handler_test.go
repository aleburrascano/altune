package handler_test

import (
	"altune/api/platform/monitoring/internal/adapters/handler"
	"altune/api/shared/clock"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

func TestRegister_TheDiscographyQualityReadIsRetired(t *testing.T) {
	r := chi.NewRouter()
	handler.NewObserveHandler(handler.Deps{Now: clock.Now, NewTicker: clock.NewTicker}).Register(r)

	for _, path := range []string{"/quality/discography", "/quality/discography?by=provider&window_days=7"} {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
		if rec.Code != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404: the old search's merge was its only source", path, rec.Code)
		}
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/slos", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /slos = %d, want 200, so the router under test serves the observe reads", rec.Code)
	}
}
