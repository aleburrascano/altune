package service

import (
	"altune/api/auth/internal/domain"
	"altune/api/auth/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"errors"
	"fmt"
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
	Account      *Account
	Credentials  *Credentials
	OAuth        *OAuth
	Recovery     *Recovery
	Redirects    *Redirects
	Sessions     *Sessions
	SignUps      *SignUps
	Verification *Verification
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
	redirects := &Redirects{Deps: d, allow: allow}
	passwords := &Passwords{Deps: d, dummyHash: dummy}
	sessions := &Sessions{Deps: d}
	links := &Links{Deps: d, redirects: redirects}
	account := &Account{Deps: d, passwords: passwords, sessions: sessions}
	recovery := &Recovery{Deps: d, links: links}
	return &Service{
		Deps:        d,
		Account:     account,
		Credentials: &Credentials{Deps: d, passwords: passwords, sessions: sessions},
		OAuth:       &OAuth{Deps: d, redirects: redirects, sessions: sessions, account: account},
		Recovery:    recovery,
		Redirects:   redirects,
		Sessions:    sessions,
		SignUps: &SignUps{
			Deps: d, passwords: passwords, sessions: sessions, links: links, recovery: recovery, account: account,
		},
		Verification: &Verification{Deps: d, redirects: redirects, sessions: sessions, account: account},
	}, nil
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
