package config_test

import (
	"altune/go-api/internal/shared/config"
	"altune/go-api/internal/shared/jsoncontract"
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

const envExamplePath = "../../../.env.example"

func requiredEnvExample() []byte {
	var b strings.Builder
	typ := reflect.TypeFor[config.Config]()
	for i := range typ.NumField() {
		field := typ.Field(i)
		name, ok := field.Tag.Lookup("env")
		if !ok {
			continue
		}
		if _, hasDefault := field.Tag.Lookup("envDefault"); hasDefault {
			continue
		}
		b.WriteString(name + "=\n")
	}
	return []byte(b.String())
}

func TestWire_EnvExample(t *testing.T) {
	jsoncontract.AssertExactText(t, envExamplePath, requiredEnvExample())
}

func TestWire_EnvExampleListsOnlyTagsWithoutADefault(t *testing.T) {
	got := string(requiredEnvExample())

	for _, want := range []string{"DATABASE_URL=\n", "SUPABASE_PROJECT_URL=\n"} {
		if !strings.Contains(got, want) {
			t.Errorf("example lacks %q:\n%s", want, got)
		}
	}
	for _, banned := range []string{"PORT=", "LOG_LEVEL=", "LASTFM_SHARED_SECRET", "YOUTUBE_API_KEY", "OTEL_EXPORTER_OTLP_HEADERS"} {
		if strings.Contains(got, banned) {
			t.Errorf("example lists %q, which has a default or is not read:\n%s", banned, got)
		}
	}
}

func TestLoad_MinimalValid(t *testing.T) {
	setEnv(t, validConfigEnv(nil))

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Env != "development" {
		t.Errorf("expected default env=development, got %s", cfg.Env)
	}
	if cfg.Port != 8000 {
		t.Errorf("expected default port=8000, got %d", cfg.Port)
	}
	if cfg.LogLevel != "INFO" {
		t.Errorf("expected default log_level=INFO, got %s", cfg.LogLevel)
	}
}

func TestLoad_IgnoresRemovedPrincipalQueueDepthEnv(t *testing.T) {
	setEnv(t, validConfigEnv(map[string]string{"ACQUISITION_PRINCIPAL_QUEUE_DEPTH": "8"}))

	if _, err := config.Load(); err != nil {
		t.Fatalf("Load with a stale ACQUISITION_PRINCIPAL_QUEUE_DEPTH = %v, want nil", err)
	}
}

func TestLoad_MissingJWKSURL(t *testing.T) {
	setEnv(t, map[string]string{})

	_, err := config.Load()
	if err == nil {
		t.Fatal("expected error for missing JWKS URL")
	}
}

func TestLoad_SupabaseJWKSURLMalformed(t *testing.T) {
	tests := []struct {
		name    string
		jwksURL string
	}{
		{name: "no scheme", jwksURL: "example.supabase.co/jwks"},
		{name: "no host", jwksURL: "https://"},
		{name: "bare path", jwksURL: "/auth/v1/.well-known/jwks.json"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setEnv(t, validConfigEnv(map[string]string{
				"SUPABASE_JWT_JWKS_URL": tt.jwksURL,
			}))

			_, err := config.Load()
			if err == nil {
				t.Fatal("expected error for malformed SUPABASE_JWT_JWKS_URL")
			}
			if !searchString(err.Error(), "SUPABASE_JWT_JWKS_URL") {
				t.Errorf("expected error to name SUPABASE_JWT_JWKS_URL, got: %v", err)
			}
		})
	}
}

func TestLoad_SupabaseProjectURLMissingOrMalformed(t *testing.T) {
	tests := []struct {
		name       string
		projectURL string
	}{
		{name: "missing", projectURL: ""},
		{name: "no scheme", projectURL: "example.supabase.co"},
		{name: "no host", projectURL: "https://"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setEnv(t, validConfigEnv(map[string]string{
				"SUPABASE_PROJECT_URL": tt.projectURL,
			}))

			_, err := config.Load()
			if err == nil {
				t.Fatal("expected error for missing/malformed SUPABASE_PROJECT_URL")
			}
			if !searchString(err.Error(), "SUPABASE_PROJECT_URL") {
				t.Errorf("expected error to name SUPABASE_PROJECT_URL, got: %v", err)
			}
		})
	}
}

func TestLoad_SupabaseJWTAudEmptyUsesDefault(t *testing.T) {
	env := validConfigEnv(nil)
	env["SUPABASE_JWT_AUD"] = ""

	setEnv(t, env)

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.SupabaseJWTAud != "authenticated" {
		t.Errorf("expected empty SUPABASE_JWT_AUD to fall back to %q, got %q", "authenticated", cfg.SupabaseJWTAud)
	}
}

func TestLoad_SupabaseJWTAudBlank(t *testing.T) {
	tests := []struct {
		name string
		aud  string
	}{
		{name: "spaces", aud: "   "},
		{name: "tab and newline", aud: "\t\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setEnv(t, validConfigEnv(map[string]string{
				"SUPABASE_JWT_AUD": tt.aud,
			}))

			_, err := config.Load()
			if err == nil {
				t.Fatal("expected error for blank SUPABASE_JWT_AUD")
			}
			if !searchString(err.Error(), "SUPABASE_JWT_AUD") {
				t.Errorf("expected error to name SUPABASE_JWT_AUD, got: %v", err)
			}
		})
	}
}

func TestLoad_SupabaseJWTAudTrimmed(t *testing.T) {
	setEnv(t, validConfigEnv(map[string]string{
		"SUPABASE_JWT_AUD": "  authenticated\t\n",
	}))

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.SupabaseJWTAud != "authenticated" {
		t.Errorf("expected SUPABASE_JWT_AUD trimmed to %q, got %q", "authenticated", cfg.SupabaseJWTAud)
	}
}

func TestLoad_CORSOriginsTrimmed(t *testing.T) {
	setEnv(t, validConfigEnv(map[string]string{
		"CORS_ORIGINS": "http://a, http://b ",
	}))

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"http://a", "http://b"}
	if len(cfg.CORSOrigins) != len(want) {
		t.Fatalf("expected %d origins, got %d: %#v", len(want), len(cfg.CORSOrigins), cfg.CORSOrigins)
	}
	for i, w := range want {
		if cfg.CORSOrigins[i] != w {
			t.Errorf("origin %d: expected %q, got %q", i, w, cfg.CORSOrigins[i])
		}
	}
}

func TestLoad_CORSOriginsMalformed(t *testing.T) {
	tests := []struct {
		name    string
		origins string
	}{
		{name: "no scheme", origins: "localhost:8081"},
		{name: "bare host", origins: "altune.app"},
		{name: "trailing slash", origins: "https://altune.app/"},
		{name: "path", origins: "https://altune.app/app"},
		{name: "empty entry between valid ones", origins: "http://a,,http://b"},
		{name: "match-all wildcard", origins: "*"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setEnv(t, validConfigEnv(map[string]string{
				"CORS_ORIGINS": tt.origins,
			}))

			_, err := config.Load()
			if err == nil {
				t.Fatal("expected error for malformed CORS_ORIGINS")
			}
			if !searchString(err.Error(), "CORS_ORIGINS") {
				t.Errorf("expected error to name CORS_ORIGINS, got: %v", err)
			}
		})
	}
}

func TestLoad_CORSOriginsAccepted(t *testing.T) {
	tests := []struct {
		name    string
		origins string
	}{
		{name: "http with port", origins: "http://localhost:8081"},
		{name: "https", origins: "https://staging.example.test"},
		{name: "subdomain wildcard", origins: "https://*.altune.app"},
		{name: "several", origins: "http://localhost:8081,http://localhost:19006"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setEnv(t, validConfigEnv(map[string]string{
				"CORS_ORIGINS": tt.origins,
			}))

			_, err := config.Load()
			if err != nil {
				t.Fatalf("unexpected error for CORS_ORIGINS=%q: %v", tt.origins, err)
			}
		})
	}
}

func TestLoad_ExplorationRateOutOfRange(t *testing.T) {
	tests := []struct {
		name string
		rate string
	}{
		{name: "percent mistaken for fraction", rate: "3"},
		{name: "just above one", rate: "1.5"},
		{name: "negative", rate: "-0.1"},
		{name: "not a number", rate: "NaN"},
		{name: "infinite", rate: "Inf"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setEnv(t, validConfigEnv(map[string]string{
				"EXPLORATION_RATE": tt.rate,
			}))

			_, err := config.Load()
			if err == nil {
				t.Fatalf("expected error for EXPLORATION_RATE=%s", tt.rate)
			}
			if !searchString(err.Error(), "EXPLORATION_RATE") {
				t.Errorf("expected error to name EXPLORATION_RATE, got: %v", err)
			}
		})
	}
}

func TestLoad_ExplorationRateInRange(t *testing.T) {
	tests := []struct {
		name string
		rate string
		want float64
	}{
		{name: "off", rate: "0", want: 0},
		{name: "three percent", rate: "0.03", want: 0.03},
		{name: "always explore", rate: "1", want: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setEnv(t, validConfigEnv(map[string]string{
				"EXPLORATION_RATE": tt.rate,
			}))

			cfg, err := config.Load()
			if err != nil {
				t.Fatalf("unexpected error for EXPLORATION_RATE=%s: %v", tt.rate, err)
			}
			if cfg.ExplorationRate != tt.want {
				t.Errorf("expected ExplorationRate=%v, got %v", tt.want, cfg.ExplorationRate)
			}
		})
	}
}

func TestLoad_ExplorationRateDefault(t *testing.T) {
	setEnv(t, validConfigEnv(nil))

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error with default EXPLORATION_RATE: %v", err)
	}
	if cfg.ExplorationRate != 0.03 {
		t.Errorf("expected default exploration_rate=0.03, got %v", cfg.ExplorationRate)
	}
}

func TestLoad_MusicBrainzUAWithoutContact(t *testing.T) {
	setEnv(t, validConfigEnv(map[string]string{
		"MUSICBRAINZ_USER_AGENT": "altune/0.1",
	}))

	_, err := config.Load()
	if err == nil {
		t.Fatal("expected error for MB user agent without contact info")
	}
}

func TestLoad_MusicBrainzUAWithEmail(t *testing.T) {
	setEnv(t, validConfigEnv(map[string]string{
		"MUSICBRAINZ_USER_AGENT": "altune/0.1 ( mailto:dev@altune.test )",
	}))

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !cfg.Capabilities().HasMusicBrainz() {
		t.Error("expected HasMusicBrainz=true")
	}
}

