package domain

import (
	"encoding/json"
	"time"
)

type (
	UserID     string
	SessionID  string
	IdentityID string
	FlowID     string
	AuthCode   string
	Email      string
	Role       string
	Audience   string
	Provider   string
	Token      string
	TokenHash  string
	Method     string

	ProviderSubject string
)

const (
	ProviderEmail  Provider = "email"
	ProviderGoogle Provider = "google"
)

const (
	MethodPassword     Method = "password"
	MethodOTP          Method = "otp"
	MethodOAuth        Method = "oauth"
	MethodTokenRefresh Method = "token_refresh"
	MethodRecovery     Method = "recovery"
	MethodEmailSignup  Method = "email/signup"
)

type Metadata map[string]json.RawMessage

func (m Metadata) With(key string, value json.RawMessage) Metadata {
	merged := make(Metadata, len(m)+1)
	for k, v := range m {
		merged[k] = v
	}
	merged[key] = value
	return merged
}

func (m Metadata) Merge(updates Metadata) Metadata {
	merged := make(Metadata, len(m)+len(updates))
	for k, v := range m {
		merged[k] = v
	}
	for k, v := range updates {
		if string(v) == "null" {
			delete(merged, k)
			continue
		}
		merged[k] = v
	}
	return merged
}

type User struct {
	ID                 UserID
	Aud                Audience
	Role               Role
	Email              Email
	PasswordHash       string
	EmailConfirmedAt   *time.Time
	ConfirmationToken  TokenHash
	ConfirmationSentAt *time.Time
	RecoveryToken      TokenHash
	RecoverySentAt     *time.Time
	LastSignInAt       *time.Time
	BannedUntil        *time.Time
	AppMeta            Metadata
	UserMeta           Metadata
	IsAnonymous        bool
	IsSSO              bool
	CreatedAt          time.Time
	UpdatedAt          time.Time
	Identities         []Identity
}

func (u User) Confirmed() bool { return u.EmailConfirmedAt != nil }

func (u User) HasPassword() bool { return u.PasswordHash != "" }

func (u User) Banned(now time.Time) bool {
	return u.BannedUntil != nil && now.Before(*u.BannedUntil)
}

type Identity struct {
	ID           IdentityID
	UserID       UserID
	Provider     Provider
	ProviderID   ProviderSubject
	Data         Metadata
	Email        Email
	LastSignInAt *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type AssuranceLevel string

const (
	AAL1 AssuranceLevel = "aal1"
	AAL2 AssuranceLevel = "aal2"
)

type Session struct {
	ID          SessionID
	UserID      UserID
	AAL         AssuranceLevel
	NotAfter    *time.Time
	RefreshedAt *time.Time
	UserAgent   string
	IP          string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (s Session) LastRefreshedAt(refreshTokenUpdatedAt time.Time) time.Time {
	if s.RefreshedAt != nil && !s.RefreshedAt.IsZero() {
		return *s.RefreshedAt
	}
	if refreshTokenUpdatedAt.After(s.CreatedAt) {
		return refreshTokenUpdatedAt
	}
	return s.CreatedAt
}

type MethodClaim struct {
	Method    Method
	UpdatedAt time.Time
}

type AccessClaims struct {
	Subject   UserID
	Audience  Audience
	Issuer    string
	IssuedAt  time.Time
	ExpiresAt time.Time
	Email     Email
	Phone     string
	AppMeta   Metadata
	UserMeta  Metadata
	Role      Role
	AAL       AssuranceLevel
	Methods   []MethodClaim
	SessionID SessionID
	Anonymous bool
}

type TokenSeq int64

type RefreshToken struct {
	ID        TokenSeq
	Token     Token
	UserID    UserID
	SessionID SessionID
	Parent    Token
	Revoked   bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

type FlowKind string

const (
	FlowOAuth    FlowKind = "oauth"
	FlowRecovery FlowKind = "recovery"
	FlowSignup   FlowKind = "email/signup"
)

type FlowState struct {
	ID               FlowID
	UserID           UserID
	AuthCode         AuthCode
	CodeChallenge    string
	Provider         string
	Kind             FlowKind
	ProviderToken    string
	ProviderRefresh  string
	Referrer         string
	AuthCodeIssuedAt *time.Time
	CreatedAt        time.Time
}

func (f FlowState) Expired(now time.Time, lifetime time.Duration) bool {
	return now.After(f.CreatedAt.Add(lifetime))
}

type OneTimeKind string

const (
	OneTimeConfirmation OneTimeKind = "confirmation_token"
	OneTimeRecovery     OneTimeKind = "recovery_token"
)

type OneTimeToken struct {
	UserID    UserID
	Kind      OneTimeKind
	Hash      TokenHash
	RelatesTo Email
}
