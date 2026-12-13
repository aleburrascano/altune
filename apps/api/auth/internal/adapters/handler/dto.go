package handler

import (
	"altune/api/auth/internal/domain"
	"altune/api/auth/internal/service"
	"time"

	"github.com/swaggest/jsonschema-go"
)

type GrantTypeName string

const (
	GrantTypeNamePassword     GrantTypeName = "password"
	GrantTypeNameRefreshToken GrantTypeName = "refresh_token"
	GrantTypeNamePKCE         GrantTypeName = "pkce"
)

type LogoutScopeName string

const (
	LogoutScopeNameGlobal LogoutScopeName = "global"
	LogoutScopeNameLocal  LogoutScopeName = "local"
	LogoutScopeNameOthers LogoutScopeName = "others"
)

type CodeChallengeMethodName string

const CodeChallengeMethodNameS256 CodeChallengeMethodName = "S256"

type VerifyTypeName string

const (
	VerifyTypeNameSignup   VerifyTypeName = "signup"
	VerifyTypeNameRecovery VerifyTypeName = "recovery"
	VerifyTypeNameEmail    VerifyTypeName = "email"
)

type Kind string

const (
	KindInvalidCredentials   Kind = "invalid_credentials"
	KindEmailNotConfirmed    Kind = "email_not_confirmed"
	KindUserAlreadyExists    Kind = "user_already_exists"
	KindWeakPassword         Kind = "weak_password"
	KindValidation           Kind = "validation_failed"
	KindBadJSON              Kind = "bad_json"
	KindSignupDisabled       Kind = "signup_disabled"
	KindRefreshNotFound      Kind = "refresh_token_not_found"
	KindRefreshAlreadyUsed   Kind = "refresh_token_already_used"
	KindSessionExpired       Kind = "session_expired"
	KindSessionNotFound      Kind = "session_not_found"
	KindFlowNotFound         Kind = "flow_state_not_found"
	KindFlowExpired          Kind = "flow_state_expired"
	KindBadCodeVerifier      Kind = "bad_code_verifier"
	KindOTPExpired           Kind = "otp_expired"
	KindUserNotFound         Kind = "user_not_found"
	KindBanned               Kind = "user_banned"
	KindRateLimited          Kind = "over_request_rate_limit"
	KindEmailRateLimited     Kind = "over_email_send_rate_limit"
	KindBadJWT               Kind = "bad_jwt"
	KindNoAuthorization      Kind = "no_authorization"
	KindSamePassword         Kind = "same_password"
	KindInsufficientAAL      Kind = "insufficient_aal"
	KindBadOAuthState        Kind = "bad_oauth_state"
	KindBadOAuthCallback     Kind = "bad_oauth_callback"
	KindProviderUnsupported  Kind = "oauth_provider_not_supported"
	KindEmailExists          Kind = "email_exists"
	KindUnexpected           Kind = "unexpected_failure"
	KindProviderEmailUnknown Kind = "provider_email_needs_verification"
)

type IdentityProviderName string

const (
	IdentityProviderNameEmail  IdentityProviderName = IdentityProviderName(domain.ProviderEmail)
	IdentityProviderNameGoogle IdentityProviderName = IdentityProviderName(domain.ProviderGoogle)
)

type TokenTypeName string

const TokenTypeNameBearer TokenTypeName = "bearer"

type tokenQuery struct {
	GrantType GrantTypeName `query:"grant_type" required:"true"`
}

type tokenRequest struct {
	Email        string `json:"email"`
	Password     string `json:"password"`
	RefreshToken string `json:"refresh_token"`
	AuthCode     string `json:"auth_code"`
	CodeVerifier string `json:"code_verifier"`
}

type redirectQuery struct {
	RedirectTo string `query:"redirect_to"`
}

type logoutQuery struct {
	Scope LogoutScopeName `query:"scope"`
}

type authorizeQuery struct {
	Provider            IdentityProviderName    `query:"provider" required:"true"`
	CodeChallenge       string                  `query:"code_challenge" required:"true"`
	CodeChallengeMethod CodeChallengeMethodName `query:"code_challenge_method" required:"true"`
	RedirectTo          string                  `query:"redirect_to"`
}

type callbackQuery struct {
	State            string `query:"state"`
	Code             string `query:"code"`
	Error            string `query:"error"`
	ErrorDescription string `query:"error_description"`
}

type verifyLinkQuery struct {
	Type       VerifyTypeName `query:"type" required:"true"`
	Token      string         `query:"token" required:"true"`
	RedirectTo string         `query:"redirect_to"`
}

type emptyBody struct{}

type signUpResponse struct{}

func (signUpResponse) JSONSchema() (jsonschema.Schema, error) {
	var s jsonschema.Schema
	for _, name := range []string{"TokenBody", "UserBody"} {
		ref := "#/components/schemas/" + name
		option := jsonschema.Schema{Ref: &ref}
		s.OneOf = append(s.OneOf, option.ToSchemaOrBool())
	}
	return s, nil
}

type jwkBody struct {
	Kty    string   `json:"kty"`
	Kid    string   `json:"kid"`
	Alg    string   `json:"alg"`
	Use    string   `json:"use"`
	KeyOps []string `json:"key_ops"`
}

