package commands_test

import (
	"altune/api/cmd/api/commands"
	"altune/api/shared/config"
	"altune/api/shared/database"
	"altune/api/shared/dbtest"
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

const (
	stagingURL    = "postgres://auth@db.invalid:5432/altune_staging"
	productionURL = "postgres://auth@db.invalid:5432/altune"
)

func stagingConfig(env, authURL string) *config.Config {
	cfg := &config.Config{Env: env}
	cfg.Auth.Enabled = true
	cfg.Auth.DatabaseURL = authURL
	cfg.Auth.JWTSecret = "a-long-enough-secret-for-the-test"
	cfg.Auth.JWTIssuer = "https://altune.test/auth/v1"
	cfg.Auth.JWTAud = "authenticated"
	cfg.Auth.DefaultRole = "authenticated"
	cfg.Auth.JWTExp = time.Hour
	cfg.Auth.OTPExp = time.Hour
	cfg.Auth.FlowLifetime = 5 * time.Minute
	cfg.Auth.SiteURL = "https://altune.test"
	cfg.Auth.ExternalURL = "https://altune.test"
	cfg.Auth.PasswordMinLength = 8
	cfg.Auth.PasswordRequiredChars = []string{"abcdefghijklmnopqrstuvwxyz", "ABCDEFGHIJKLMNOPQRSTUVWXYZ", "0123456789"}
	cfg.Auth.SMTPHost = "smtp.altune.test"
	cfg.Auth.SMTPPort = 465
	cfg.Auth.SMTPAdminEmail = "noreply@altune.test"
	cfg.Auth.ExternalTimeout = 10 * time.Second
	cfg.Auth.RateSignIn = config.Rate{Count: 10, Window: time.Minute}
	cfg.Auth.RateSignUp = config.Rate{Count: 5, Window: time.Hour}
	cfg.Auth.RateReset = config.Rate{Count: 5, Window: time.Hour}
	return cfg
}

func request(t *testing.T, email string) commands.StagingUserRequest {
	t.Helper()
	return commands.StagingUserRequest{
		Email: email, OutPath: filepath.Join(t.TempDir(), "creds.env"),
		EmailVar: "PROOF_EMAIL", PasswordVar: "PROOF_PASSWORD",
	}
}

func TestRunCreateStagingUserRefusesAnythingButStaging(t *testing.T) {
	cases := map[string]*config.Config{
		"production env":        stagingConfig("production", stagingURL),
		"development env":       stagingConfig("development", stagingURL),
		"empty env":             stagingConfig("", stagingURL),
		"production database":   stagingConfig("staging", productionURL),
		"dbname override":       stagingConfig("staging", stagingURL+"?dbname=altune"),
		"unparsable database":   stagingConfig("staging", "not a url"),
		"production app pool":   withAppDatabase(stagingConfig("staging", stagingURL), productionURL),
		"similar database name": stagingConfig("staging", "postgres://auth@db.invalid:5432/altune_staging_copy"),
	}
	for name, cfg := range cases {
		t.Run(name, func(t *testing.T) {
			req := request(t, "proof@altune.invalid")
			var out bytes.Buffer
			err := commands.RunCreateStagingUser(cfg, req, &out)
			if err == nil || !strings.Contains(err.Error(), "refusing") {
				t.Fatalf("error = %v, want a refusal", err)
			}
			if _, statErr := os.Stat(req.OutPath); statErr == nil {
				t.Fatal("a refused run left a credentials file")
			}
			if out.Len() != 0 {
				t.Fatalf("a refused run printed %q", out.String())
			}
		})
	}
}

func withAppDatabase(cfg *config.Config, url string) *config.Config {
	cfg.DatabaseURL = url
	return cfg
}

func TestRunCreateStagingUserRejectsBadRequests(t *testing.T) {
	cfg := stagingConfig("staging", stagingURL)
	cases := map[string]func(*commands.StagingUserRequest){
		"no email":      func(r *commands.StagingUserRequest) { r.Email = "" },
		"no out":        func(r *commands.StagingUserRequest) { r.OutPath = "" },
		"bad var name":  func(r *commands.StagingUserRequest) { r.EmailVar = "bad name" },
		"same var name": func(r *commands.StagingUserRequest) { r.PasswordVar = r.EmailVar },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			req := request(t, "proof@altune.invalid")
			mutate(&req)
			if err := commands.RunCreateStagingUser(cfg, req, &bytes.Buffer{}); err == nil {
				t.Fatal("want an error")
			}
		})
	}
}

