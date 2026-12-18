package savedlink_test

import (
	"altune/api/download/internal/adapters/savedlink"
	"altune/api/platform/outbound"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestHTTPPageReader_ReadsAPageButRefusesARedirect(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/hop" {
			http.Redirect(w, r, "http://169.254.169.254/latest", http.StatusFound)
			return
		}
		_, _ = w.Write([]byte("page body"))
	}))
	t.Cleanup(srv.Close)
	reader := savedlink.NewHTTPPageReader(srv.Client().Transport, time.Second)

	body, err := reader.ReadPage(t.Context(), srv.URL+"/f/x")
	if err != nil || string(body) != "page body" {
		t.Fatalf("ReadPage = %q, %v", body, err)
	}
	if _, err := reader.ReadPage(t.Context(), srv.URL+"/hop"); err == nil || !strings.Contains(err.Error(), "redirected") {
		t.Errorf("ReadPage followed a redirect, err = %v", err)
	}
}

func TestHTTPPageReader_RefusesAPagePastItsCapInsteadOfParsingItsStart(t *testing.T) {
	const pageCap = 1 << 20
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(strings.Repeat("x", pageCap+1)))
	}))
	t.Cleanup(srv.Close)
	reader := savedlink.NewHTTPPageReader(srv.Client().Transport, time.Second)

	if body, err := reader.ReadPage(t.Context(), srv.URL+"/f/x"); !errors.Is(err, outbound.ErrBodyTooLarge) || body != nil {
		t.Fatalf("ReadPage = %d bytes, %v; want no page and ErrBodyTooLarge, since a cut page could hide its link", len(body), err)
	}
}
