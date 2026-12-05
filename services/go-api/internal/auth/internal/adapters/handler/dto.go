package handler

import (
	"altune/go-api/internal/auth/internal/domain"
	"altune/go-api/internal/auth/internal/service"
	"time"
)

type passwordGrantRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type refreshGrantRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type codeGrantRequest struct {
	AuthCode     string `json:"auth_code"`
	CodeVerifier string `json:"code_verifier"`
}

type signUpRequest struct {
	Email               string          `json:"email"`
	Password            string          `json:"password"`
	Data                domain.Metadata `json:"data"`
	CodeChallenge       string          `json:"code_challenge"`
	CodeChallengeMethod string          `json:"code_challenge_method"`
}

type recoverRequest struct {
	Email               string `json:"email"`
	CodeChallenge       string `json:"code_challenge"`
	CodeChallengeMethod string `json:"code_challenge_method"`
}

type updateUserRequest struct {
	Email    string          `json:"email"`
	Password *string         `json:"password"`
	Data     domain.Metadata `json:"data"`
}

type verifyRequest struct {
	Type       string `json:"type"`
	Token      string `json:"token"`
	TokenHash  string `json:"token_hash"`
	Email      string `json:"email"`
	RedirectTo string `json:"redirect_to"`
}

type errorBody struct {
	Code         int           `json:"code"`
	ErrorCode    string        `json:"error_code"`
	Message      string        `json:"msg"`
	WeakPassword *weakPassword `json:"weak_password,omitempty"`
}

type weakPassword struct {
	Reasons []string `json:"reasons"`
}

type identityBody struct {
	IdentityID   domain.IdentityID      `json:"identity_id"`
	ID           domain.ProviderSubject `json:"id"`
	UserID       domain.UserID          `json:"user_id"`
	IdentityData domain.Metadata        `json:"identity_data"`
	Provider     string                 `json:"provider"`
	LastSignInAt *time.Time             `json:"last_sign_in_at"`
	CreatedAt    time.Time              `json:"created_at"`
	UpdatedAt    time.Time              `json:"updated_at"`
	Email        string                 `json:"email,omitempty"`
}

type userBody struct {
	ID                 domain.UserID   `json:"id"`
	Aud                string          `json:"aud"`
	Role               string          `json:"role"`
	Email              string          `json:"email"`
	EmailConfirmedAt   *time.Time      `json:"email_confirmed_at"`
	Phone              string          `json:"phone"`
	ConfirmationSentAt *time.Time      `json:"confirmation_sent_at,omitempty"`
	ConfirmedAt        *time.Time      `json:"confirmed_at"`
	RecoverySentAt     *time.Time      `json:"recovery_sent_at,omitempty"`
	LastSignInAt       *time.Time      `json:"last_sign_in_at"`
	AppMetadata        domain.Metadata `json:"app_metadata"`
	UserMetadata       domain.Metadata `json:"user_metadata"`
	Identities         []identityBody  `json:"identities"`
	CreatedAt          time.Time       `json:"created_at"`
	UpdatedAt          time.Time       `json:"updated_at"`
	IsAnonymous        bool            `json:"is_anonymous"`
}

type tokenBody struct {
	AccessToken          string        `json:"access_token"`
	TokenType            string        `json:"token_type"`
	ExpiresIn            int           `json:"expires_in"`
	ExpiresAt            int64         `json:"expires_at"`
	RefreshToken         string        `json:"refresh_token"`
	User                 userBody      `json:"user"`
	WeakPassword         *weakPassword `json:"weak_password,omitempty"`
	ProviderToken        string        `json:"provider_token,omitempty"`
	ProviderRefreshToken string        `json:"provider_refresh_token,omitempty"`
}

func metadataOrEmpty(m domain.Metadata) domain.Metadata {
	if m == nil {
		return domain.Metadata{}
	}
	return m
}

func toUserBody(u domain.User) userBody {
	identities := make([]identityBody, 0, len(u.Identities))
	for _, i := range u.Identities {
		identities = append(identities, identityBody{
			IdentityID: i.ID, ID: i.ProviderID, UserID: i.UserID, IdentityData: metadataOrEmpty(i.Data),
			Provider: string(i.Provider), LastSignInAt: i.LastSignInAt, CreatedAt: i.CreatedAt, UpdatedAt: i.UpdatedAt, Email: string(i.Email),
		})
	}
	return userBody{
		ID: u.ID, Aud: string(u.Aud), Role: string(u.Role), Email: string(u.Email), EmailConfirmedAt: u.EmailConfirmedAt,
		ConfirmationSentAt: u.ConfirmationSentAt, ConfirmedAt: u.EmailConfirmedAt, RecoverySentAt: u.RecoverySentAt,
		LastSignInAt: u.LastSignInAt, AppMetadata: metadataOrEmpty(u.AppMeta), UserMetadata: metadataOrEmpty(u.UserMeta),
		Identities: identities, CreatedAt: u.CreatedAt, UpdatedAt: u.UpdatedAt, IsAnonymous: u.IsAnonymous,
	}
}

func toTokenBody(g service.TokenGrant) tokenBody {
	body := tokenBody{
		AccessToken: g.AccessToken, TokenType: "bearer", ExpiresIn: g.ExpiresIn, ExpiresAt: g.ExpiresAt.Unix(),
		RefreshToken: string(g.RefreshToken), User: toUserBody(g.User), ProviderToken: g.ProviderToken,
		ProviderRefreshToken: g.ProviderRefresh,
	}
	if len(g.WeakPassword) > 0 {
		body.WeakPassword = &weakPassword{Reasons: g.WeakPassword}
	}
	return body
}