func TestRunCreateStagingUserNeverOverwritesAFile(t *testing.T) {
	cfg := stagingConfig("staging", stagingURL)
	req := request(t, "proof@altune.invalid")
	if err := os.WriteFile(req.OutPath, []byte("keep"), 0o600); err != nil {
		t.Fatalf("seed file: %v", err)
	}
	if err := commands.RunCreateStagingUser(cfg, req, &bytes.Buffer{}); err == nil {
		t.Fatal("want an error for an existing file")
	}
	if got, _ := os.ReadFile(req.OutPath); string(got) != "keep" {
		t.Fatalf("existing file now holds %q", got)
	}
}

func TestRunCreateStagingUserCreatesAConfirmedUserAndKeepsTheSecretInTheFile(t *testing.T) {
	const email = "create-staging-user-test@altune.invalid"
	pool, url := integrationPool(t, email)

	req := request(t, email)
	var out bytes.Buffer
	if err := commands.RunCreateStagingUser(stagingConfig("staging", url), req, &out); err != nil {
		t.Fatalf("create: %v", err)
	}

	password := readCredentials(t, req.OutPath, email)
	if strings.Contains(out.String(), password) {
		t.Fatal("the command printed the password")
	}
	var hash string
	var confirmed bool
	err := pool.QueryRow(t.Context(), `SELECT encrypted_password, email_confirmed_at IS NOT NULL FROM auth.users WHERE email = $1`, email).Scan(&hash, &confirmed)
	if err != nil {
		t.Fatalf("read user: %v", err)
	}
	if !confirmed || bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		t.Fatalf("user confirmed = %v, or the stored hash does not match the file's password", confirmed)
	}

	second := request(t, email)
	if err := commands.RunCreateStagingUser(stagingConfig("staging", url), second, &bytes.Buffer{}); err == nil {
		t.Fatal("creating the same email twice must fail")
	}
	if _, err := os.Stat(second.OutPath); err == nil {
		t.Fatal("a failed create left a credentials file")
	}
}

func integrationPool(t *testing.T, email string) (*pgxpool.Pool, string) {
	t.Helper()
	dbtest.RequireIntegration(t)
	url := dbtest.Getenv("AUTH_TEST_DATABASE_URL")
	if !strings.Contains(url, "/altune_staging") {
		t.Skip("set AUTH_TEST_DATABASE_URL to a copy of the auth schema in a database named altune_staging")
	}
	pool, err := database.NewPool(t.Context(), url, 2)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)
	clean := func() {
		for _, stmt := range []string{
			`DELETE FROM auth.identities WHERE user_id IN (SELECT id FROM auth.users WHERE email = $1)`,
			`DELETE FROM auth.users WHERE email = $1`,
		} {
			if _, err := pool.Exec(context.Background(), stmt, email); err != nil {
				t.Errorf("clean: %v", err)
			}
		}
	}
	clean()
	t.Cleanup(clean)
	return pool, url
}

func readCredentials(t *testing.T, path, email string) string {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("credentials file = %v, %v; want mode 600", info, err)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read credentials: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(body)), "\n")
	if len(lines) != 2 || lines[0] != "PROOF_EMAIL="+email || !strings.HasPrefix(lines[1], "PROOF_PASSWORD=") {
		t.Fatalf("credentials file has the wrong shape (%d lines)", len(lines))
	}
	return strings.TrimPrefix(lines[1], "PROOF_PASSWORD=")
}
