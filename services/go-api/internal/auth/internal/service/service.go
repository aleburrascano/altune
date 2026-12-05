package service

import (
	"altune/go-api/internal/auth/internal/domain"
	"altune/go-api/internal/auth/internal/ports"
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/ids"
	"errors"
	"fmt"
	"regexp"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type Settings struct {
	Issuer            string
	Audience          domain.Audience
	AccessTTL         time.Duration
	DefaultRole       domain.Role
	SiteURL           string
	ExternalURL       string
	RedirectAllowList []string
	SignupEnabled     bool
	Autoconfirm       bool
	OTPTTL            time.Duration
	EmailMinInterval  time.Duration
	FlowLifetime      time.Duration
	RefreshReuse      time.Duration
	SessionInactivity time.Duration
	SessionTimebox    time.Duration
	PasswordMinLength int
	PasswordRequired  []string
}

type Secrets interface {
	RefreshToken() domain.Token
	OTP(digits int) string
}

type Deps struct {
	Store    ports.Store
	Signer   ports.Signer
	Mailer   ports.Mailer
	Provider ports.IdentityProvider
	Secrets  Secrets
	IDs      ids.Source
	Now      clock.Func
	Settings Settings
}

type Service struct {
	Deps
	dummyHash []byte
	allow     []*regexp.Regexp
}

func rejectValidation(message string) error {
	return domain.Reject(domain.KindValidation, message)
}

var errDepsIncomplete = errors.New("auth: the service needs a store, signer, mailer, provider, secrets, id source, clock, issuer, audience and positive lifetimes")

const otpDigits = 8

func New(d Deps) (*Service, error) {
	s := d.Settings
	if d.Store == nil || d.Signer == nil || d.Mailer == nil || d.Provider == nil || d.Secrets == nil || d.IDs == nil || d.Now == nil ||
		s.Issuer == "" || s.Audience == "" || s.DefaultRole == "" || s.SiteURL == "" || s.ExternalURL == "" ||
		s.AccessTTL <= 0 || s.OTPTTL <= 0 || s.FlowLifetime <= 0 || s.RefreshReuse < 0 || s.PasswordMinLength < 1 {
		return nil, errDepsIncomplete
	}
	dummy, err := bcrypt.GenerateFromPassword([]byte("not-a-real-password"), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("auth: prepare the unknown-user password check: %w", err)
	}
	allow, err := compileAllowList(s.RedirectAllowList)
	if err != nil {
		return nil, err
	}
	return &Service{Deps: d, dummyHash: dummy, allow: allow}, nil
}

type Client struct {
	UserAgent string
	IP        string
}

type TokenGrant struct {
	AccessToken     string
	ExpiresAt       time.Time
	ExpiresIn       int
	RefreshToken    domain.Token
	User            domain.User
	ProviderToken   string
	ProviderRefresh string
	WeakPassword    []string
}

func (s *Service) PublicKeys() ([]byte, error) {
	keys, err := s.Signer.PublicKeys()
	if err != nil {
		return nil, fmt.Errorf("auth: public keys: %w", err)
	}
	return keys, nil
}
