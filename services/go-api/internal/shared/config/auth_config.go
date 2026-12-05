package config

import (
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

type Rate struct {
	Count  int
	Window time.Duration
}

func (r *Rate) UnmarshalText(text []byte) error {
	count, window, found := strings.Cut(strings.TrimSpace(string(text)), "/")
	if !found {
		return fmt.Errorf("rate %q must be N/window, for example 10/1m", text)
	}
	n, err := strconv.Atoi(count)
	if err != nil || n < 1 {
		return fmt.Errorf("rate %q needs a positive count", text)
	}
	d, err := time.ParseDuration(window)
	if err != nil || d <= 0 {
		return fmt.Errorf("rate %q needs a positive window such as 1m", text)
	}
	r.Count, r.Window = n, d
	return nil
}

type authConfig struct {
	Enabled     bool   `env:"ENABLED" envDefault:"false"`
	DatabaseURL string `env:"DATABASE_URL"`

	JWTKeys   string        `env:"JWT_KEYS"`
	JWTSecret string        `env:"JWT_SECRET"`
	JWTIssuer string        `env:"JWT_ISSUER"`
	JWTAud    string        `env:"JWT_AUD" envDefault:"authenticated"`
	JWTExp    time.Duration `env:"JWT_EXP" envDefault:"1h"`

	DefaultRole       string   `env:"DEFAULT_ROLE" envDefault:"authenticated"`
	SiteURL           string   `env:"SITE_URL"`
	ExternalURL       string   `env:"EXTERNAL_URL"`
	RedirectAllowList []string `env:"REDIRECT_ALLOW_LIST" envSeparator:","`

	SignupEnabled     bool          `env:"SIGNUP_ENABLED" envDefault:"false"`
	MailerAutoconfirm bool          `env:"MAILER_AUTOCONFIRM" envDefault:"false"`
	OTPExp            time.Duration `env:"OTP_EXP" envDefault:"1h"`
	EmailMinInterval  time.Duration `env:"EMAIL_MIN_INTERVAL" envDefault:"1m"`
	FlowLifetime      time.Duration `env:"FLOW_LIFETIME" envDefault:"5m"`

	PasswordMinLength     int      `env:"PASSWORD_MIN_LENGTH" envDefault:"8"`
	PasswordRequiredChars []string `env:"PASSWORD_REQUIRED_CHARACTERS" envSeparator:":"`

	RefreshReuseInterval     time.Duration `env:"REFRESH_REUSE_INTERVAL" envDefault:"10s"`
	SessionInactivityTimeout time.Duration `env:"SESSION_INACTIVITY_TIMEOUT" envDefault:"0s"`
	SessionTimebox           time.Duration `env:"SESSION_TIMEBOX" envDefault:"0s"`

	GoogleClientID    string `env:"GOOGLE_CLIENT_ID"`
	GoogleSecret      string `env:"GOOGLE_SECRET"`
	GoogleRedirectURI string `env:"GOOGLE_REDIRECT_URI"`

	SMTPHost        string        `env:"SMTP_HOST"`
	SMTPPort        int           `env:"SMTP_PORT" envDefault:"465"`
	SMTPUser        string        `env:"SMTP_USER"`
	SMTPPass        string        `env:"SMTP_PASS"`
	SMTPAdminEmail  string        `env:"SMTP_ADMIN_EMAIL"`
	SMTPSenderName  string        `env:"SMTP_SENDER_NAME"`
	ExternalTimeout time.Duration `env:"EXTERNAL_TIMEOUT" envDefault:"10s"`

	RateSignIn Rate `env:"RATE_SIGN_IN" envDefault:"10/1m"`
	RateSignUp Rate `env:"RATE_SIGN_UP" envDefault:"5/1h"`
	RateReset  Rate `env:"RATE_RESET" envDefault:"5/1h"`
	RateVerify Rate `env:"RATE_VERIFY" envDefault:"10/1h"`
}

func validateAuth(c *Config) error {
	a := c.Auth
	if !a.Enabled {
		return nil
	}
	if err := a.requireSettings(); err != nil {
		return err
	}
	schemes := []string{"https"}
	if c.Environment().isKnownNonProductionEnv() {
		schemes = append(schemes, "http")
	}
	if err := a.validateURLs(schemes); err != nil {
		return err
	}
	if (a.GoogleClientID == "") != (a.GoogleSecret == "") || (a.GoogleClientID != "" && a.GoogleRedirectURI == "") {
		return errors.New("AUTH_GOOGLE_CLIENT_ID, AUTH_GOOGLE_SECRET and AUTH_GOOGLE_REDIRECT_URI are set together or not at all")
	}
	if a.JWTExp <= 0 || a.OTPExp <= 0 || a.FlowLifetime <= 0 || a.PasswordMinLength < 1 || a.RefreshReuseInterval < 0 {
		return errors.New("AUTH_JWT_EXP, AUTH_OTP_EXP and AUTH_FLOW_LIFETIME must be positive, AUTH_PASSWORD_MIN_LENGTH at least 1")
	}
	return nil
}

func (a authConfig) requireSettings() error {
	required := []struct {
		name   string
		absent bool
	}{
		{"AUTH_DATABASE_URL", a.DatabaseURL == ""},
		{"AUTH_JWT_ISSUER", a.JWTIssuer == ""},
		{"AUTH_JWT_KEYS or AUTH_JWT_SECRET", a.JWTKeys == "" && a.JWTSecret == ""},
		{"AUTH_SITE_URL", a.SiteURL == ""},
		{"AUTH_EXTERNAL_URL", a.ExternalURL == ""},
		{"AUTH_SMTP_HOST", a.SMTPHost == ""},
		{"AUTH_SMTP_ADMIN_EMAIL", a.SMTPAdminEmail == ""},
	}
	var missing []string
	for _, r := range required {
		if r.absent {
			missing = append(missing, r.name)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("AUTH_ENABLED needs %s", strings.Join(missing, ", "))
	}
	return nil
}

func (a authConfig) validateURLs(schemes []string) error {
	for name, raw := range map[string]string{"AUTH_SITE_URL": a.SiteURL, "AUTH_EXTERNAL_URL": a.ExternalURL, "AUTH_JWT_ISSUER": a.JWTIssuer} {
		u, err := url.Parse(raw)
		if err != nil || u.Host == "" || !slices.Contains(schemes, u.Scheme) {
			return fmt.Errorf("%s must be an absolute https URL (http is allowed only when ENV is development, test or staging)", name)
		}
	}
	return nil
}