func TestLoad_NoOperatorVarsRequired(t *testing.T) {
	setEnv(t, validConfigEnv(nil))

	if _, err := config.Load(); err != nil {
		t.Fatalf("unexpected error with no OPERATOR_* set: %v", err)
	}
}

func TestLoad_AcquisitionConcurrencyNotPositive(t *testing.T) {
	tests := []struct {
		name  string
		value string
	}{
		{name: "zero", value: "0"},
		{name: "negative", value: "-1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setEnv(t, validConfigEnv(map[string]string{
				"ACQUISITION_CONCURRENCY": tt.value,
			}))

			_, err := config.Load()
			if err == nil {
				t.Fatal("expected error for non-positive ACQUISITION_CONCURRENCY")
			}
			if !searchString(err.Error(), "ACQUISITION_CONCURRENCY") {
				t.Errorf("expected error to name ACQUISITION_CONCURRENCY, got: %v", err)
			}
		})
	}
}

func TestLoad_RejectsNonPositiveDrainBudget(t *testing.T) {
	for _, value := range []string{"0", "-5"} {
		t.Run(value, func(t *testing.T) {
			setEnv(t, validConfigEnv(map[string]string{"ACQUISITION_DRAIN_BUDGET_SECONDS": value}))

			_, err := config.Load()
			if err == nil || !searchString(err.Error(), "ACQUISITION_DRAIN_BUDGET_SECONDS") {
				t.Fatalf("Load error = %v, want it to name ACQUISITION_DRAIN_BUDGET_SECONDS", err)
			}
		})
	}
}

func TestLoad_YtDLPCookieFile(t *testing.T) {
	present := t.TempDir() + "/cookies.txt"
	if err := os.WriteFile(present, []byte("# jar"), 0o600); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name    string
		path    string
		wantErr bool
	}{
		{"empty accepted", "", false},
		{"readable accepted", present, false},
		{"missing rejected", t.TempDir() + "/absent.txt", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setEnv(t, validConfigEnv(map[string]string{"YTDLP_COOKIE_FILE": tt.path}))

			_, err := config.Load()
			if !tt.wantErr {
				if err != nil {
					t.Fatalf("Load: unexpected error %v", err)
				}
				return
			}
			if err == nil || !searchString(err.Error(), "YTDLP_COOKIE_FILE") {
				t.Fatalf("Load error = %v, want it to name YTDLP_COOKIE_FILE", err)
			}
		})
	}
}

func TestLoad_AcquisitionDownloadConcurrency(t *testing.T) {
	setEnv(t, validConfigEnv(nil))
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error with default ACQUISITION_DOWNLOAD_CONCURRENCY: %v", err)
	}
	if cfg.AcquisitionDownloadConcurrency != 6 {
		t.Errorf("expected default acquisition_download_concurrency=6, got %d", cfg.AcquisitionDownloadConcurrency)
	}

	setEnv(t, validConfigEnv(map[string]string{"ACQUISITION_DOWNLOAD_CONCURRENCY": "0"}))
	_, err = config.Load()
	if err == nil || !searchString(err.Error(), "ACQUISITION_DOWNLOAD_CONCURRENCY") {
		t.Fatalf("expected error naming ACQUISITION_DOWNLOAD_CONCURRENCY for 0, got %v", err)
	}
}

func TestLoad_ShutdownDrainBudgetsDefaultAndRefuseBelowOne(t *testing.T) {
	setEnv(t, validConfigEnv(nil))
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load with the defaults: %v", err)
	}
	if cfg.BackgroundDrainBudgetSeconds != 15 || cfg.DetachedDrainBudgetSeconds != 10 {
		t.Errorf("default budgets = background %d, detached %d, want 15 and 10", cfg.BackgroundDrainBudgetSeconds, cfg.DetachedDrainBudgetSeconds)
	}

	for _, key := range []string{"BACKGROUND_DRAIN_BUDGET_SECONDS", "DETACHED_DRAIN_BUDGET_SECONDS"} {
		for _, value := range []string{"0", "-3"} {
			setEnv(t, validConfigEnv(map[string]string{key: value}))
			if _, err := config.Load(); err == nil || !searchString(err.Error(), key) {
				t.Errorf("Load with %s=%s = %v, want an error naming %s", key, value, err, key)
			}
		}
		setEnv(t, validConfigEnv(map[string]string{key: "1"}))
		if _, err := config.Load(); err != nil {
			t.Errorf("Load with %s=1 = %v, want the lowest allowed value accepted", key, err)
		}
	}
}

func TestLoad_BackgroundMaxInFlightDefaultsTo64AndRefusesBelowOne(t *testing.T) {
	setEnv(t, validConfigEnv(nil))
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load with the default: %v", err)
	}
	if cfg.BackgroundMaxInFlight != 64 {
		t.Errorf("default BackgroundMaxInFlight = %d, want 64", cfg.BackgroundMaxInFlight)
	}

	for _, value := range []string{"0", "-1"} {
		setEnv(t, validConfigEnv(map[string]string{"BACKGROUND_MAX_IN_FLIGHT": value}))
		if _, err := config.Load(); err == nil || !searchString(err.Error(), "BACKGROUND_MAX_IN_FLIGHT") {
			t.Errorf("Load with %s = %v, want an error naming BACKGROUND_MAX_IN_FLIGHT", value, err)
		}
	}
	setEnv(t, validConfigEnv(map[string]string{"BACKGROUND_MAX_IN_FLIGHT": "1"}))
	if _, err := config.Load(); err != nil {
		t.Errorf("Load with 1 = %v, want the lowest allowed value accepted", err)
	}
}

func TestLoad_AcquisitionConcurrencyDefaultValid(t *testing.T) {
	setEnv(t, validConfigEnv(nil))

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error with default ACQUISITION_CONCURRENCY: %v", err)
	}
	if cfg.AcquisitionConcurrency != 5 {
		t.Errorf("expected default acquisition_concurrency=5, got %d", cfg.AcquisitionConcurrency)
	}
}

func TestConfig_LogValue_RedactsSecrets(t *testing.T) {
	cfg := &config.Config{
		Env:            "production",
		Host:           "0.0.0.0",
		Port:           8000,
		DatabaseURL:    "postgresql://secret@host/db",
		OCIS3SecretKey: "super-secret",
		LastFMAPIKey:   "api-key-secret",
	}

	lv := cfg.LogValue()
	s := lv.String()

	if contains(s, "secret") {
		t.Errorf("LogValue should not contain secrets, got: %s", s)
	}
}

