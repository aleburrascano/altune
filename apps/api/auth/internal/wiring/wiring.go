package wiring

import (
	"altune/api/auth/internal/adapters/handler"
	"altune/api/auth/internal/adapters/mailer"
	"altune/api/auth/internal/adapters/oauth"
	"altune/api/auth/internal/adapters/persistence"
	"altune/api/auth/internal/adapters/randomcodes"
	"altune/api/auth/internal/adapters/signing"
	"altune/api/auth/internal/ports"
	"altune/api/auth/internal/service"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"errors"
	"fmt"
	"net/http"
	"time"
)

type GoogleSettings struct {
	ClientID     string
	ClientSecret string
	RedirectURI  string
}

type MailSettings struct {
	Host       string
	Port       int
	User       string
	Pass       string
	From       string
	SenderName string
	Timeout    time.Duration
}

type Settings struct {
	Service         service.Settings
	JWTKeys         string
	JWTSecret       string
	Google          GoogleSettings
	Mail            MailSettings
	Limits          handler.Limits
	ExternalTimeout time.Duration
}

type Deps struct {
	Pool      persistence.Database
	Transport http.RoundTripper
	IDs       ids.Source
	Now       clock.Func
	Mailer    ports.Mailer
	Store     ports.Store
	Settings  Settings
}

var errDeps = errors.New("auth: the module needs a database pool or store, a transport, an id source and a clock")

func New(d Deps) (http.Handler, error) {
	svc, err := NewService(d)
	if err != nil {
		return nil, err
	}
	h, err := handler.New(svc, d.Settings.Limits, d.Now)
	if err != nil {
		return nil, fmt.Errorf("auth: handler: %w", err)
	}
	return h.Routes(), nil
}

func NewService(d Deps) (*service.Service, error) {
	if (d.Pool == nil && d.Store == nil) || d.Transport == nil || d.IDs == nil || d.Now == nil {
		return nil, errDeps
	}
	store, err := storeFor(d)
	if err != nil {
		return nil, err
	}
	signer, err := signing.New(signing.Settings{Keys: d.Settings.JWTKeys, Secret: d.Settings.JWTSecret, Issuer: d.Settings.Service.Issuer})
	if err != nil {
		return nil, fmt.Errorf("auth: signer: %w", err)
	}
	mail, err := mailerFor(d)
	if err != nil {
		return nil, err
	}
	provider, err := providerFor(d)
	if err != nil {
		return nil, err
	}
	svc, err := service.New(service.Deps{
		Store: store, Signer: signer, Mailer: mail, Provider: provider, Secrets: randomcodes.Generator{},
		IDs: d.IDs, Now: d.Now, Settings: d.Settings.Service,
	})
	if err != nil {
		return nil, fmt.Errorf("auth: service: %w", err)
	}
	return svc, nil
}

func storeFor(d Deps) (ports.Store, error) {
	if d.Store != nil {
		return d.Store, nil
	}
	store, err := persistence.NewStore(d.Pool)
	if err != nil {
		return nil, fmt.Errorf("auth: store: %w", err)
	}
	return store, nil
}

func mailerFor(d Deps) (ports.Mailer, error) {
	if d.Mailer != nil {
		return d.Mailer, nil
	}
	m := d.Settings.Mail
	smtp, err := mailer.New(mailer.Settings{
		Host: m.Host, Port: m.Port, User: m.User, Pass: m.Pass, From: m.From, SenderName: m.SenderName, Timeout: m.Timeout,
	}, d.Now)
	if err != nil {
		return nil, fmt.Errorf("auth: mailer: %w", err)
	}
	return smtp, nil
}

func providerFor(d Deps) (ports.IdentityProvider, error) {
	g := d.Settings.Google
	if g.ClientID == "" && g.ClientSecret == "" {
		return oauth.Disabled{}, nil
	}
	google, err := oauth.NewGoogle(oauth.Settings{
		ClientID: g.ClientID, ClientSecret: g.ClientSecret, RedirectURI: g.RedirectURI,
		Timeout: d.Settings.ExternalTimeout, Transport: d.Transport,
	})
	if err != nil {
		return nil, fmt.Errorf("auth: google: %w", err)
	}
	return google, nil
}