type jwksBody struct {
	Keys []jwkBody `json:"keys"`
}

type signUpRequest struct {
	Email               string       `json:"email"`
	Password            string       `json:"password"`
	Data                metadataBody `json:"data"`
	CodeChallenge       string       `json:"code_challenge"`
	CodeChallengeMethod string       `json:"code_challenge_method"`
}

type recoverRequest struct {
	Email               string `json:"email"`
	CodeChallenge       string `json:"code_challenge"`
	CodeChallengeMethod string `json:"code_challenge_method"`
}

type updateUserRequest struct {
	Email    string       `json:"email"`
	Password *string      `json:"password"`
	Data     metadataBody `json:"data"`
}

type verifyRequest struct {
	Type       VerifyTypeName `json:"type"`
	Token      string         `json:"token"`
	TokenHash  string         `json:"token_hash"`
	Email      string         `json:"email"`
	RedirectTo string         `json:"redirect_to"`
}

type errorBody struct {
	Code         int           `json:"code"`
	ErrorCode    Kind          `json:"error_code"`
	Message      string        `json:"msg"`
	WeakPassword *weakPassword `json:"weak_password,omitempty"`
}

type weakPassword struct {
	Reasons []string `json:"reasons"`
}

type identityBody struct {
	IdentityID   *domain.IdentityID     `json:"identity_id,omitempty"`
	ID           domain.ProviderSubject `json:"id"`
	UserID       *domain.UserID         `json:"user_id,omitempty"`
	IdentityData *metadataBody          `json:"identity_data,omitempty"`
	Provider     IdentityProviderName   `json:"provider"`
	LastSignInAt *time.Time             `json:"last_sign_in_at"`
	CreatedAt    *time.Time             `json:"created_at,omitempty"`
	UpdatedAt    *time.Time             `json:"updated_at,omitempty"`
	Email        string                 `json:"email,omitempty"`
}

type userBody struct {
	ID                 domain.UserID  `json:"id"`
	Aud                string         `json:"aud"`
	Role               string         `json:"role" format:"text"`
	Email              string         `json:"email"`
	EmailConfirmedAt   *time.Time     `json:"email_confirmed_at"`
	Phone              string         `json:"phone"`
	ConfirmationSentAt *time.Time     `json:"confirmation_sent_at,omitempty"`
	ConfirmedAt        *time.Time     `json:"confirmed_at"`
	RecoverySentAt     *time.Time     `json:"recovery_sent_at,omitempty"`
	LastSignInAt       *time.Time     `json:"last_sign_in_at"`
	AppMetadata        metadataBody   `json:"app_metadata"`
	UserMetadata       metadataBody   `json:"user_metadata"`
	Identities         []identityBody `json:"identities"`
	CreatedAt          time.Time      `json:"created_at"`
	UpdatedAt          time.Time      `json:"updated_at"`
	IsAnonymous        bool           `json:"is_anonymous"`
}

type tokenBody struct {
	AccessToken          string        `json:"access_token"`
	TokenType            TokenTypeName `json:"token_type"`
	ExpiresIn            int           `json:"expires_in"`
	ExpiresAt            int64         `json:"expires_at"`
	RefreshToken         string        `json:"refresh_token,omitempty"`
	User                 userBody      `json:"user"`
	WeakPassword         *weakPassword `json:"weak_password,omitempty"`
	ProviderToken        string        `json:"provider_token,omitempty"`
	ProviderRefreshToken string        `json:"provider_refresh_token,omitempty"`
}

type metadataBody domain.Metadata

func (metadataBody) JSONSchema() (jsonschema.Schema, error) {
	var s jsonschema.Schema
	s.AddType(jsonschema.Object)
	open := true
	s.WithAdditionalProperties(jsonschema.SchemaOrBool{TypeBoolean: &open})
	return s, nil
}

func metadataOrEmpty(m domain.Metadata) metadataBody {
	if m == nil {
		return metadataBody{}
	}
	return metadataBody(m)
}

func toUserBody(u domain.User) userBody {
	identities := make([]identityBody, 0, len(u.Identities))
	for _, i := range u.Identities {
		identityData := metadataOrEmpty(i.Data)
		identities = append(identities, identityBody{
			IdentityID: &i.ID, ID: i.ProviderID, UserID: &i.UserID, IdentityData: &identityData,
			Provider: IdentityProviderName(i.Provider), LastSignInAt: i.LastSignInAt, CreatedAt: &i.CreatedAt, UpdatedAt: &i.UpdatedAt, Email: string(i.Email),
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
		AccessToken: g.AccessToken, TokenType: TokenTypeNameBearer, ExpiresIn: g.ExpiresIn, ExpiresAt: g.ExpiresAt.Unix(),
		RefreshToken: string(g.RefreshToken), User: toUserBody(g.User), ProviderToken: g.ProviderToken,
		ProviderRefreshToken: g.ProviderRefresh,
	}
	if len(g.WeakPassword) > 0 {
		body.WeakPassword = &weakPassword{Reasons: g.WeakPassword}
	}
	return body
}
