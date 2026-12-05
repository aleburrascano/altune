package config_test

import (
	"altune/go-api/internal/shared/config"
	"fmt"
	"strings"
	"testing"
	"time"
)

func authEnv() map[string]string {
	return map[string]string{
		"AUTH_ENABLED":          "true",
		"AUTH_DATABASE_URL":     "postgres://auth@127.0.0.1:5432/altune?sslmode=disable",
		"AUTH_JWT_SECRET":       "a-long-enough-secret-for-the-test",
		"AUTH_JWT_ISSUER":       "https://altune.test/auth/v1",
		"AUTH_SITE_URL":         "https://altune.test",
		"AUTH_EXTERNAL_URL":     "https://altune.test",
		"AUTH_SMTP_HOST":        "smtp.altune.test",
		"AUTH_SMTP_ADMIN_EMAIL": "noreply@altune.test",
	}
}

func loadWithAuth(t *testing.T, mutate func(map[string]string)) (*config.Config, error) {
	t.Helper()
	setEnv(t, validConfigEnv(nil))
	env := authEnv()
	if mutate != nil {
		mutate(env)
	}
	for k, v := range env {
		t.Setenv(k, v)
	}
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("load: %w", err)
	}
	return cfg, nil
}

func TestLoad_AuthIsOffByDefaultAndNeedsNothing(t *testing.T) {
	setEnv(t, validConfigEnv(nil))

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Auth.Enabled {
		t.Error("auth is on without AUTH_ENABLED")
	}
}

func TestLoad_AuthReadsItsSettingsAndDefaults(t *testing.T) {
	cfg, err := loadWithAuth(t, func(env map[string]string) {
		env["AUTH_RATE_SIGN_IN"] = "7/30s"
		env["AUTH_REDIRECT_ALLOW_LIST"] = "altune://**,https://altune.test/auth/**"
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	a := cfg.Auth
	if a.JWTAud != "authenticated" || a.JWTExp != time.Hour || a.PasswordMinLength != 8 || a.SignupEnabled {
		t.Errorf("defaults = %+v", a)
	}
	if a.RateSignIn.Count != 7 || a.RateSignIn.Window != 30*time.Second || a.RateSignUp.Count != 5 || a.RateReset.Window != time.Hour || a.RateVerify.Count != 10 {
		t.Errorf("rates = %+v %+v %+v %+v", a.RateSignIn, a.RateSignUp, a.RateReset, a.RateVerify)
	}
	if len(a.RedirectAllowList) != 2 {
		t.Errorf("allow list = %v", a.RedirectAllowList)
	}
}

func TestLoad_AuthEnabledNamesEveryMissingSetting(t *testing.T) {
	_, err := loadWithAuth(t, func(env map[string]string) {
		delete(env, "AUTH_DATABASE_URL")
		delete(env, "AUTH_SMTP_HOST")
		delete(env, "AUTH_JWT_SECRET")
	})

	if err == nil {
		t.Fatal("expected an error")
	}
	for _, want := range []string{"AUTH_DATABASE_URL", "AUTH_SMTP_HOST", "AUTH_JWT_KEYS or AUTH_JWT_SECRET"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not name %s", err, want)
		}
	}
}

func TestLoad_AuthRefusesBadValues(t *testing.T) {
	cases := map[string]func(map[string]string){
		"a rate without a window":     func(e map[string]string) { e["AUTH_RATE_SIGN_IN"] = "10" },
		"a rate of zero":              func(e map[string]string) { e["AUTH_RATE_RESET"] = "0/1m" },
		"a plain http site in prod":   func(e map[string]string) { e["ENV"] = "production"; e["AUTH_SITE_URL"] = "http://altune.test" },
		"half a google configuration": func(e map[string]string) { e["AUTH_GOOGLE_CLIENT_ID"] = "id" },
		"a non-positive token expiry": func(e map[string]string) { e["AUTH_JWT_EXP"] = "0s" },
		"a relative external url":     func(e map[string]string) { e["AUTH_EXTERNAL_URL"] = "/auth" },
		"a zero password min length":  func(e map[string]string) { e["AUTH_PASSWORD_MIN_LENGTH"] = "0" },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := loadWithAuth(t, mutate); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}
