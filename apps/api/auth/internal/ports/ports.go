package ports

import (
	"altune/api/auth/internal/core"
	"context"
	"time"
)

type Store interface {
	Do(ctx context.Context, fn func(Tx) error) error
}

type Tx interface {
	Users() UserRepo
	Identities() IdentityRepo
	Sessions() SessionRepo
	RefreshTokens() RefreshTokenRepo
	Flows() FlowRepo
	OneTimeTokens() OneTimeTokenRepo
}

type UserRepo interface {
	ByEmail(ctx context.Context, aud core.Audience, email core.Email) (core.User, error)
	ByID(ctx context.Context, id core.UserID) (core.User, error)
	ByEmailIdentity(ctx context.Context, aud core.Audience, email core.Email) (core.User, error)
	Create(ctx context.Context, user core.User) error
	Save(ctx context.Context, user core.User) error
	HasVerifiedFactor(ctx context.Context, id core.UserID) (bool, error)
}

type IdentityRepo interface {
	ByUser(ctx context.Context, id core.UserID) ([]core.Identity, error)
	ByProvider(ctx context.Context, provider core.Provider, providerID core.ProviderSubject) (core.Identity, error)
	Create(ctx context.Context, identity core.Identity) error
	Save(ctx context.Context, identity core.Identity) error
}

type SessionRepo interface {
	Create(ctx context.Context, session core.Session) error
	ByID(ctx context.Context, id core.SessionID) (core.Session, error)
	Touch(ctx context.Context, id core.SessionID, at time.Time, userAgent, ip string) error
	Delete(ctx context.Context, id core.SessionID) error
	DeleteForUser(ctx context.Context, user core.UserID) error
	DeleteOthers(ctx context.Context, user core.UserID, keep core.SessionID) error
	AddClaim(ctx context.Context, id core.SessionID, method core.Method, at time.Time) error
	Claims(ctx context.Context, id core.SessionID) ([]core.MethodClaim, error)
}

type RefreshTokenRepo interface {
	Create(ctx context.Context, token core.RefreshToken) error
	Lock(ctx context.Context, token core.Token) (core.RefreshToken, error)
	Active(ctx context.Context, session core.SessionID) (core.RefreshToken, error)
	Revoke(ctx context.Context, id core.TokenSeq, at time.Time) error
	RevokeSession(ctx context.Context, session core.SessionID) error
}

type FlowRepo interface {
	Create(ctx context.Context, flow core.FlowState) error
	ByID(ctx context.Context, id core.FlowID) (core.FlowState, error)
	ByAuthCode(ctx context.Context, code core.AuthCode) (core.FlowState, error)
	LatestForUser(ctx context.Context, user core.UserID, kind core.FlowKind) (core.FlowState, error)
	Save(ctx context.Context, flow core.FlowState) error
	Delete(ctx context.Context, id core.FlowID) error
}

type OneTimeTokenRepo interface {
	Replace(ctx context.Context, token core.OneTimeToken) error
	ByHash(ctx context.Context, kind core.OneTimeKind, hash core.TokenHash) (core.OneTimeToken, error)
	ClearForUser(ctx context.Context, user core.UserID) error
}

type Mail struct {
	To      core.Email
	Subject string
	Text    string
	HTML    string
}

type Mailer interface {
	Send(ctx context.Context, mail Mail) error
}

type ProviderProfile struct {
	Subject       core.ProviderSubject
	Email         core.Email
	EmailVerified bool
	Name          string
	Picture       string
}

type ProviderGrant struct {
	Profile      ProviderProfile
	AccessToken  string
	RefreshToken string
}

type IdentityProvider interface {
	Enabled() bool
	AuthorizeURL(state core.FlowID) string
	Exchange(ctx context.Context, code string) (ProviderGrant, error)
}

type Signer interface {
	Sign(claims core.AccessClaims) (string, error)
	Verify(token string, now time.Time) (core.AccessClaims, error)
	PublicKeys() ([]byte, error)
}

type Limiter interface {
	Allow(key string) (bool, time.Duration)
}
