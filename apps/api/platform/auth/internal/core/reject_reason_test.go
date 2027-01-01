package core_test

import (
	"altune/api/platform/auth/internal/core"
	"testing"
)

func TestCarriedToken_TellsWhichRejectedRequestsCarriedABearerToken(t *testing.T) {
	cases := map[string]struct {
		reason string
		want   bool
	}{
		"no reject reason carried none":            {reason: "", want: false},
		"a missing token carried none":             {reason: "missing", want: false},
		"a malformed header carried one":           {reason: "malformed", want: true},
		"a bad signature carried one":              {reason: "signature_invalid", want: true},
		"an expired token carried one":             {reason: "expired", want: true},
		"a token with no expiry carried one":       {reason: "claim_missing_exp", want: true},
		"a token from another issuer carried one":  {reason: "claim_invalid_iss", want: true},
		"a token for another audience carried one": {reason: "claim_invalid_aud", want: true},
		"a token with a bad subject carried one":   {reason: "claim_invalid_sub", want: true},
		"a token issued later carried one":         {reason: "claim_invalid_iat", want: true},
		"a revoked token carried one":              {reason: "revoked", want: true},
		"a reason auth does not give carried none": {reason: "no_token_sent", want: false},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if got := core.CarriedToken(c.reason); got != c.want {
				t.Errorf("CarriedToken(%q) = %v, want %v", c.reason, got, c.want)
			}
		})
	}
}