func TestConfig_HasOCIS3(t *testing.T) {
	cfg := &config.Config{
		OCIS3Endpoint:  "https://endpoint",
		OCIS3AccessKey: "key",
		OCIS3SecretKey: "secret",
		OCIS3Bucket:    "bucket",
	}
	if !cfg.HasOCIS3() {
		t.Error("expected HasOCIS3=true when all fields set")
	}

	cfg.OCIS3Bucket = ""
	if cfg.HasOCIS3() {
		t.Error("expected HasOCIS3=false when bucket is empty")
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && searchString(s, sub)
}

func searchString(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

func setEnv(t *testing.T, vars map[string]string) {
	t.Helper()

	envKeys := []string{
		"ENV", "LOG_LEVEL", "HOST", "PORT", "CORS_ORIGINS",
		"DATABASE_URL", "SUPABASE_PROJECT_URL", "SUPABASE_JWT_AUD",
		"SUPABASE_JWT_JWKS_URL", "REDIS_URL",
		"MUSICBRAINZ_USER_AGENT", "LASTFM_API_KEY", "FANARTTV_API_KEY",
		"GENIUS_ACCESS_TOKEN", "OCI_S3_ENDPOINT", "OCI_S3_ACCESS_KEY",
		"OCI_S3_SECRET_KEY", "OCI_S3_BUCKET", "OCI_S3_REGION",
		"MUSIC_DIR", "MUSIC_DIR_TIMEOUT", "FFMPEG_LOCATION", "YTDLP_COOKIE_FILE",
		"ACQUISITION_CONCURRENCY", "ACQUISITION_DRAIN_BUDGET_SECONDS",
		"EXPLORATION_RATE",
		"DB_POOL_MAX_CONNS", "PLAYBACK_QUEUE_RATE_EVERY", "PLAYBACK_QUEUE_RATE_BURST", "PLAYBACK_ERASURE_SCAN_TIMEOUT", "PLAYBACK_NOW_PLAYING_LOOKUP_TIMEOUT", "ACQUISITION_FILE_HOST_PAGE_TIMEOUT", "ACQUISITION_DEEZER_PREVIEW_TIMEOUT", "REDIS_POOL_SIZE", "YTDLP_JS_RUNTIME", "YTDLP_REMOTE_COMPONENTS",
		"ALERT_WEBHOOK_URL", "RESEND_API_KEY", "ALERT_EMAIL_TO",
		"OTEL_EXPORTER_OTLP_ENDPOINT",
	}
	for _, k := range envKeys {
		os.Unsetenv(k)
	}
	os.Unsetenv("AUDIO_KEY_PREFIX")

	for k, v := range vars {
		t.Setenv(k, v)
	}
}

func validConfigEnv(overrides map[string]string) map[string]string {
	env := map[string]string{
		"SUPABASE_PROJECT_URL":  "https://example.supabase.co",
		"SUPABASE_JWT_JWKS_URL": "https://example.supabase.co/auth/v1/.well-known/jwks.json",
	}
	for k, v := range overrides {
		if v == "" {
			delete(env, k)
			continue
		}
		env[k] = v
	}
	return env
}

func feedbackBaseEnv() map[string]string {
	return map[string]string{
		"SUPABASE_PROJECT_URL":  "https://example.supabase.co",
		"SUPABASE_JWT_JWKS_URL": "https://example.supabase.co/auth/v1/.well-known/jwks.json",
	}
}

func TestConfig_HasRedis(t *testing.T) {
	tests := []struct {
		name     string
		redisURL string
		want     bool
	}{
		{name: "set", redisURL: "redis://localhost:6379", want: true},
		{name: "empty", redisURL: "", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{RedisURL: tt.redisURL}
			if got := cfg.Capabilities().HasRedis(); got != tt.want {
				t.Errorf("HasRedis() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestConfig_HasLastFM(t *testing.T) {
	tests := []struct {
		name string
		key  string
		want bool
	}{
		{name: "set", key: "abc123", want: true},
		{name: "empty", key: "", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{LastFMAPIKey: tt.key}
			if got := cfg.Capabilities().HasLastFM(); got != tt.want {
				t.Errorf("HasLastFM() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestConfig_HasFanartTV(t *testing.T) {
	tests := []struct {
		name string
		key  string
		want bool
	}{
		{name: "set", key: "fanart-key", want: true},
		{name: "empty", key: "", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{FanartTVAPIKey: tt.key}
			if got := cfg.Capabilities().HasFanartTV(); got != tt.want {
				t.Errorf("HasFanartTV() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestConfig_HasGenius(t *testing.T) {
	tests := []struct {
		name  string
		token string
		want  bool
	}{
		{name: "set", token: "genius-token", want: true},
		{name: "empty", token: "", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{GeniusAccessToken: tt.token}
			if got := cfg.Capabilities().HasGenius(); got != tt.want {
				t.Errorf("HasGenius() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestConfig_HasMusicBrainz(t *testing.T) {
	tests := []struct {
		name string
		ua   string
		want bool
	}{
		{name: "set", ua: "altune/0.1 ( mailto:dev@test.com )", want: true},
		{name: "empty", ua: "", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{MusicBrainzUserAgent: tt.ua}
			if got := cfg.Capabilities().HasMusicBrainz(); got != tt.want {
				t.Errorf("HasMusicBrainz() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestConfig_IsDevelopment(t *testing.T) {
	tests := []struct {
		name string
		env  string
		want bool
	}{
		{name: "development", env: "development", want: true},
		{name: "production", env: "production", want: false},
		{name: "staging", env: "staging", want: false},
		{name: "empty", env: "", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{Env: tt.env}
			if got := cfg.Capabilities().IsDevelopment(); got != tt.want {
				t.Errorf("IsDevelopment() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestConfig_HasOCIS3_AllCombinations(t *testing.T) {
	tests := []struct {
		name     string
		endpoint string
		access   string
		secret   string
		bucket   string
		want     bool
	}{
		{name: "all set", endpoint: "e", access: "a", secret: "s", bucket: "b", want: true},
		{name: "missing endpoint", endpoint: "", access: "a", secret: "s", bucket: "b", want: false},
		{name: "missing access key", endpoint: "e", access: "", secret: "s", bucket: "b", want: false},
		{name: "missing secret key", endpoint: "e", access: "a", secret: "", bucket: "b", want: false},
		{name: "missing bucket", endpoint: "e", access: "a", secret: "s", bucket: "", want: false},
		{name: "all empty", endpoint: "", access: "", secret: "", bucket: "", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{
				OCIS3Endpoint:  tt.endpoint,
				OCIS3AccessKey: tt.access,
				OCIS3SecretKey: tt.secret,
				OCIS3Bucket:    tt.bucket,
			}
			if got := cfg.HasOCIS3(); got != tt.want {
				t.Errorf("HasOCIS3() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestLoad_PoolSizes(t *testing.T) {
	cases := []struct {
		name          string
		env           map[string]string
		wantDBMax     int
		wantRedisSize int
	}{
		{name: "defaults", env: nil, wantDBMax: 20, wantRedisSize: 50},
		{
			name:          "tuned",
			env:           map[string]string{"DB_POOL_MAX_CONNS": "40", "REDIS_POOL_SIZE": "80"},
			wantDBMax:     40,
			wantRedisSize: 80,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := feedbackBaseEnv()
			for k, v := range tc.env {
				env[k] = v
			}
			setEnv(t, env)

			cfg, err := config.Load()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if cfg.DBPoolMaxConns != tc.wantDBMax {
				t.Errorf("DBPoolMaxConns = %d, want %d", cfg.DBPoolMaxConns, tc.wantDBMax)
			}
			if cfg.RedisPoolSize != tc.wantRedisSize {
				t.Errorf("RedisPoolSize = %d, want %d", cfg.RedisPoolSize, tc.wantRedisSize)
			}
		})
	}
}

func TestLoad_RedisURL(t *testing.T) {
	cases := []struct {
		name    string
		url     string
		wantErr bool
	}{
		{name: "unset", url: ""},
		{name: "valid", url: "redis://localhost:6379/0"},
		{name: "padded", url: " redis://localhost:6379", wantErr: true},
		{name: "wrong scheme", url: "http://localhost:6379", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := feedbackBaseEnv()
			env["REDIS_URL"] = tc.url
			setEnv(t, env)

			_, err := config.Load()
			if !tc.wantErr {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), "REDIS_URL") {
				t.Fatalf("err = %v, want one naming REDIS_URL", err)
			}
		})
	}
}

func TestLoad_RedisURLErrorRedactsCredentials(t *testing.T) {
	env := feedbackBaseEnv()
	env["REDIS_URL"] = "redis://user:s3cret@host:99999999/x"
	setEnv(t, env)

	_, err := config.Load()
	if err == nil {
		t.Fatal("want error")
	}
	if strings.Contains(err.Error(), "s3cret") {
		t.Fatalf("error leaks credentials: %v", err)
	}
}

func TestLoad_OTLPEndpointTurnsOnTelemetryExport(t *testing.T) {
	cases := []struct {
		name     string
		endpoint string
		want     bool
	}{
		{name: "unset", endpoint: "", want: false},
		{name: "set", endpoint: "https://otlp.example.com", want: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := feedbackBaseEnv()
			if tc.endpoint != "" {
				env["OTEL_EXPORTER_OTLP_ENDPOINT"] = tc.endpoint
			}
			setEnv(t, env)

			cfg, err := config.Load()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if cfg.OTLPEndpoint != tc.endpoint || cfg.Capabilities().HasTelemetryExport() != tc.want {
				t.Fatalf("endpoint %q export %v, want %q and %v", cfg.OTLPEndpoint, cfg.Capabilities().HasTelemetryExport(), tc.endpoint, tc.want)
			}
			if got := cfg.LogValue().String(); !strings.Contains(got, fmt.Sprintf("has_telemetry_export=%v", tc.want)) {
				t.Fatalf("LogValue = %s, want has_telemetry_export=%v", got, tc.want)
			}
		})
	}
}

func TestLoad_SSEMaxConns(t *testing.T) {
	cases := []struct {
		name string
		env  string
		want int
	}{
		{name: "default", env: "", want: 2048},
		{name: "tuned", env: "500", want: 500},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("SSE_MAX_CONNS", "")
			if err := os.Unsetenv("SSE_MAX_CONNS"); err != nil {
				t.Fatal(err)
			}
			env := feedbackBaseEnv()
			if tc.env != "" {
				env["SSE_MAX_CONNS"] = tc.env
			}
			setEnv(t, env)

			cfg, err := config.Load()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if cfg.SSEMaxConns != tc.want {
				t.Fatalf("SSEMaxConns = %d, want %d", cfg.SSEMaxConns, tc.want)
			}
		})
	}
}

func TestLoad_SupabaseURLsRejectPlaintext(t *testing.T) {
	fields := []string{"SUPABASE_JWT_JWKS_URL", "SUPABASE_PROJECT_URL"}
	urls := []struct {
		name string
		url  string
	}{
		{name: "http remote host", url: "http://example.supabase.co/auth/v1/.well-known/jwks.json"},
		{name: "http upper-case scheme", url: "HTTP://example.supabase.co/auth/v1/.well-known/jwks.json"},
		{name: "http userinfo spoofing loopback", url: "http://127.0.0.1@example.supabase.co/jwks"},
		{name: "http loopback-looking subdomain", url: "http://localhost.example.com/jwks"},
		{name: "ftp", url: "ftp://example.supabase.co/jwks"},
		{name: "ws", url: "ws://example.supabase.co/jwks"},
	}
	for _, field := range fields {
		for _, tt := range urls {
			t.Run(field+"/"+tt.name, func(t *testing.T) {
				setEnv(t, validConfigEnv(map[string]string{field: tt.url}))

				_, err := config.Load()
				if err == nil {
					t.Fatalf("expected %s=%q to be rejected as non-https", field, tt.url)
				}
				if !strings.Contains(err.Error(), field) || !strings.Contains(err.Error(), "https") {
					t.Errorf("error should name %s and the https requirement, got: %v", field, err)
				}
			})
		}
	}
}

func TestLoad_SupabaseURLsAllowLoopbackHTTP(t *testing.T) {
	for _, base := range []string{
		"http://127.0.0.1:54321",
		"http://localhost:54321",
		"http://LOCALHOST:54321",
		"http://[::1]:54321",
	} {
		t.Run(base, func(t *testing.T) {
			setEnv(t, validConfigEnv(map[string]string{
				"SUPABASE_PROJECT_URL":  base,
				"SUPABASE_JWT_JWKS_URL": base + "/auth/v1/.well-known/jwks.json",
			}))

			if _, err := config.Load(); err != nil {
				t.Fatalf("loopback http should be accepted, got: %v", err)
			}
		})
	}
}

func TestTestAuthEnabled_RequiresOptInAndNonProdEnv(t *testing.T) {
	tests := []struct {
		name  string
		env   string
		optIn bool
		want  bool
	}{
		{"optin + development enables", "development", true, true},
		{"optin + test enables", "test", true, true},
		{"optin + case-insensitive env", "Development", true, true},
		{"optin + trims padding", "  test  ", true, true},

		{"optin + production disabled", "production", true, false},
		{"optin + prod disabled", "prod", true, false},
		{"optin + unknown env disabled", "staging", true, false},
		{"optin + misspelled env disabled", "developmnt", true, false},
		{"optin + substring not matched", "development-prod", true, false},
		{"optin + empty env disabled (fail closed)", "", true, false},

		{"no optin + development disabled", "development", false, false},
		{"no optin + test disabled", "test", false, false},

		{"unset env + no optin disabled (fail closed)", "", false, false},
		{"production + no optin disabled", "production", false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{Env: tt.env, TestAuthOptIn: tt.optIn}
			if got := cfg.Capabilities().TestAuthEnabled(); got != tt.want {
				t.Errorf("TestAuthEnabled() with Env=%q optIn=%v = %v, want %v",
					tt.env, tt.optIn, got, tt.want)
			}
		})
	}
}

func TestNonProdHooks_NormalizeEnv(t *testing.T) {
	tests := []struct {
		env  string
		want bool
	}{
		{"development", true},
		{"Test", true},
		{"  DEVELOPMENT  ", true},
		{"production", false},
		{"staging", false},
		{"", false},
	}
	for _, tt := range tests {
		t.Run(tt.env, func(t *testing.T) {
			cfg := &config.Config{
				Env:                     tt.env,
				ProviderReplayOptIn:     true,
				ProviderReplayDir:       "/tmp/replay",
				AcquisitionFixtureOptIn: true,
			}
			if got := cfg.Capabilities().ProviderReplayEnabled(); got != tt.want {
				t.Errorf("ProviderReplayEnabled() with Env=%q = %v, want %v", tt.env, got, tt.want)
			}
			if got := cfg.Capabilities().AcquisitionFixtureEnabled(); got != tt.want {
				t.Errorf("AcquisitionFixtureEnabled() with Env=%q = %v, want %v", tt.env, got, tt.want)
			}
		})
	}
}

func TestTestAuthEnabled_ZeroValueFailsClosed(t *testing.T) {
	if (&config.Config{}).Capabilities().TestAuthEnabled() {
		t.Fatal("zero-value Config enabled test auth; must fail closed to DISABLED")
	}
}

const hexOverseerID = "cccccccc-dddd-4eee-8fff-000000000000"

func loadWithOverseerPrincipal(t *testing.T, raw string) (*config.Config, error) {
	t.Helper()
	setEnv(t, validConfigEnv(nil))
	t.Setenv("OVERSEER_PRINCIPAL_ID", raw)
	return config.Load()
}

func TestLoad_OverseerPrincipalIsCanonical(t *testing.T) {
	cfg, err := loadWithOverseerPrincipal(t, "  "+strings.ToUpper(hexOverseerID)+" ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.OverseerPrincipalID != hexOverseerID {
		t.Errorf("OverseerPrincipalID = %q, want %q", cfg.OverseerPrincipalID, hexOverseerID)
	}
}

func TestLoad_OverseerPrincipalIsOptional(t *testing.T) {
	for _, raw := range []string{"", "   "} {
		cfg, err := loadWithOverseerPrincipal(t, raw)
		if err != nil {
			t.Fatalf("OVERSEER_PRINCIPAL_ID=%q: unexpected error: %v", raw, err)
		}
		if cfg.OverseerPrincipalID != "" {
			t.Errorf("OVERSEER_PRINCIPAL_ID=%q: got %q, want empty", raw, cfg.OverseerPrincipalID)
		}
	}
}

func TestLoad_OverseerPrincipalMustBeAUUID(t *testing.T) {
	_, err := loadWithOverseerPrincipal(t, "overseer")
	if err == nil || !strings.Contains(err.Error(), "OVERSEER_PRINCIPAL_ID") {
		t.Fatalf("err = %v, want an error naming OVERSEER_PRINCIPAL_ID", err)
	}
}

func TestLoad_YtProviderTogglesDefaultEnabled(t *testing.T) {
	setEnv(t, validConfigEnv(nil))

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !cfg.YtMusicEnabled {
		t.Error("expected YTMUSIC_ENABLED to default to true (preserve current behavior)")
	}
	if !cfg.YtDLPEnabled {
		t.Error("expected YTDLP_ENABLED to default to true (preserve current behavior)")
	}
}

func TestLoad_YtProviderTogglesRespectEnv(t *testing.T) {
	setEnv(t, validConfigEnv(map[string]string{
		"YTMUSIC_ENABLED":    "false",
		"YTDLP_ENABLED":      "false",
		"ACQUISITION_PAUSED": "true",
	}))

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.YtMusicEnabled {
		t.Error("expected YTMUSIC_ENABLED=false to disable the ytmusic source")
	}
	if cfg.YtDLPEnabled {
		t.Error("expected YTDLP_ENABLED=false to disable the yt-dlp source")
	}
}

func TestLoad_ScrapedProviderKillSwitches(t *testing.T) {
	base := validConfigEnv(nil)
	switches := []struct {
		env string
		has func(*config.Config) bool
	}{
		{"SPOTIFY_ENABLED", func(c *config.Config) bool { return c.Capabilities().HasSpotify() }},
		{"SOUNDCLOUD_ENABLED", func(c *config.Config) bool { return c.Capabilities().HasSoundCloud() }},
		{"APPLEMUSIC_ENABLED", func(c *config.Config) bool { return c.Capabilities().HasAppleMusic() }},
		{"AMAZONMUSIC_ENABLED", func(c *config.Config) bool { return c.Capabilities().HasAmazonMusic() }},
		{"YTMUSIC_ENABLED", func(c *config.Config) bool { return c.Capabilities().HasYouTubeMusic() }},
	}

	for _, sw := range switches {
		t.Run(sw.env, func(t *testing.T) {
			for _, other := range switches {
				t.Setenv(other.env, "")
				os.Unsetenv(other.env)
			}
			setEnv(t, base)
			cfg, err := config.Load()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !sw.has(cfg) {
				t.Fatalf("expected %s to default to enabled", sw.env)
			}

			t.Setenv(sw.env, "false")
			cfg, err = config.Load()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if sw.has(cfg) {
				t.Errorf("expected %s=false to disable the provider", sw.env)
			}
		})
	}
}

func TestLoad_AudioPrefetchKillSwitch(t *testing.T) {
	t.Setenv("AUDIO_PREFETCH_ENABLED", "")
	os.Unsetenv("AUDIO_PREFETCH_ENABLED")
	setEnv(t, validConfigEnv(nil))
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !cfg.AudioPrefetchEnabled {
		t.Error("expected AUDIO_PREFETCH_ENABLED to default to true (preserve current behavior)")
	}

	t.Setenv("AUDIO_PREFETCH_ENABLED", "false")
	cfg, err = config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.AudioPrefetchEnabled {
		t.Error("expected AUDIO_PREFETCH_ENABLED=false to disable client prefetching")
	}
}

func TestLoad_NowPlayingEnrichmentKillSwitch(t *testing.T) {
	t.Setenv("PLAYBACK_NOW_PLAYING_ENRICHMENT_ENABLED", "")
	os.Unsetenv("PLAYBACK_NOW_PLAYING_ENRICHMENT_ENABLED")
	setEnv(t, validConfigEnv(nil))
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !cfg.Capabilities().HasNowPlayingEnrichment() {
		t.Error("expected PLAYBACK_NOW_PLAYING_ENRICHMENT_ENABLED to default to true (preserve current behavior)")
	}

	t.Setenv("PLAYBACK_NOW_PLAYING_ENRICHMENT_ENABLED", "false")
	cfg, err = config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Capabilities().HasNowPlayingEnrichment() {
		t.Error("expected PLAYBACK_NOW_PLAYING_ENRICHMENT_ENABLED=false to disable now-playing enrichment")
	}
}

func TestLoad_AcquisitionPaused(t *testing.T) {
	cases := []struct {
		name string
		env  string
		want bool
	}{
		{name: "default", env: "", want: false},
		{name: "paused", env: "true", want: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			setEnv(t, validConfigEnv(nil))
			if tc.env != "" {
				t.Setenv("ACQUISITION_PAUSED", tc.env)
			}

			cfg, err := config.Load()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if cfg.AcquisitionPaused != tc.want {
				t.Fatalf("AcquisitionPaused = %v, want %v", cfg.AcquisitionPaused, tc.want)
			}
		})
	}
}

func TestLoad_DisabledJobs(t *testing.T) {
	cases := []struct {
		name string
		env  string
		set  bool
		want []string
	}{
		{name: "unset", set: false, want: nil},
		{name: "empty", env: "", set: true, want: nil},
		{name: "trims whitespace", env: "eval meter, stream recovery", set: true, want: []string{"eval meter", "stream recovery"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			setEnv(t, validConfigEnv(nil))
			if tc.set {
				t.Setenv("DISABLED_JOBS", tc.env)
			}

			cfg, err := config.Load()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(cfg.DisabledJobs) != len(tc.want) {
				t.Fatalf("DisabledJobs = %v, want %v", cfg.DisabledJobs, tc.want)
			}
			for i, name := range tc.want {
				if cfg.DisabledJobs[i] != name {
					t.Fatalf("DisabledJobs = %v, want %v", cfg.DisabledJobs, tc.want)
				}
			}
		})
	}
}

func TestLoad_AudioKeyPrefixUnsetByDefault(t *testing.T) {
	setEnv(t, validConfigEnv(nil))

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.AudioKeyPrefix != "" {
		t.Errorf("expected AudioKeyPrefix empty by default, got %q", cfg.AudioKeyPrefix)
	}
}

func TestLoad_AudioKeyPrefixMalformed(t *testing.T) {
	tests := []struct {
		name   string
		prefix string
	}{
		{name: "no trailing slash", prefix: "staging"},
		{name: "uppercase", prefix: "Staging/"},
		{name: "leading slash", prefix: "/staging/"},
		{name: "underscore", prefix: "staging_env/"},
		{name: "nested", prefix: "staging/env/"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setEnv(t, validConfigEnv(map[string]string{
				"AUDIO_KEY_PREFIX": tt.prefix,
			}))

			_, err := config.Load()
			if err == nil {
				t.Fatalf("expected error for AUDIO_KEY_PREFIX=%q", tt.prefix)
			}
			if !searchString(err.Error(), "AUDIO_KEY_PREFIX") {
				t.Errorf("expected error to name AUDIO_KEY_PREFIX, got: %v", err)
			}
		})
	}
}

func TestLoad_AudioKeyPrefixAccepted(t *testing.T) {
	setEnv(t, validConfigEnv(map[string]string{
		"AUDIO_KEY_PREFIX": "staging/",
	}))

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.AudioKeyPrefix != "staging/" {
		t.Errorf("expected AudioKeyPrefix=%q, got %q", "staging/", cfg.AudioKeyPrefix)
	}
}

func TestLoad_AudioKeyPrefixRefusedInProduction(t *testing.T) {
	setEnv(t, validConfigEnv(map[string]string{
		"ENV":                    "production",
		"AUDIO_KEY_PREFIX":       "staging/",
		"MUSICBRAINZ_USER_AGENT": "altune/1.0 (ops@altune.app)",
	}))

	_, err := config.Load()
	if err == nil {
		t.Fatal("expected error for AUDIO_KEY_PREFIX set with ENV=production")
	}
	if !searchString(err.Error(), "AUDIO_KEY_PREFIX") {
		t.Errorf("expected error to name AUDIO_KEY_PREFIX, got: %v", err)
	}
}

func TestLoad_AudioKeyPrefixAllowedOutsideProduction(t *testing.T) {
	setEnv(t, validConfigEnv(map[string]string{
		"ENV":              "staging",
		"AUDIO_KEY_PREFIX": "staging/",
	}))

	if _, err := config.Load(); err != nil {
		t.Fatalf("unexpected error for AUDIO_KEY_PREFIX outside production: %v", err)
	}
}

func TestValidate_AudioKeyPrefixRequiresKnownNonProdEnv(t *testing.T) {
	tests := []struct {
		env     string
		wantErr bool
	}{
		{env: "prod", wantErr: true},
		{env: "prd", wantErr: true},
		{env: "live", wantErr: true},
		{env: "Production", wantErr: true},
		{env: "production", wantErr: true},
		{env: " production ", wantErr: true},
		{env: "   ", wantErr: true},
		{env: "development", wantErr: false},
		{env: "Test", wantErr: false},
		{env: " STAGING ", wantErr: false},
	}
	for _, tt := range tests {
		t.Run(tt.env, func(t *testing.T) {
			setEnv(t, validConfigEnv(map[string]string{
				"ENV":                    tt.env,
				"AUDIO_KEY_PREFIX":       "staging/",
				"MUSICBRAINZ_USER_AGENT": "altune/1.0 (ops@altune.app)",
			}))
			_, err := config.Load()
			if err != nil && !tt.wantErr {
				t.Fatalf("unexpected error: %v", err)
			}
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error for ENV=%q with AUDIO_KEY_PREFIX", tt.env)
				}
				if !searchString(err.Error(), "AUDIO_KEY_PREFIX") {
					t.Errorf("expected error to name AUDIO_KEY_PREFIX, got: %v", err)
				}
			}
		})
	}
}

func TestConfig_IsDevelopmentNormalizesEnv(t *testing.T) {
	for _, env := range []string{"Development", " development "} {
		cfg := &config.Config{Env: env}
		if !cfg.Capabilities().IsDevelopment() {
			t.Errorf("IsDevelopment() = false for ENV=%q", env)
		}
	}
}

func TestLoad_AlertWebhookURLOptionalAndTrimmed(t *testing.T) {
	setEnv(t, validConfigEnv(nil))
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load without ALERT_WEBHOOK_URL = %v, want nil", err)
	}
	if cfg.AlertWebhookURL != "" {
		t.Errorf("default AlertWebhookURL = %q, want empty", cfg.AlertWebhookURL)
	}

	setEnv(t, validConfigEnv(map[string]string{"ALERT_WEBHOOK_URL": "  https://hooks.example/alerts \n"}))
	cfg, err = config.Load()
	if err != nil {
		t.Fatalf("Load = %v", err)
	}
	if cfg.AlertWebhookURL != "https://hooks.example/alerts" {
		t.Errorf("AlertWebhookURL = %q", cfg.AlertWebhookURL)
	}
}

func TestLoad_PostgresHealthIsOffUnlessAskedFor(t *testing.T) {
	setEnv(t, validConfigEnv(nil))
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load = %v", err)
	}
	if cfg.PostgresHealthEnabled {
		t.Error("PostgresHealthEnabled defaults to true, want false so a Supabase-hosted tier never reads pg_ls_waldir")
	}

	setEnv(t, validConfigEnv(map[string]string{"POSTGRES_HEALTH_ENABLED": "true"}))
	cfg, err = config.Load()
	if err != nil {
		t.Fatalf("Load = %v", err)
	}
	if !cfg.PostgresHealthEnabled {
		t.Error("POSTGRES_HEALTH_ENABLED=true did not turn the monitor on")
	}
}

const testResendKey = "re_TESTKEY_never_in_output"

func TestLoad_AlertEmailSettingsAreTrimmedAndTurnEmailOn(t *testing.T) {
	setEnv(t, validConfigEnv(map[string]string{
		"RESEND_API_KEY": "  " + testResendKey + " \n",
		"ALERT_EMAIL_TO": " ops@example.com\t",
	}))

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load = %v, want nil", err)
	}
	if cfg.ResendAPIKey != testResendKey || cfg.AlertEmailTo != "ops@example.com" {
		t.Errorf("ResendAPIKey trimmed = %t, AlertEmailTo = %q", cfg.ResendAPIKey == testResendKey, cfg.AlertEmailTo)
	}
	if !cfg.Capabilities().HasAlertEmail() {
		t.Error("HasAlertEmail = false with both RESEND_API_KEY and ALERT_EMAIL_TO set")
	}
}

func TestLoad_AlertEmailIsOffWhenNeitherSettingIsSet(t *testing.T) {
	setEnv(t, validConfigEnv(nil))

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load = %v, want nil", err)
	}
	if cfg.Capabilities().HasAlertEmail() {
		t.Error("HasAlertEmail = true with neither setting set")
	}
}

func TestLoad_AlertEmailSettingsRejectedWithoutLeakingTheKey(t *testing.T) {
	tests := []struct {
		name     string
		env      map[string]string
		wantName string
	}{
		{name: "key without recipient", env: map[string]string{"RESEND_API_KEY": testResendKey}, wantName: "ALERT_EMAIL_TO"},
		{name: "recipient without key", env: map[string]string{"ALERT_EMAIL_TO": "ops@example.com"}, wantName: "RESEND_API_KEY"},
		{name: "recipient is not an address", env: map[string]string{"RESEND_API_KEY": testResendKey, "ALERT_EMAIL_TO": "ops"}, wantName: "ALERT_EMAIL_TO"},
		{name: "recipient has no domain dot", env: map[string]string{"RESEND_API_KEY": testResendKey, "ALERT_EMAIL_TO": "ops@localhost"}, wantName: "ALERT_EMAIL_TO"},
		{name: "recipient lists two addresses", env: map[string]string{"RESEND_API_KEY": testResendKey, "ALERT_EMAIL_TO": "a@example.com,b@example.com"}, wantName: "ALERT_EMAIL_TO"},
		{name: "recipient carries a display name", env: map[string]string{"RESEND_API_KEY": testResendKey, "ALERT_EMAIL_TO": "Ops <ops@example.com>"}, wantName: "ALERT_EMAIL_TO"},
		{name: "recipient trails a comma and a name", env: map[string]string{"RESEND_API_KEY": testResendKey, "ALERT_EMAIL_TO": "ops@example.com,ops"}, wantName: "ALERT_EMAIL_TO"},
		{name: "recipient trails a semicolon and a name", env: map[string]string{"RESEND_API_KEY": testResendKey, "ALERT_EMAIL_TO": "ops@example.com;ops"}, wantName: "ALERT_EMAIL_TO"},
		{name: "recipient sits in angle brackets", env: map[string]string{"RESEND_API_KEY": testResendKey, "ALERT_EMAIL_TO": "<ops@example.com>"}, wantName: "ALERT_EMAIL_TO"},
		{name: "recipient has a space inside", env: map[string]string{"RESEND_API_KEY": testResendKey, "ALERT_EMAIL_TO": "o ps@example.com"}, wantName: "ALERT_EMAIL_TO"},
		{name: "email and webhook both set", env: map[string]string{"RESEND_API_KEY": testResendKey, "ALERT_EMAIL_TO": "ops@example.com", "ALERT_WEBHOOK_URL": "https://hooks.example.com/x"}, wantName: "ALERT_WEBHOOK_URL"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setEnv(t, validConfigEnv(tt.env))

			_, err := config.Load()
			if err == nil {
				t.Fatal("Load = nil, want an error")
			}
			if !strings.Contains(err.Error(), tt.wantName) {
				t.Errorf("error does not name %s: %v", tt.wantName, err)
			}
			if strings.Contains(err.Error(), "TESTKEY") {
				t.Error("error carries the Resend API key")
			}
		})
	}
}

func TestConfig_HasAlertEmailNeedsBothTheKeyAndTheRecipient(t *testing.T) {
	cases := []struct {
		cfg  config.Config
		want bool
	}{
		{cfg: config.Config{ResendAPIKey: testResendKey, AlertEmailTo: "ops@example.com"}, want: true},
		{cfg: config.Config{ResendAPIKey: testResendKey}, want: false},
		{cfg: config.Config{AlertEmailTo: "ops@example.com"}, want: false},
	}
	for i, tc := range cases {
		if got := tc.cfg.Capabilities().HasAlertEmail(); got != tc.want {
			t.Errorf("case %d: HasAlertEmail = %v, want %v", i, got, tc.want)
		}
	}
}

func TestConfig_LogValueReportsAlertEmailWithoutTheKey(t *testing.T) {
	cfg := config.Config{ResendAPIKey: testResendKey, AlertEmailTo: "ops@example.com"}

	s := cfg.LogValue().String()

	if !strings.Contains(s, "has_alert_email=true") {
		t.Errorf("LogValue does not report has_alert_email=true: %s", s)
	}
	if strings.Contains(s, "TESTKEY") {
		t.Error("LogValue carries the Resend API key")
	}
}

func TestLoad_MusicBrainzUserAgentRequiredInProduction(t *testing.T) {
	setEnv(t, validConfigEnv(map[string]string{"ENV": "production"}))

	_, err := config.Load()
	if err == nil || !strings.Contains(err.Error(), "MUSICBRAINZ_USER_AGENT") {
		t.Fatalf("expected error naming MUSICBRAINZ_USER_AGENT, got %v", err)
	}
}

func TestLoad_MusicBrainzUserAgentOptionalInDevelopment(t *testing.T) {
	setEnv(t, validConfigEnv(map[string]string{"ENV": "development"}))

	if _, err := config.Load(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestLoad_AcquisitionConfidenceFloor(t *testing.T) {
	tests := []struct {
		name    string
		floor   string
		want    float64
		wantErr bool
	}{
		{name: "default", floor: "", want: 0.5},
		{name: "zero", floor: "0", want: 0},
		{name: "one", floor: "1", want: 1},
		{name: "negative", floor: "-0.1", wantErr: true},
		{name: "above one", floor: "1.5", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			overrides := map[string]string{}
			if tt.floor != "" {
				overrides["ACQUISITION_CONFIDENCE_FLOOR"] = tt.floor
			}
			setEnv(t, validConfigEnv(overrides))
			t.Cleanup(func() { os.Unsetenv("ACQUISITION_CONFIDENCE_FLOOR") })

			cfg, err := config.Load()
			if tt.wantErr {
				if err == nil || !searchString(err.Error(), "ACQUISITION_CONFIDENCE_FLOOR") {
					t.Fatalf("expected error naming ACQUISITION_CONFIDENCE_FLOOR, got: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if cfg.AcquisitionConfidenceFloor != tt.want {
				t.Errorf("AcquisitionConfidenceFloor = %v, want %v", cfg.AcquisitionConfidenceFloor, tt.want)
			}
		})
	}
}

func TestLoad_ProductionDatabaseURLRequiresTLS(t *testing.T) {
	tests := []struct {
		name    string
		env     string
		url     string
		wantErr bool
	}{
		{"disable", "production", "postgres://u:sekret@db.example.com/x?sslmode=disable", true},
		{"prefer", "production", "postgres://u:sekret@db.example.com/x?sslmode=prefer", true},
		{"allow", "production", "postgres://u:sekret@db.example.com/x?sslmode=allow", true},
		{"no sslmode", "production", "postgres://u:sekret@db.example.com/x", true},
		{"require", "production", "postgres://u:sekret@db.example.com/x?sslmode=require", false},
		{"verify-full", "production", "postgres://u:sekret@db.example.com/x?sslmode=verify-full", false},
		{"loopback exempt", "production", "postgres://u:sekret@localhost/x?sslmode=disable", false},
		{"development unchanged", "development", "postgres://u:sekret@db.example.com/x?sslmode=disable", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setEnv(t, validConfigEnv(map[string]string{"ENV": tt.env, "DATABASE_URL": tt.url, "MUSICBRAINZ_USER_AGENT": "altune/1 (a@example.com)"}))

			_, err := config.Load()
			if !tt.wantErr {
				if err != nil {
					t.Fatalf("expected load to succeed, got: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("expected %q to be rejected", tt.url)
			}
			if !strings.Contains(err.Error(), "DATABASE_URL") {
				t.Errorf("error should name DATABASE_URL, got: %v", err)
			}
			if strings.Contains(err.Error(), "sekret") || strings.Contains(err.Error(), "db.example.com") {
				t.Errorf("error leaks the URL: %v", err)
			}
		})
	}
}

func TestLoad_ProductionOCIEndpointRejectsPlaintext(t *testing.T) {
	tests := []struct {
		name     string
		endpoint string
		wantErr  bool
	}{
		{"http remote", "http://minio.example.com", true},
		{"http upper-case", "HTTP://minio.example.com", true},
		{"http loopback", "http://localhost:9000", false},
		{"bare host", "minio.example.com", false},
		{"https", "https://minio.example.com", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setEnv(t, validConfigEnv(map[string]string{"ENV": "production", "OCI_S3_ENDPOINT": tt.endpoint, "MUSICBRAINZ_USER_AGENT": "altune/1 (a@example.com)"}))

			_, err := config.Load()
			if !tt.wantErr {
				if err != nil {
					t.Fatalf("expected load to succeed, got: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), "OCI_S3_ENDPOINT") {
				t.Fatalf("expected error naming OCI_S3_ENDPOINT, got: %v", err)
			}
		})
	}
}

func TestLoad_SilentDefaultSettingsRejected(t *testing.T) {
	cases := []struct {
		name    string
		env     map[string]string
		wantVar string
	}{
		{"db pool zero", map[string]string{"DB_POOL_MAX_CONNS": "0"}, "DB_POOL_MAX_CONNS"},
		{"db pool negative", map[string]string{"DB_POOL_MAX_CONNS": "-3"}, "DB_POOL_MAX_CONNS"},
		{"sse zero", map[string]string{"SSE_MAX_CONNS": "0"}, "SSE_MAX_CONNS"},
		{"sse negative", map[string]string{"SSE_MAX_CONNS": "-1"}, "SSE_MAX_CONNS"},
		{"redis pool zero", map[string]string{"REDIS_POOL_SIZE": "0"}, "REDIS_POOL_SIZE"},
		{"redis pool negative", map[string]string{"REDIS_POOL_SIZE": "-1"}, "REDIS_POOL_SIZE"},
		{"log level typo", map[string]string{"LOG_LEVEL": "DEBGU"}, "LOG_LEVEL"},
		{"replay without dir", map[string]string{"PROVIDER_REPLAY_ENABLED": "true", "PROVIDER_REPLAY_DIR": ""}, "PROVIDER_REPLAY_DIR"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := feedbackBaseEnv()
			for k, v := range tc.env {
				env[k] = v
			}
			setEnv(t, env)
			t.Setenv("PROVIDER_REPLAY_DIR", tc.env["PROVIDER_REPLAY_DIR"])

			_, err := config.Load()
			if err == nil || !strings.Contains(err.Error(), tc.wantVar) {
				t.Fatalf("Load() error = %v, want it to name %s", err, tc.wantVar)
			}
		})
	}
}

func TestLoad_SilentDefaultSettingsAccepted(t *testing.T) {
	for _, level := range []string{"debug", "INFO", "Warn", "WARNING", "error"} {
		t.Run(level, func(t *testing.T) {
			env := feedbackBaseEnv()
			env["LOG_LEVEL"] = level
			setEnv(t, env)
			if _, err := config.Load(); err != nil {
				t.Fatalf("Load() with LOG_LEVEL=%s: %v", level, err)
			}
		})
	}
	t.Run("replay with dir", func(t *testing.T) {
		env := feedbackBaseEnv()
		env["PROVIDER_REPLAY_ENABLED"] = "true"
		env["PROVIDER_REPLAY_DIR"] = "/tmp/replay"
		setEnv(t, env)
		if _, err := config.Load(); err != nil {
			t.Fatalf("Load(): %v", err)
		}
	})
}

func TestLoad_TestAuthClosedWhenEnvNotSetExplicitly(t *testing.T) {
	cases := []struct {
		name string
		env  map[string]string
		want bool
	}{
		{"ENV absent", map[string]string{"TEST_AUTH_ENABLED": "true"}, false},
		{"ENV explicit development", map[string]string{"TEST_AUTH_ENABLED": "true", "ENV": "development"}, true},
		{"ENV explicit test", map[string]string{"TEST_AUTH_ENABLED": "true", "ENV": "test"}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			setEnv(t, validConfigEnv(tc.env))
			cfg, err := config.Load()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got := cfg.Capabilities().TestAuthEnabled(); got != tc.want {
				t.Errorf("TestAuthEnabled() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestLoad_AlertingSettingsRejected(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		value string
	}{
		{name: "webhook without scheme", key: "ALERT_WEBHOOK_URL", value: "hooks.example.com/x"},
		{name: "webhook with typo scheme", key: "ALERT_WEBHOOK_URL", value: "htp://x"},
		{name: "webhook plain http remote", key: "ALERT_WEBHOOK_URL", value: "http://hooks.example.com/x"},
		{name: "negative threshold", key: "ALERT_ZERO_RESULT_THRESHOLD", value: "-1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setEnv(t, validConfigEnv(map[string]string{tt.key: tt.value}))

			_, err := config.Load()
			if err == nil {
				t.Fatalf("expected error for %s=%q", tt.key, tt.value)
			}
			if !searchString(err.Error(), tt.key) {
				t.Errorf("expected error to name %s, got: %v", tt.key, err)
			}
		})
	}
}

func TestLoad_AlertingSettingsAccepted(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
	}{
		{name: "empty webhook and zero threshold", env: map[string]string{"ALERT_WEBHOOK_URL": "", "ALERT_ZERO_RESULT_THRESHOLD": "0"}},
		{name: "https webhook and positive threshold", env: map[string]string{"ALERT_WEBHOOK_URL": "https://hooks.example.com/x", "ALERT_ZERO_RESULT_THRESHOLD": "5"}},
		{name: "loopback http webhook", env: map[string]string{"ALERT_WEBHOOK_URL": "http://localhost:9000/x"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setEnv(t, validConfigEnv(tt.env))

			if _, err := config.Load(); err != nil {
				t.Fatalf("expected load to succeed, got: %v", err)
			}
		})
	}
}

func TestValidate_NoAudioSources(t *testing.T) {
	allOff := map[string]string{"YTMUSIC_ENABLED": "false", "YTDLP_ENABLED": "false"}
	cases := []struct {
		name    string
		env     map[string]string
		wantErr bool
	}{
		{name: "all off", env: allOff, wantErr: true},
		{name: "fixture", env: map[string]string{"YTMUSIC_ENABLED": "false", "YTDLP_ENABLED": "false", "ACQUISITION_FIXTURE_ENABLED": "true"}},
		{name: "paused", env: map[string]string{"YTMUSIC_ENABLED": "false", "YTDLP_ENABLED": "false", "ACQUISITION_PAUSED": "true"}},
		{name: "ytmusic only", env: map[string]string{"YTMUSIC_ENABLED": "true", "YTDLP_ENABLED": "false"}},
		{name: "ytdlp only", env: map[string]string{"YTMUSIC_ENABLED": "false", "YTDLP_ENABLED": "true"}},
		{name: "leftover streamrip env is no source", env: map[string]string{"YTMUSIC_ENABLED": "false", "YTDLP_ENABLED": "false", "STREAMRIP_SERVICES": "qobuz"}, wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			setEnv(t, validConfigEnv(tc.env))
			_, err := config.Load()
			if !tc.wantErr {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatal("expected an error when no audio source is enabled")
			}
			for _, name := range []string{"YTMUSIC_ENABLED", "YTDLP_ENABLED"} {
				if !strings.Contains(err.Error(), name) {
					t.Errorf("error %q does not name %s", err, name)
				}
			}
		})
	}
}

func TestAcquisitionFixtureEnabled_ProviderReplayImpliesFixture(t *testing.T) {
	tests := []struct {
		name string
		cfg  config.Config
		want bool
	}{
		{"replay in test", config.Config{Env: "test", ProviderReplayOptIn: true, ProviderReplayDir: "/tmp/replay"}, true},
		{"replay without dir", config.Config{Env: "test", ProviderReplayOptIn: true}, false},
		{"replay in production", config.Config{Env: "production", ProviderReplayOptIn: true, ProviderReplayDir: "/tmp/replay"}, false},
		{"neither", config.Config{Env: "test"}, false},
		{"fixture opt-in alone", config.Config{Env: "test", AcquisitionFixtureOptIn: true}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.cfg.Capabilities().AcquisitionFixtureEnabled(); got != tt.want {
				t.Errorf("AcquisitionFixtureEnabled() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestLoad_YtDLPJSRuntime(t *testing.T) {
	for _, ok := range []string{"", "node", "deno"} {
		env := validConfigEnv(nil)
		env["YTDLP_JS_RUNTIME"] = ok
		setEnv(t, env)
		if _, err := config.Load(); err != nil {
			t.Errorf("YTDLP_JS_RUNTIME=%q: unexpected error %v", ok, err)
		}
	}
	env := validConfigEnv(nil)
	env["YTDLP_JS_RUNTIME"] = "node --evil"
	setEnv(t, env)
	_, err := config.Load()
	if err == nil || !searchString(err.Error(), "YTDLP_JS_RUNTIME") {
		t.Fatalf("want error naming YTDLP_JS_RUNTIME, got %v", err)
	}
}

func TestLoad_YtDLPRemoteComponents(t *testing.T) {
	env := validConfigEnv(nil)
	setEnv(t, env)
	cfg, err := config.Load()
	if err != nil || cfg.YtDLPRemoteComponents != "ejs:github" {
		t.Fatalf("unset: got %q, %v; want ejs:github", cfg.YtDLPRemoteComponents, err)
	}

	env["YTDLP_REMOTE_COMPONENTS"] = ""
	setEnv(t, env)
	cfg, err = config.Load()
	if err != nil || cfg.YtDLPRemoteComponents != "" {
		t.Fatalf("empty: got %q, %v; want empty (fetch off)", cfg.YtDLPRemoteComponents, err)
	}

	env["YTDLP_REMOTE_COMPONENTS"] = "ejs:github --exec"
	setEnv(t, env)
	if _, err = config.Load(); err == nil || !searchString(err.Error(), "YTDLP_REMOTE_COMPONENTS") {
		t.Fatalf("want error naming YTDLP_REMOTE_COMPONENTS, got %v", err)
	}
}

func TestLoad_YtDLPPOTokenURL(t *testing.T) {
	env := validConfigEnv(nil)
	setEnv(t, env)
	cfg, err := config.Load()
	if err != nil || cfg.YtDLPPOTokenURL != "" {
		t.Fatalf("unset: got %q, %v; want empty", cfg.YtDLPPOTokenURL, err)
	}

	env["YTDLP_POT_URL"] = "http://altune-pot:4416"
	setEnv(t, env)
	cfg, err = config.Load()
	if err != nil || cfg.YtDLPPOTokenURL != "http://altune-pot:4416" {
		t.Fatalf("set: got %q, %v; want http://altune-pot:4416", cfg.YtDLPPOTokenURL, err)
	}

	for _, bad := range []string{"altune-pot:4416", "ftp://altune-pot", "http://", "http://pot:4416 --exec"} {
		env["YTDLP_POT_URL"] = bad
		setEnv(t, env)
		if _, err = config.Load(); err == nil || !searchString(err.Error(), "YTDLP_POT_URL") {
			t.Fatalf("%q: want error naming YTDLP_POT_URL, got %v", bad, err)
		}
	}
}

func TestLoad_PlaybackQueueRateDefaults(t *testing.T) {
	setEnv(t, validConfigEnv(nil))

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.PlaybackQueueRateEvery != 2*time.Second || cfg.PlaybackQueueRateBurst != 20 {
		t.Errorf("defaults = %s/%d, want 2s/20", cfg.PlaybackQueueRateEvery, cfg.PlaybackQueueRateBurst)
	}
}

func TestLoad_PlaybackQueueRateOverride(t *testing.T) {
	setEnv(t, validConfigEnv(map[string]string{
		"PLAYBACK_QUEUE_RATE_EVERY": "500ms", "PLAYBACK_QUEUE_RATE_BURST": "5",
	}))

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.PlaybackQueueRateEvery != 500*time.Millisecond || cfg.PlaybackQueueRateBurst != 5 {
		t.Errorf("got %s/%d, want 500ms/5", cfg.PlaybackQueueRateEvery, cfg.PlaybackQueueRateBurst)
	}
}

func TestLoad_PlaybackQueueRateRejectsBadValues(t *testing.T) {
	for name, env := range map[string]map[string]string{
		"malformed every": {"PLAYBACK_QUEUE_RATE_EVERY": "fast"},
		"malformed burst": {"PLAYBACK_QUEUE_RATE_BURST": "many"},
		"zero every":      {"PLAYBACK_QUEUE_RATE_EVERY": "0s"},
		"zero burst":      {"PLAYBACK_QUEUE_RATE_BURST": "0"},
	} {
		t.Run(name, func(t *testing.T) {
			setEnv(t, validConfigEnv(env))
			if _, err := config.Load(); err == nil {
				t.Fatal("expected Load to fail")
			}
		})
	}
}

func TestLoad_MusicDirTimeout(t *testing.T) {
	setEnv(t, validConfigEnv(nil))
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.MusicDirTimeout != 30*time.Second {
		t.Errorf("default = %s, want 30s", cfg.MusicDirTimeout)
	}

	setEnv(t, validConfigEnv(map[string]string{"MUSIC_DIR_TIMEOUT": "5s"}))
	if cfg, err = config.Load(); err != nil {
		t.Fatalf("override: %v", err)
	}
	if cfg.MusicDirTimeout != 5*time.Second {
		t.Errorf("override = %s, want 5s", cfg.MusicDirTimeout)
	}

	for _, bad := range []string{"0s", "-1s", "slow"} {
		setEnv(t, validConfigEnv(map[string]string{"MUSIC_DIR_TIMEOUT": bad}))
		if _, err := config.Load(); err == nil {
			t.Errorf("MUSIC_DIR_TIMEOUT=%q loaded, want an error", bad)
		}
	}
}

func TestLoad_PlaybackErasureScanTimeout(t *testing.T) {
	setEnv(t, validConfigEnv(nil))
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.PlaybackErasureScanTimeout != 30*time.Second {
		t.Errorf("default = %s, want 30s", cfg.PlaybackErasureScanTimeout)
	}

	setEnv(t, validConfigEnv(map[string]string{"PLAYBACK_ERASURE_SCAN_TIMEOUT": "2m"}))
	if cfg, err = config.Load(); err != nil {
		t.Fatalf("override: %v", err)
	}
	if cfg.PlaybackErasureScanTimeout != 2*time.Minute {
		t.Errorf("override = %s, want 2m", cfg.PlaybackErasureScanTimeout)
	}

	for _, bad := range []string{"0s", "-1s", "slow"} {
		setEnv(t, validConfigEnv(map[string]string{"PLAYBACK_ERASURE_SCAN_TIMEOUT": bad}))
		if _, err := config.Load(); err == nil {
			t.Errorf("PLAYBACK_ERASURE_SCAN_TIMEOUT=%q loaded, want an error", bad)
		}
	}
}

func TestLoad_PlaybackNowPlayingLookupTimeout(t *testing.T) {
	setEnv(t, validConfigEnv(nil))
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.PlaybackNowPlayingLookupTimeout != 3*time.Second {
		t.Errorf("default = %s, want 3s", cfg.PlaybackNowPlayingLookupTimeout)
	}

	setEnv(t, validConfigEnv(map[string]string{"PLAYBACK_NOW_PLAYING_LOOKUP_TIMEOUT": "750ms"}))
	if cfg, err = config.Load(); err != nil {
		t.Fatalf("override: %v", err)
	}
	if cfg.PlaybackNowPlayingLookupTimeout != 750*time.Millisecond {
		t.Errorf("override = %s, want 750ms", cfg.PlaybackNowPlayingLookupTimeout)
	}

	for _, bad := range []string{"0s", "-1s", "slow"} {
		setEnv(t, validConfigEnv(map[string]string{"PLAYBACK_NOW_PLAYING_LOOKUP_TIMEOUT": bad}))
		if _, err := config.Load(); err == nil {
			t.Errorf("PLAYBACK_NOW_PLAYING_LOOKUP_TIMEOUT=%q loaded, want an error", bad)
		}
	}
}

func TestLoad_AcquisitionOutboundTimeouts(t *testing.T) {
	tests := []struct {
		env         string
		read        func(*config.Config) time.Duration
		wantDefault time.Duration
	}{
		{"ACQUISITION_FILE_HOST_PAGE_TIMEOUT", func(c *config.Config) time.Duration { return c.AcquisitionFileHostPageTimeout }, 10 * time.Second},
		{"ACQUISITION_DEEZER_PREVIEW_TIMEOUT", func(c *config.Config) time.Duration { return c.AcquisitionDeezerPreviewTimeout }, 20 * time.Second},
	}
	for _, tt := range tests {
		t.Run(tt.env, func(t *testing.T) {
			setEnv(t, validConfigEnv(nil))
			cfg, err := config.Load()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got := tt.read(cfg); got != tt.wantDefault {
				t.Errorf("default = %s, want %s", got, tt.wantDefault)
			}

			setEnv(t, validConfigEnv(map[string]string{tt.env: "45s"}))
			if cfg, err = config.Load(); err != nil {
				t.Fatalf("override: %v", err)
			}
			if got := tt.read(cfg); got != 45*time.Second {
				t.Errorf("override = %s, want 45s", got)
			}

			for _, bad := range []string{"0s", "-1s", "slow"} {
				setEnv(t, validConfigEnv(map[string]string{tt.env: bad}))
				_, err := config.Load()
				if err == nil {
					t.Errorf("%s=%q loaded, want an error", tt.env, bad)
				} else if bad != "slow" && !strings.Contains(err.Error(), tt.env) {
					t.Errorf("%s=%q error = %q, want it to name %s", tt.env, bad, err, tt.env)
				}
			}
		})
	}
}

func TestLoad_ProductionAliasEnvRequiresDatabaseTLS(t *testing.T) {
	for _, env := range []string{"prod", "prd", "live", "Production", " PRODUCTION "} {
		t.Run(env, func(t *testing.T) {
			setEnv(t, validConfigEnv(map[string]string{
				"ENV":                    env,
				"DATABASE_URL":           "postgres://u:sekret@db.example.com/x?sslmode=disable",
				"MUSICBRAINZ_USER_AGENT": "altune/1 (a@example.com)",
			}))

			_, err := config.Load()
			if err == nil || !strings.Contains(err.Error(), "DATABASE_URL") {
				t.Fatalf("ENV=%q with plaintext DATABASE_URL: want DATABASE_URL error, got %v", env, err)
			}
		})
	}
}

func TestLoad_ProductionAliasEnvRejectsPlaintextObjectStorage(t *testing.T) {
	setEnv(t, validConfigEnv(map[string]string{
		"ENV":                    "prod",
		"OCI_S3_ENDPOINT":        "http://objects.example.com",
		"MUSICBRAINZ_USER_AGENT": "altune/1 (a@example.com)",
	}))

	_, err := config.Load()
	if err == nil || !strings.Contains(err.Error(), "OCI_S3_ENDPOINT") {
		t.Fatalf("ENV=prod with http OCI_S3_ENDPOINT: want OCI_S3_ENDPOINT error, got %v", err)
	}
}

func TestLoad_ProductionAliasEnvRequiresMusicBrainzUserAgent(t *testing.T) {
	for _, env := range []string{"prod", "live", "Production"} {
		t.Run(env, func(t *testing.T) {
			setEnv(t, validConfigEnv(map[string]string{"ENV": env}))

			_, err := config.Load()
			if err == nil || !strings.Contains(err.Error(), "MUSICBRAINZ_USER_AGENT") {
				t.Fatalf("ENV=%q without MUSICBRAINZ_USER_AGENT: want error naming it, got %v", env, err)
			}
		})
	}
}

func TestLoad_KnownNonProductionEnvSkipsProductionChecks(t *testing.T) {
	for _, env := range []string{"development", " Test ", "STAGING"} {
		t.Run(env, func(t *testing.T) {
			setEnv(t, validConfigEnv(map[string]string{
				"ENV":          env,
				"DATABASE_URL": "postgres://u:sekret@db.example.com/x?sslmode=disable",
			}))

			if _, err := config.Load(); err != nil {
				t.Fatalf("ENV=%q: unexpected error %v", env, err)
			}
		})
	}
}

func TestLoad_DiscoverySearchProviders(t *testing.T) {
	cases := []struct {
		name    string
		env     string
		unset   bool
		want    []string
		wantErr bool
	}{
		{name: "unset searches the five providers whose cards carry a photo", unset: true, want: []string{"deezer", "applemusic", "spotify", "youtube", "soundcloud"}},
		{name: "set but empty still searches the five", env: "", want: []string{"deezer", "applemusic", "spotify", "youtube", "soundcloud"}},
		{name: "trims and lowercases", env: " Deezer, spotify ,YOUTUBE", want: []string{"deezer", "spotify", "youtube"}},
		{name: "a typo fails startup", env: "deezer,spotfy", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			setEnv(t, validConfigEnv(nil))
			if !tc.unset {
				t.Setenv("DISCOVERY_SEARCH_PROVIDERS", tc.env)
			}

			cfg, err := config.Load()
			if tc.wantErr {
				if err == nil || !strings.Contains(err.Error(), "spotfy") {
					t.Fatalf("err = %v, want an error naming the unknown provider", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !slices.Equal(cfg.DiscoverySearchProviders, tc.want) {
				t.Fatalf("DiscoverySearchProviders = %q, want %q", cfg.DiscoverySearchProviders, tc.want)
			}
		})
	}
}

func TestLoad_DiscoveryDurationsMustBePositive(t *testing.T) {
	for _, key := range []string{"DISCOVERY_PROVIDER_CACHE_TTL", "DISCOVERY_MUSICBRAINZ_CACHE_TTL"} {
		for _, value := range []string{"0s", "-1m"} {
			t.Run(key+"="+value, func(t *testing.T) {
				setEnv(t, validConfigEnv(nil))
				t.Setenv(key, value)

				if _, err := config.Load(); err == nil || !strings.Contains(err.Error(), key) {
					t.Fatalf("err = %v, want an error naming %s", err, key)
				}
			})
		}
	}
}

func TestLoad_DiscoverySearchDeadlineRejectsNegative(t *testing.T) {
	setEnv(t, validConfigEnv(nil))
	t.Setenv("DISCOVERY_SEARCH_DEADLINE", "-1s")

	if _, err := config.Load(); err == nil || !strings.Contains(err.Error(), "DISCOVERY_SEARCH_DEADLINE") {
		t.Fatalf("err = %v, want an error naming DISCOVERY_SEARCH_DEADLINE", err)
	}
}

func TestConfig_TheAudioDBAPIKeyFromEnv(t *testing.T) {
	setEnv(t, validConfigEnv(map[string]string{"THEAUDIODB_API_KEY": "audiodb-key"}))
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.TheAudioDBAPIKey != "audiodb-key" || !cfg.Capabilities().HasTheAudioDB() {
		t.Errorf("key = %q, HasTheAudioDB = %v; want the env value and true", cfg.TheAudioDBAPIKey, cfg.Capabilities().HasTheAudioDB())
	}
}

func TestConfig_HasTheAudioDB(t *testing.T) {
	if (&config.Config{}).Capabilities().HasTheAudioDB() {
		t.Error("HasTheAudioDB() = true with no key, want false")
	}
}

func TestLoad_TheUpgradeLaneIsOffByDefaultWithBoundedKnobs(t *testing.T) {
	setEnv(t, validConfigEnv(nil))

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.AcquisitionUpgradeEnabled || cfg.AcquisitionUpgradeDryRun {
		t.Errorf("enabled = %v, dry run = %v, want both off by default", cfg.AcquisitionUpgradeEnabled, cfg.AcquisitionUpgradeDryRun)
	}
	if cfg.AcquisitionUpgradePerHour != 30 || cfg.AcquisitionUpgradeConcurrency != 1 || cfg.AcquisitionUpgradeMaxTries != 3 {
		t.Errorf("per hour = %d, concurrency = %d, max tries = %d, want 30, 1, 3",
			cfg.AcquisitionUpgradePerHour, cfg.AcquisitionUpgradeConcurrency, cfg.AcquisitionUpgradeMaxTries)
	}
	if cfg.AcquisitionUpgradeRetryAfter != 24*time.Hour {
		t.Errorf("retry after = %s, want 24h", cfg.AcquisitionUpgradeRetryAfter)
	}
}

func TestLoad_TheInPlaceCheckHasItsOwnBoundedRate(t *testing.T) {
	setEnv(t, validConfigEnv(nil))
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.AcquisitionUpgradeVerifyPerHour != 60 {
		t.Errorf("verify per hour = %d, want 60 by default", cfg.AcquisitionUpgradeVerifyPerHour)
	}

	if cfg.AcquisitionUpgradePreviewAMaxBER != 0.10 {
		t.Errorf("preview A cut = %v, want 0.10 by default", cfg.AcquisitionUpgradePreviewAMaxBER)
	}
	for _, value := range []string{"0", "1"} {
		setEnv(t, validConfigEnv(map[string]string{"ACQUISITION_UPGRADE_PREVIEW_A_MAX_BER": value}))

		if _, err := config.Load(); err == nil || !searchString(err.Error(), "ACQUISITION_UPGRADE_PREVIEW_A_MAX_BER") {
			t.Errorf("Load with %s: error = %v, want it to name ACQUISITION_UPGRADE_PREVIEW_A_MAX_BER", value, err)
		}
	}

	for _, value := range []string{"0", "3601"} {
		setEnv(t, validConfigEnv(map[string]string{"ACQUISITION_UPGRADE_VERIFY_PER_HOUR": value}))

		if _, err := config.Load(); err == nil || !searchString(err.Error(), "ACQUISITION_UPGRADE_VERIFY_PER_HOUR") {
			t.Errorf("Load with %s: error = %v, want it to name ACQUISITION_UPGRADE_VERIFY_PER_HOUR", value, err)
		}
	}
}

func TestLoad_SupersededAudioGraceDefaultsToSevenDaysAndRejectsNegative(t *testing.T) {
	setEnv(t, validConfigEnv(nil))
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.AcquisitionSupersededAudioGrace != 168*time.Hour {
		t.Errorf("grace = %s, want 168h", cfg.AcquisitionSupersededAudioGrace)
	}

	setEnv(t, validConfigEnv(map[string]string{"ACQUISITION_SUPERSEDED_AUDIO_GRACE": "-1h"}))
	if _, err := config.Load(); err == nil || !searchString(err.Error(), "ACQUISITION_SUPERSEDED_AUDIO_GRACE") {
		t.Fatalf("Load error = %v, want it to name ACQUISITION_SUPERSEDED_AUDIO_GRACE", err)
	}
}

func TestLoad_RejectsAnOutOfRangeUpgradeKnob(t *testing.T) {
	cases := map[string]string{
		"ACQUISITION_UPGRADE_PER_HOUR":    "0",
		"ACQUISITION_UPGRADE_CONCURRENCY": "0",
		"ACQUISITION_UPGRADE_MAX_TRIES":   "0",
		"ACQUISITION_UPGRADE_RETRY_AFTER": "10s",
	}
	for name, value := range cases {
		t.Run(name, func(t *testing.T) {
			setEnv(t, validConfigEnv(map[string]string{name: value}))

			_, err := config.Load()
			if err == nil || !searchString(err.Error(), name) {
				t.Fatalf("Load error = %v, want it to name %s", err, name)
			}
		})
	}
	t.Run("per hour above one a second", func(t *testing.T) {
		setEnv(t, validConfigEnv(map[string]string{"ACQUISITION_UPGRADE_PER_HOUR": "3601"}))

		if _, err := config.Load(); err == nil || !searchString(err.Error(), "ACQUISITION_UPGRADE_PER_HOUR") {
			t.Fatalf("Load error = %v, want it to name ACQUISITION_UPGRADE_PER_HOUR", err)
		}
	})
}

func TestConfig_HasTrackers(t *testing.T) {
	if (&config.Config{}).Capabilities().HasTrackers() {
		t.Error("HasTrackers() = true with no key")
	}
	if !(&config.Config{GoogleSheetsAPIKey: "k"}).Capabilities().HasTrackers() {
		t.Error("HasTrackers() = false with a key")
	}
}

func TestValidate_TrackerHubNeededOnlyWithAKey(t *testing.T) {
	cases := []struct {
		name    string
		env     map[string]string
		wantErr bool
	}{
		{name: "no key", env: map[string]string{"TRACKER_HUB_SHEET_ID": " "}},
		{name: "key and default hub", env: map[string]string{"GOOGLE_SHEETS_API_KEY": "k"}},
		{name: "key and blank hub", env: map[string]string{"GOOGLE_SHEETS_API_KEY": "k", "TRACKER_HUB_SHEET_ID": " "}, wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			setEnv(t, validConfigEnv(tc.env))
			_, err := config.Load()
			if (err != nil) != tc.wantErr {
				t.Fatalf("Load err = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestValidate_UnreleasedSourceIsStoreOrCache(t *testing.T) {
	for source, wantErr := range map[string]bool{"store": false, "cache": false, "Cache": true, "redis": true} {
		t.Run(source, func(t *testing.T) {
			setEnv(t, validConfigEnv(map[string]string{"UNRELEASED_SOURCE": source}))
			_, err := config.Load()
			if (err != nil) != wantErr || (err != nil && !strings.Contains(err.Error(), source)) {
				t.Fatalf("Load err = %v, wantErr %v (an error must name %q)", err, wantErr, source)
			}
		})
	}
}

func TestLoad_UnreleasedSourceDefaultsToStore(t *testing.T) {
	setEnv(t, validConfigEnv(nil))
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.UnreleasedSource != "store" {
		t.Errorf("UnreleasedSource = %q, want store", cfg.UnreleasedSource)
	}
}
