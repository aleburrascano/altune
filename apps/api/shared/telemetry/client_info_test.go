package telemetry_test

import (
	"altune/api/shared/telemetry"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"unicode/utf8"
)

func clientOf(t *testing.T, platform, version string) telemetry.ClientInfo {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	req.Header[telemetry.PlatformHeader] = []string{platform}
	req.Header[telemetry.AppVersionHeader] = []string{version}
	return telemetry.ClientOf(req)
}

func TestClientOf_ReadsAndNormalisesBothHeaders(t *testing.T) {
	got := clientOf(t, " Web ", " abc123def456/1.4.0 · update 1a2b3c4d ")
	if got.Platform != "web" || got.AppVersion != "abc123def456/1.4.0 · update 1a2b3c4d" {
		t.Errorf("ClientOf = %+v, want platform web and the trimmed version", got)
	}
}

func TestClientOf_RefusesWhatCouldNotBeAPlatformName(t *testing.T) {
	for _, bad := range []string{"", "i os", "ios;drop", strings.Repeat("a", 33), "ïos"} {
		if got := clientOf(t, bad, "1").Platform; got != "" {
			t.Errorf("platform %q -> %q, want empty", bad, got)
		}
	}
}

func TestClientOf_BoundsTheVersionAndKeepsItValidUTF8(t *testing.T) {
	long := strings.Repeat("é", 100)
	got := clientOf(t, "ios", long).AppVersion
	if len(got) > 64 || !utf8.ValidString(got) || got == "" {
		t.Errorf("version %q (%d bytes), want a non-empty valid UTF-8 prefix of at most 64 bytes", got, len(got))
	}
	if v := clientOf(t, "ios", "1.\x00\n2").AppVersion; v != "1.2" {
		t.Errorf("control characters kept: %q", v)
	}
	if v := clientOf(t, "ios", "\xff\xfe").AppVersion; v != "" {
		t.Errorf("invalid UTF-8 kept: %q", v)
	}
}
