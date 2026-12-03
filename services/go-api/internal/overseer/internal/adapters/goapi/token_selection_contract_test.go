package goapi_test

import (
	"altune/go-api/internal/overseer/internal/adapters/goapi"
	"altune/go-api/internal/overseer/internal/domain"
	"altune/go-api/internal/shared/clock"
	"errors"
	"path/filepath"
	"testing"
)

const (
	envSupabaseURL                = "OVERSEER_SUPABASE_URL"
	envSupabaseAnon               = "OVERSEER_SUPABASE_ANON_KEY"
	envReadOnlyRefreshToken       = "OVERSEER_GOAPI_READONLY_REFRESH_TOKEN"
	envReadOnlyRefreshFile        = "OVERSEER_GOAPI_READONLY_REFRESH_TOKEN_FILE"
	envReadOnlyToken              = "OVERSEER_GOAPI_READONLY_TOKEN"
	envReadOnlyEmail              = "OVERSEER_GOAPI_READONLY_EMAIL"
	envReadOnlyPassword           = "OVERSEER_GOAPI_READONLY_PASSWORD"
	envLegacyOperatorRefreshToken = "OVERSEER_GOAPI_REFRESH_TOKEN"
	envLegacyOperatorToken        = "OVERSEER_GOAPI_TOKEN"
)

func isNullSource(t *testing.T, src domain.TokenSource) bool {
	t.Helper()
	switch src.(type) {
	case *goapi.RefreshingTokenSource, domain.StaticTokenSource:
		return false
	}
	_, err := src.Token(t.Context())
	return errors.Is(err, domain.ErrNoToken)
}

func TestSelectTokenSource(t *testing.T) {
	persistPath := filepath.Join(t.TempDir(), "refresh_token")
	refreshEnv := func(k string) string {
		switch k {
		case envSupabaseURL:
			return "https://ref.supabase.co"
		case envSupabaseAnon:
			return "anon"
		case envReadOnlyRefreshToken:
			return "refresh"
		case envReadOnlyRefreshFile:
			return persistPath
		default:
			return ""
		}
	}
	if _, ok := selectSource(t, refreshEnv).(*goapi.RefreshingTokenSource); !ok {
		t.Fatal("all refresh vars set should select RefreshingTokenSource")
	}

	staticEnv := func(k string) string {
		if k == envReadOnlyToken {
			return "static-readonly-token"
		}
		return ""
	}
	if got, ok := selectSource(t, staticEnv).(domain.StaticTokenSource); !ok || string(got) != "static-readonly-token" {
		t.Fatalf("only static token set should select StaticTokenSource, got %T", selectSource(t, staticEnv))
	}

	if src := selectSource(t, func(string) string { return "" }); !isNullSource(t, src) {
		t.Fatalf("no vars set should select the null source, got %T", src)
	}

	badURLEnv := func(k string) string {
		switch k {
		case envSupabaseURL:
			return "://bad url"
		case envSupabaseAnon:
			return "anon"
		case envReadOnlyRefreshToken:
			return "refresh"
		default:
			return ""
		}
	}
	if src := selectSource(t, badURLEnv); !isNullSource(t, src) {
		t.Fatalf("refresh vars set but malformed URL should fail closed to the null source, got %T", src)
	}
}

func TestSelectTokenSource_NoOperatorFallback(t *testing.T) {
	operatorEnv := func(k string) string {
		switch k {
		case envSupabaseURL:
			return "https://ref.supabase.co"
		case envSupabaseAnon:
			return "anon"
		case envLegacyOperatorRefreshToken:
			return "operator-refresh"
		case envLegacyOperatorToken:
			return "operator-bearer"
		default:
			return ""
		}
	}
	if src := selectSource(t, operatorEnv); !isNullSource(t, src) {
		t.Fatalf("operator credentials must not be adopted, got %T", src)
	}
}

func TestRefreshTokenPathIsPrincipalScoped(t *testing.T) {
	const operatorPath = "/var/lib/overseer/refresh_token"

	if got := goapi.RefreshTokenPath(func(string) string { return "" }); got == operatorPath {
		t.Fatalf("default persistence path = %q, the operator's own file", got)
	}
	override := func(k string) string {
		if k == envReadOnlyRefreshFile {
			return "/tmp/overseer-readonly-token"
		}
		return ""
	}
	if got := goapi.RefreshTokenPath(override); got != "/tmp/overseer-readonly-token" {
		t.Errorf("path override ignored: got %q", got)
	}
}

func TestNullTokenSourceFailsClosed(t *testing.T) {
	_, err := selectSource(t, func(string) string { return "" }).Token(t.Context())
	if !errors.Is(err, domain.ErrNoToken) {
		t.Fatalf("null source error = %v, want ErrNoToken", err)
	}
}

func TestSelectTokenSourceRefreshesWithCredentialsAndNoSeed(t *testing.T) {
	persistPath := rtsTokenFile(t).Path
	credentialsEnv := func(k string) string {
		switch k {
		case envSupabaseURL:
			return "https://ref.supabase.co"
		case envSupabaseAnon:
			return "anon"
		case envReadOnlyEmail:
			return pgEmail
		case envReadOnlyPassword:
			return pgPassword
		case envReadOnlyRefreshFile:
			return persistPath
		default:
			return ""
		}
	}
	src, ok := selectSource(t, credentialsEnv).(*goapi.RefreshingTokenSource)
	if !ok {
		t.Fatalf("credentials without a seed should select RefreshingTokenSource, got %T", selectSource(t, credentialsEnv))
	}
	if !src.Health().PasswordGrant {
		t.Fatal("SelectTokenSource did not pass the password grant to the source")
	}

	halfEnv := func(k string) string {
		if k == envReadOnlyPassword {
			return ""
		}
		return credentialsEnv(k)
	}
	if !isNullSource(t, selectSource(t, halfEnv)) {
		t.Fatal("an email without a password and no seed must stay source-down")
	}
}

func selectSource(t *testing.T, getenv func(string) string) domain.TokenSource {
	t.Helper()
	return goapi.SelectTokenSource(t.Context(), getenv, goapi.Clock{Now: clock.Now, NewTimer: clock.NewTimer}).Source
}
