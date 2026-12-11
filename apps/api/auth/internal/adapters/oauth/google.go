package oauth

import (
	"altune/api/auth/internal/domain"
	"altune/api/auth/internal/ports"
	"altune/api/platform/outbound"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	AuthEndpoint     = "https://accounts.google.com/o/oauth2/v2/auth"
	TokenEndpoint    = "https://oauth2.googleapis.com/token"
	UserInfoEndpoint = "https://www.googleapis.com/userinfo/v2/me"
	responseCap      = 1 << 20
)

type Settings struct {
	ClientID     string
	ClientSecret string
	RedirectURI  string
	AuthURL      string
	TokenURL     string
	UserInfoURL  string
	Timeout      time.Duration
	Transport    http.RoundTripper
}

type Google struct {
	s      Settings
	client *http.Client
}

var errSettings = errors.New("auth: Google sign-in needs a client id, a client secret, a redirect URI, a timeout and a transport")

func NewGoogle(s Settings) (*Google, error) {
	if s.ClientID == "" || s.ClientSecret == "" || s.RedirectURI == "" || s.Transport == nil {
		return nil, errSettings
	}
	if s.AuthURL == "" {
		s.AuthURL = AuthEndpoint
	}
	if s.TokenURL == "" {
		s.TokenURL = TokenEndpoint
	}
	if s.UserInfoURL == "" {
		s.UserInfoURL = UserInfoEndpoint
	}
	client, err := outbound.NewCappedClient("google-oauth", outbound.Policy{Timeout: s.Timeout, Retry: outbound.RetryByTransport, Breaker: outbound.BreakerNone}, s.Transport, responseCap)
	if err != nil {
		return nil, fmt.Errorf("auth: google client: %w", err)
	}
	return &Google{s: s, client: client}, nil
}

func (g *Google) Enabled() bool { return true }

func (g *Google) AuthorizeURL(state domain.FlowID) string {
	q := url.Values{}
	q.Set("client_id", g.s.ClientID)
	q.Set("redirect_uri", g.s.RedirectURI)
	q.Set("response_type", "code")
	q.Set("scope", "email profile")
	q.Set("state", string(state))
	return g.s.AuthURL + "?" + q.Encode()
}

type tokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type profileResponse struct {
	ID            string `json:"id"`
	Email         string `json:"email"`
	VerifiedEmail bool   `json:"verified_email"`
	EmailVerified bool   `json:"email_verified"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
}

func (g *Google) Exchange(ctx context.Context, code string) (ports.ProviderGrant, error) {
	form := url.Values{}
	form.Set("code", code)
	form.Set("client_id", g.s.ClientID)
	form.Set("client_secret", g.s.ClientSecret)
	form.Set("redirect_uri", g.s.RedirectURI)
	form.Set("grant_type", "authorization_code")
	_, body, err := outbound.PostBytesCappedOK(ctx, g.client, g.s.TokenURL, strings.NewReader(form.Encode()), responseCap,
		outbound.WithHeader("Content-Type", "application/x-www-form-urlencoded"), outbound.WithHeader("Accept", "application/json"))
	if err != nil {
		return ports.ProviderGrant{}, fmt.Errorf("auth: google token exchange: %w", err)
	}
	var token tokenResponse
	if err := json.Unmarshal(body, &token); err != nil || token.AccessToken == "" {
		return ports.ProviderGrant{}, errors.New("auth: google token response has no access token")
	}
	var profile profileResponse
	if err := outbound.GetJSON(ctx, g.client, g.s.UserInfoURL, &profile, outbound.WithHeader("Authorization", "Bearer "+token.AccessToken)); err != nil {
		return ports.ProviderGrant{}, fmt.Errorf("auth: google profile: %w", err)
	}
	return ports.ProviderGrant{
		AccessToken: token.AccessToken, RefreshToken: token.RefreshToken,
		Profile: ports.ProviderProfile{
			Subject: domain.ProviderSubject(profile.ID), Email: domain.Email(profile.Email), EmailVerified: profile.VerifiedEmail || profile.EmailVerified,
			Name: profile.Name, Picture: profile.Picture,
		},
	}, nil
}

type Disabled struct{}

var errDisabled = errors.New("auth: Google sign-in is not configured")

func (Disabled) Enabled() bool { return false }

func (Disabled) AuthorizeURL(domain.FlowID) string { return "" }

func (Disabled) Exchange(context.Context, string) (ports.ProviderGrant, error) {
	return ports.ProviderGrant{}, errDisabled
}
