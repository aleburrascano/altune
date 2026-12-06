package httpserver_test

import (
	"altune/api/shared/apierror"
	"altune/api/shared/httpserver"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

const versionHeader = "X-Altune-App-Version"

func codeSentTo(t *testing.T, spelling httpserver.CodeSpelling, header string, code apierror.Code) httpserver.Problem {
	t.Helper()
	handler := spelling.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		httpserver.HandleServiceError(w, r, apierror.NewError(code, "x"))
	}))
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	if header != "" {
		req.Header.Set(versionHeader, header)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	var p httpserver.Problem
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
		t.Fatalf("decode problem: %v", err)
	}
	return p
}

func TestCodeSpelling_SendsTheCurrentNameOnlyFromTheMinimumVersionUp(t *testing.T) {
	spelling, err := httpserver.NewCodeSpelling(versionHeader, "2.3.0")
	if err != nil {
		t.Fatalf("NewCodeSpelling: %v", err)
	}
	tests := []struct {
		name    string
		header  string
		current bool
	}{
		{"installed 2.2.6 keeps the old name", "0123456789ab/2.2.6 · update 1a2b3c4d", false},
		{"exactly the minimum", "0123456789ab/2.3.0", true},
		{"above the minimum", "0123456789ab/2.10.1 · update 1a2b3c4d", true},
		{"a higher major with lower parts", "0123456789ab/3.0.0", true},
		{"compares numbers, not text", "0123456789ab/2.20.0", true},
		{"dev build", "dev/dev", false},
		{"no header", "", false},
		{"no commit part", "2.9.9", false},
		{"two-part version", "0123456789ab/2.9", false},
		{"suffix on the version", "0123456789ab/2.9.0-beta", false},
		{"negative part", "0123456789ab/2.-1.0", false},
		{"an oversized part cannot overflow its way above the minimum", "0123456789ab/99999999999999999999.0.0", false},
		{"empty part", "0123456789ab/2..0", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p := codeSentTo(t, spelling, tc.header, apierror.CodeDiscoveryRateLimited)

			want := "discovery.rate_limited"
			if tc.current {
				want = "search.rate_limited"
			}
			if p.Code != want {
				t.Errorf("code = %q, want %q", p.Code, want)
			}
			if p.Type != "urn:altune:problem:"+want {
				t.Errorf("type = %q, want it to follow the code %q", p.Type, want)
			}
		})
	}
}

func TestCodeSpelling_LeavesCodesThatWereNeverRenamedAlone(t *testing.T) {
	spelling, err := httpserver.NewCodeSpelling(versionHeader, "2.3.0")
	if err != nil {
		t.Fatalf("NewCodeSpelling: %v", err)
	}

	p := codeSentTo(t, spelling, "0123456789ab/9.0.0", apierror.CodeRequestInvalid)

	if p.Code != "request.invalid_body" {
		t.Errorf("code = %q, want request.invalid_body", p.Code)
	}
}

func TestCodeSpelling_UnsetNeverSendsTheCurrentName(t *testing.T) {
	spelling, err := httpserver.NewCodeSpelling(versionHeader, "")
	if err != nil {
		t.Fatalf("NewCodeSpelling: %v", err)
	}

	p := codeSentTo(t, spelling, "0123456789ab/99.0.0", apierror.CodeCatalogTrackNotFound)

	if p.Code != "catalog.track_not_found" {
		t.Errorf("code = %q, want the old name while the switch is off", p.Code)
	}
}

func TestNewCodeSpelling_RefusesAMalformedMinimumAtStartup(t *testing.T) {
	for _, minimum := range []string{"2.3", "v2.3.0", "2.3.0-rc1", "latest", "2.3.x", "-1.0.0"} {
		if _, err := httpserver.NewCodeSpelling(versionHeader, minimum); err == nil {
			t.Errorf("NewCodeSpelling(%q) accepted a minimum that is not MAJOR.MINOR.PATCH", minimum)
		}
	}
}
