package auth

import (
	"altune/go-api/internal/platform/auth/internal/adapters/handler"
	"altune/go-api/internal/platform/auth/internal/adapters/tokenverify"
	"altune/go-api/internal/platform/auth/internal/ports"
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/random"
	"context"
	"fmt"

	authtelemetry "altune/go-api/internal/platform/auth/internal/adapters/telemetry"
)

type (
	JWTVerifier   = tokenverify.JWTVerifier
	TokenVerifier = ports.TokenVerifier

	authMetrics  = ports.AuthMetrics
	jwksSchedule = tokenverify.JWKSSchedule
	tokenRevoker = ports.TokenRevoker
)

var (
	DefaultFailureLimits = handler.DefaultFailureLimits
	DefaultJWKSSchedule  = tokenverify.DefaultJWKSSchedule
	MustMiddleware       = handler.MustMiddleware
	NewAuthMetrics       = authtelemetry.NewAuthMetrics
	NoopTokenRevoker     = ports.NoopTokenRevoker
	ReadSnapshot         = authtelemetry.ReadSnapshot
)

type Deps struct {
	JWKSURL  string
	AuthURL  string
	Audience string
	Now      clock.Func
	Jitter   random.Unit
	Metrics  authMetrics
	Revoker  tokenRevoker
	Schedule jwksSchedule
}

func New(ctx context.Context, d Deps) (*JWTVerifier, error) {
	verifier, err := tokenverify.NewJWTVerifier(ctx, d.JWKSURL, d.AuthURL, d.Audience, d.Now, d.Jitter, d.Metrics, d.Revoker, d.Schedule)
	if err != nil {
		return nil, fmt.Errorf("auth: %w", err)
	}
	return verifier, nil
}
