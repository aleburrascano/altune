package httpserver_test

import (
	"altune/api/shared/apierror"
	"altune/api/shared/httpserver"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"
)

const (
	fuzzDefault = 7
	fuzzLow     = 1
	fuzzHigh    = 10
)

func FuzzQueryInt(f *testing.F) {
	for _, seed := range []string{"abc", "1.5", "-5", "0", "", "99999999999999999999", " 1", "1e3", "+1", "0x10", "1", "10", "11", "7", "-0", "1_0", "\x00", "１"} {
		f.Add(seed)
	}
	code := apierror.CodeDiscoveryInvalidParam
	f.Fuzz(func(t *testing.T, raw string) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/x?"+"n="+url.QueryEscape(raw), nil)

		got, ok := httpserver.QueryInt(rec, req, "n", fuzzDefault, fuzzLow, fuzzHigh, code)

		if ok {
			requireAcceptedInt(t, raw, got)
			return
		}
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("QueryInt(%q) rejected with status %d, want 400", raw, rec.Code)
		}
		if p := decodeProblem(t, rec); p.Code != code.String() || p.Detail == "" {
			t.Fatalf("QueryInt(%q) problem = %+v, want code %s and a detail", raw, p, code)
		}
	})
}

func requireAcceptedInt(t *testing.T, raw string, got int) {
	t.Helper()
	if got < fuzzLow || got > fuzzHigh {
		t.Fatalf("QueryInt(%q) accepted %d, outside [%d, %d]", raw, got, fuzzLow, fuzzHigh)
	}
	want := fuzzDefault
	var err error
	if raw != "" {
		want, err = strconv.Atoi(raw)
	}
	if err != nil || want != got {
		t.Fatalf("QueryInt(%q) accepted %d, but the text reads as %d with error %v: a silent default or a guess", raw, got, want, err)
	}
}
