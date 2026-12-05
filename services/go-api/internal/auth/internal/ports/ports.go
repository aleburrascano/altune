package ports

import (
	"altune/go-api/internal/auth/internal/domain"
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
	ByEmail(ctx context.Context, aud domain.Audience, email domain.Email) (domain.User, error)
	ByID(ctx context.Context, id domain.UserID) (domain.User, error)
	ByEmailIdentity(ctx context.Context, aud domain.Audience, email domain.Email) (domain.User, error)
	Create(ctx context.Context, user domain.User) error
	Save(ctx context.Context, user domain.User) error
	HasVerifiedFactor(ctx context.Context, id domain.UserID) (bool, error)
}

type IdentityRepo interface {
	ByUser(ctx context.Context, id domain.UserID) ([]domain.Identity, error)
	ByProvider(ctx context.Context, provider domain.Provider, providerID domain.ProviderSubject) (domain.Identity, error)
	Create(ctx context.Context, identity domain.Identity) error
	Save(ctx context.Context, identity domain.Identity) error
}

type SessionRepo interface {
	Create(ctx context.Context, session domain.Session) error
	ByID(ctx context.Context, id domain.SessionID) (domain.Session, error)
	Touch(ctx context.Context, id domain.SessionID, at time.Time, userAgent, ip string) error
	Delete(ctx context.Context, id domain.SessionID) error
	DeleteForUser(ctx context.Context, user domain.UserID) error
	DeleteOthers(ctx context.Context, user domain.UserID, keep domain.SessionID) error
	AddClaim(ctx context.Context, id domain.SessionID, method domain.Method, at time.Time) error
	Claims(ctx context.Context, id domain.SessionID) ([]domain.MethodClaim, error)
}

type RefreshTokenRepo interface {
	Create(ctx context.Context, token domain.RefreshToken) error
	Lock(ctx context.Context, token domain.Token) (domain.RefreshToken, error)
	Active(ctx context.Context, session domain.SessionID) (domain.RefreshToken, error)
	Revoke(ctx context.Context, id domain.TokenSeq, at time.Time) error
	RevokeSession(ctx context.Context, session domain.SessionID) error
}

type FlowRepo interface {
	Create(ctx context.Context, flow domain.FlowState) error
	ByID(ctx context.Context, id domain.FlowID) (domain.FlowState, error)
	ByAuthCode(ctx context.Context, code domain.AuthCode) (domain.FlowState, error)
	LatestForUser(ctx context.Context, user domain.UserID, kind domain.FlowKind) (domain.FlowState, error)
	Save(ctx context.Context, flow domain.FlowState) error
	Delete(ctx context.Context, id domain.FlowID) error
}

type OneTimeTokenRepo interface {
	Replace(ctx context.Context, token domain.OneTimeToken) error
	ByHash(ctx context.Context, kind domain.OneTimeKind, hash domain.TokenHash) (domain.OneTimeToken, error)
	ClearForUser(ctx context.Context, user domain.UserID) error
}

type Mail struct {
	To      domain.Email
	Subject string
	Text    string
	HTML    string
}

type Mailer interface {
	Send(ctx context.Context, mail Mail) error
}

type ProviderProfile struct {
	Subject       domain.ProviderSubject
	Email         domain.Email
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
	AuthorizeURL(state domain.FlowID) string
	Exchange(ctx context.Context, code string) (ProviderGrant, error)
}

type Signer interface {
	Sign(claims domain.AccessClaims) (string, error)
	Verify(token string, now time.Time) (domain.AccessClaims, error)
	PublicKeys() ([]byte, error)
}

type Limiter interface {
	Allow(key string) (bool, time.Duration)
}
