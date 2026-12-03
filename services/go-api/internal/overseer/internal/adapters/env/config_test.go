package env_test

import (
	"altune/go-api/internal/overseer/internal/adapters/env"
	"altune/go-api/internal/shared/dbtest"
	"strings"
	"testing"
	"time"
)

func setEnv(t *testing.T, kv map[string]string) {
	t.Helper()
	for k, v := range kv {
		t.Setenv(k, v)
	}
}

const (
	ownerUserID = "00000000-0000-0000-0000-000000000001"
	supaURL     = "https://proj.supabase.co"
	anonKey     = "public-anon-key"
	jwtSecret   = "super-secret-hs256-signing-key-value"
)

func validEnv() map[string]string {
	return map[string]string{
		"OVERSEER_OWNER_USER_ID":     ownerUserID,
		"OVERSEER_SUPABASE_URL":      supaURL,
		"OVERSEER_SUPABASE_ANON_KEY": anonKey,
	}
}

func TestLoadRejectsMissingOwnerUserID(t *testing.T) {
	vars := validEnv()
	vars["OVERSEER_OWNER_USER_ID"] = ""
	setEnv(t, vars)
	if _, err := env.Load(dbtest.Getenv); err == nil {
		t.Fatal("expected error with no owner user id, got nil")
	}
}

func TestLoadRejectsMissingSupabaseURL(t *testing.T) {
	vars := validEnv()
	vars["OVERSEER_SUPABASE_URL"] = ""
	setEnv(t, vars)
	if _, err := env.Load(dbtest.Getenv); err == nil {
		t.Fatal("expected error with no supabase url, got nil")
	}
}

func TestLoadRejectsMissingAnonKey(t *testing.T) {
	vars := validEnv()
	vars["OVERSEER_SUPABASE_ANON_KEY"] = ""
	setEnv(t, vars)
	if _, err := env.Load(dbtest.Getenv); err == nil {
		t.Fatal("expected error with no anon key, got nil")
	}
}

func TestLoadDefaults(t *testing.T) {
	setEnv(t, validEnv())
	cfg, err := env.Load(dbtest.Getenv)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Port != 8090 {
		t.Errorf("Port = %d, want default 8090", cfg.Port)
	}
	if !cfg.IsDevelopment() {
		t.Error("expected development env by default")
	}
	if cfg.TickInterval <= 0 {
		t.Errorf("TickInterval = %v, want positive default", cfg.TickInterval)
	}
	if cfg.OwnerUserID != ownerUserID {
		t.Errorf("OwnerUserID = %q, want %q", cfg.OwnerUserID, ownerUserID)
	}
}

func TestJWKSURL(t *testing.T) {
	setEnv(t, validEnv())
	cfg, err := env.Load(dbtest.Getenv)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got, want := cfg.JWKSURL(), supaURL+"/auth/v1/.well-known/jwks.json"; got != want {
		t.Errorf("JWKSURL = %q, want %q", got, want)
	}

	vars := validEnv()
	vars["OVERSEER_SUPABASE_JWKS_URL"] = "https://override.example/jwks"
	setEnv(t, vars)
	cfg, err = env.Load(dbtest.Getenv)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got := cfg.JWKSURL(); got != "https://override.example/jwks" {
		t.Errorf("JWKSURL override = %q, want the explicit value", got)
	}
}

func TestIssuerURL(t *testing.T) {
	vars := validEnv()
	vars["OVERSEER_SUPABASE_URL"] = supaURL + "/"
	vars["OVERSEER_SUPABASE_JWKS_URL"] = "https://override.example/jwks"
	setEnv(t, vars)
	cfg, err := env.Load(dbtest.Getenv)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got, want := cfg.IssuerURL(), supaURL+"/auth/v1"; got != want {
		t.Errorf("IssuerURL = %q, want %q", got, want)
	}
}

func TestLoadRejectsBadPort(t *testing.T) {
	vars := validEnv()
	vars["OVERSEER_PORT"] = "70000"
	setEnv(t, vars)
	if _, err := env.Load(dbtest.Getenv); err == nil {
		t.Fatal("expected error for out-of-range port")
	}
}

func TestLoadRejectsBadTick(t *testing.T) {
	vars := validEnv()
	vars["OVERSEER_TICK_INTERVAL"] = "-1s"
	setEnv(t, vars)
	if _, err := env.Load(dbtest.Getenv); err == nil {
		t.Fatal("expected error for non-positive tick interval")
	}
}

