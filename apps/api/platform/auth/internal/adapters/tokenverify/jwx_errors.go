package tokenverify

import (
	"altune/api/platform/auth/internal/core"
	"errors"
	"strings"

	"github.com/lestrrat-go/jwx/v2/jwt"
)

func classifyJWTError(err error) core.TokenRejectReason {
	switch {
	case errors.Is(err, jwt.ErrTokenExpired()):
		return core.ReasonExpired
	case errors.Is(err, jwt.ErrInvalidIssuer()):
		return core.ReasonClaimInvalidISS
	case errors.Is(err, jwt.ErrInvalidAudience()):
		return core.ReasonClaimInvalidAUD
	case hasUntypedSignatureFailure(err):
		return core.ReasonSignatureInvalid
	default:
		return core.ReasonMalformed
	}
}

func hasUntypedSignatureFailure(err error) bool {
	msg := err.Error()
	return strings.Contains(msg, "failed to find key") ||
		strings.Contains(msg, "could not verify message")
}
