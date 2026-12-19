package handler

import (
	"altune/api/platform/auth/internal/core"
	"altune/api/shared/apierror"
)

var rejectionCodes = map[core.TokenRejectReason]apierror.Code{
	core.ReasonMissing:          apierror.CodeAuthTokenMissing,
	core.ReasonMalformed:        apierror.CodeAuthTokenMalformed,
	core.ReasonSignatureInvalid: apierror.CodeAuthTokenSignatureInvalid,
	core.ReasonExpired:          apierror.CodeAuthTokenExpired,
	core.ReasonRevoked:          apierror.CodeAuthTokenRevoked,
	core.ReasonClaimMissingEXP:  apierror.CodeAuthTokenClaimMissingEXP,
	core.ReasonClaimInvalidISS:  apierror.CodeAuthTokenClaimInvalidISS,
	core.ReasonClaimInvalidAUD:  apierror.CodeAuthTokenClaimInvalidAUD,
	core.ReasonClaimInvalidSUB:  apierror.CodeAuthTokenClaimInvalidSUB,
	core.ReasonClaimInvalidIAT:  apierror.CodeAuthTokenClaimInvalidIAT,
}

func ErrorCodes() []apierror.Code {
	return []apierror.Code{
		apierror.CodeAuthTokenMissing,
		apierror.CodeAuthTokenMalformed,
		apierror.CodeAuthTokenInvalid,
		apierror.CodeAuthTokenSignatureInvalid,
		apierror.CodeAuthTokenExpired,
		apierror.CodeAuthTokenRevoked,
		apierror.CodeAuthTokenClaimMissingEXP,
		apierror.CodeAuthTokenClaimInvalidISS,
		apierror.CodeAuthTokenClaimInvalidAUD,
		apierror.CodeAuthTokenClaimInvalidSUB,
		apierror.CodeAuthTokenClaimInvalidIAT,
		apierror.CodeAuthThrottled,
		apierror.CodeAuthUnavailable,
	}
}

func rejectionCode(reason core.TokenRejectReason) apierror.Code {
	if code, ok := rejectionCodes[reason]; ok {
		return code
	}
	return apierror.CodeAuthTokenInvalid
}