func TestBucketTimeout(t *testing.T) {
	setEnv(t, validEnv())
	cfg, err := env.Load(dbtest.Getenv)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.BucketTimeout <= 0 || cfg.BucketTimeout >= 10*time.Second {
		t.Errorf("BucketTimeout = %v, want a positive default under the 10s goapi client timeout", cfg.BucketTimeout)
	}

	vars := validEnv()
	vars["OVERSEER_BUCKET_TIMEOUT"] = "2s"
	setEnv(t, vars)
	cfg, err = env.Load(dbtest.Getenv)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.BucketTimeout != 2*time.Second {
		t.Errorf("BucketTimeout = %v, want the configured 2s", cfg.BucketTimeout)
	}

	vars["OVERSEER_BUCKET_TIMEOUT"] = "0s"
	setEnv(t, vars)
	if _, err := env.Load(dbtest.Getenv); err == nil {
		t.Fatal("expected error for a non-positive bucket timeout")
	}
}

func TestCostSpendInterval(t *testing.T) {
	setEnv(t, validEnv())
	cfg, err := env.Load(dbtest.Getenv)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.CostSpendInterval <= cfg.TickInterval {
		t.Errorf("CostSpendInterval = %v, want a slow cadence above the tick %v", cfg.CostSpendInterval, cfg.TickInterval)
	}

	vars := validEnv()
	vars["OVERSEER_COST_SPEND_INTERVAL"] = "30m"
	setEnv(t, vars)
	cfg, err = env.Load(dbtest.Getenv)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.CostSpendInterval != 30*time.Minute {
		t.Errorf("CostSpendInterval = %v, want the configured 30m", cfg.CostSpendInterval)
	}

	vars["OVERSEER_COST_SPEND_INTERVAL"] = "-1s"
	setEnv(t, vars)
	if _, err := env.Load(dbtest.Getenv); err == nil {
		t.Fatal("expected error for a non-positive cost spend interval")
	}
}

func TestLoadNormalizesBasePath(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{"unset default", "", ""},
		{"whitespace collapses to empty", "   ", ""},
		{"clean value kept", "/overseer", "/overseer"},
		{"trailing slash trimmed", "/overseer/", "/overseer"},
		{"missing leading slash added", "overseer", "/overseer"},
		{"nested trailing slash trimmed", "/a/b/", "/a/b"},
		{"bare slash collapses to empty", "/", ""},
		{"double slash collapses to empty", "//", ""},
		{"protocol-relative leading collapsed", "//evil.example", "/evil.example"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			vars := validEnv()
			vars["OVERSEER_BASE_PATH"] = tc.raw
			setEnv(t, vars)
			cfg, err := env.Load(dbtest.Getenv)
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if cfg.BasePath != tc.want {
				t.Errorf("BasePath for %q = %q, want %q", tc.raw, cfg.BasePath, tc.want)
			}
		})
	}
}

func TestLogValueRedactsJWTSecret(t *testing.T) {
	vars := validEnv()
	vars["OVERSEER_SUPABASE_JWT_SECRET"] = jwtSecret
	setEnv(t, vars)
	cfg, err := env.Load(dbtest.Getenv)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got := cfg.LogValue().String(); strings.Contains(got, jwtSecret) {
		t.Errorf("LogValue leaked the JWT secret: %s", got)
	}
}

func TestOCIEnabledParsing(t *testing.T) {
	for _, tc := range []struct {
		val  string
		want bool
	}{{"1", true}, {"true", true}, {"TRUE", true}, {" yes ", true}, {"on", true}, {"", false}, {"0", false}, {"no", false}, {"enabled", false}} {
		vars := validEnv()
		vars["OVERSEER_OCI_ENABLED"] = tc.val
		setEnv(t, vars)
		cfg, err := env.Load(dbtest.Getenv)
		if err != nil {
			t.Fatalf("Load: %v", err)
		}
		if cfg.OCIEnabled != tc.want {
			t.Errorf("OVERSEER_OCI_ENABLED=%q gives OCIEnabled %v, want %v", tc.val, cfg.OCIEnabled, tc.want)
		}
	}
}

func TestHistoryPathDefaultsToTheOverseerVolume(t *testing.T) {
	setEnv(t, validEnv())
	cfg, err := env.Load(dbtest.Getenv)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.HistoryPath != "/var/lib/overseer/history.db" {
		t.Fatalf("HistoryPath = %q, want the overseer-data volume file", cfg.HistoryPath)
	}
}

func TestHistoryPathReadsTheEnvironment(t *testing.T) {
	vars := validEnv()
	vars["OVERSEER_HISTORY_PATH"] = "  /tmp/h.db "
	setEnv(t, vars)
	cfg, err := env.Load(dbtest.Getenv)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.HistoryPath != "/tmp/h.db" {
		t.Fatalf("HistoryPath = %q, want /tmp/h.db", cfg.HistoryPath)
	}
}
