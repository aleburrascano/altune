package core

type TokenRejectReason string

const (
	ReasonMissing          TokenRejectReason = "missing"
	ReasonMalformed        TokenRejectReason = "malformed"
	ReasonSignatureInvalid TokenRejectReason = "signature_invalid"
	ReasonExpired          TokenRejectReason = "expired"
	ReasonClaimMissingEXP  TokenRejectReason = "claim_missing_exp"
	ReasonClaimInvalidISS  TokenRejectReason = "claim_invalid_iss"
	ReasonClaimInvalidAUD  TokenRejectReason = "claim_invalid_aud"
	ReasonClaimInvalidSUB  TokenRejectReason = "claim_invalid_sub"
	ReasonClaimInvalidIAT  TokenRejectReason = "claim_invalid_iat"
	ReasonRevoked          TokenRejectReason = "revoked"
)

func CarriedToken(rejectReason string) bool {
	return rejectReason != "" && TokenRejectReason(rejectReason) != ReasonMissing
}
