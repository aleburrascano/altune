package domain

import "errors"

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

type RejectionError struct {
	Kind    Kind
	Message string
	Reasons []string
}

func (f *RejectionError) Error() string { return string(f.Kind) + ": " + f.Message }

func Reject(kind Kind, message string) *RejectionError {
	return &RejectionError{Kind: kind, Message: message}
}

func KindOf(err error) (Kind, bool) {
	var f *RejectionError
	if errors.As(err, &f) {
		return f.Kind, true
	}
	return "", false
}

var (
	ErrNotFound = errors.New("auth: not found")
	ErrConflict = errors.New("auth: conflict")
)
