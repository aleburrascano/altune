package domain

type Kind struct{ name string }

func (k Kind) String() string { return k.name }

var (
	KindInvalidCredentials   = Kind{name: "invalid_credentials"}
	KindEmailNotConfirmed    = Kind{name: "email_not_confirmed"}
	KindUserAlreadyExists    = Kind{name: "user_already_exists"}
	KindWeakPassword         = Kind{name: "weak_password"}
	KindValidation           = Kind{name: "validation_failed"}
	KindBadJSON              = Kind{name: "bad_json"}
	KindSignupDisabled       = Kind{name: "signup_disabled"}
	KindRefreshNotFound      = Kind{name: "refresh_token_not_found"}
	KindRefreshAlreadyUsed   = Kind{name: "refresh_token_already_used"}
	KindSessionExpired       = Kind{name: "session_expired"}
	KindSessionNotFound      = Kind{name: "session_not_found"}
	KindFlowNotFound         = Kind{name: "flow_state_not_found"}
	KindFlowExpired          = Kind{name: "flow_state_expired"}
	KindBadCodeVerifier      = Kind{name: "bad_code_verifier"}
	KindOTPExpired           = Kind{name: "otp_expired"}
	KindUserNotFound         = Kind{name: "user_not_found"}
	KindBanned               = Kind{name: "user_banned"}
	KindRateLimited          = Kind{name: "over_request_rate_limit"}
	KindEmailRateLimited     = Kind{name: "over_email_send_rate_limit"}
	KindBadJWT               = Kind{name: "bad_jwt"}
	KindNoAuthorization      = Kind{name: "no_authorization"}
	KindSamePassword         = Kind{name: "same_password"}
	KindInsufficientAAL      = Kind{name: "insufficient_aal"}
	KindBadOAuthState        = Kind{name: "bad_oauth_state"}
	KindBadOAuthCallback     = Kind{name: "bad_oauth_callback"}
	KindProviderUnsupported  = Kind{name: "oauth_provider_not_supported"}
	KindEmailExists          = Kind{name: "email_exists"}
	KindUnexpected           = Kind{name: "unexpected_failure"}
	KindProviderEmailUnknown = Kind{name: "provider_email_needs_verification"}
)

func Kinds() []Kind {
	return []Kind{
		KindInvalidCredentials,
		KindEmailNotConfirmed,
		KindUserAlreadyExists,
		KindWeakPassword,
		KindValidation,
		KindBadJSON,
		KindSignupDisabled,
		KindRefreshNotFound,
		KindRefreshAlreadyUsed,
		KindSessionExpired,
		KindSessionNotFound,
		KindFlowNotFound,
		KindFlowExpired,
		KindBadCodeVerifier,
		KindOTPExpired,
		KindUserNotFound,
		KindBanned,
		KindRateLimited,
		KindEmailRateLimited,
		KindBadJWT,
		KindNoAuthorization,
		KindSamePassword,
		KindInsufficientAAL,
		KindBadOAuthState,
		KindBadOAuthCallback,
		KindProviderUnsupported,
		KindEmailExists,
		KindUnexpected,
		KindProviderEmailUnknown,
	}
}
