package auth

import (
	"altune/go-api/internal/platform/auth/internal/adapters/handler"
	"altune/go-api/internal/platform/auth/internal/adapters/supabase"
	authtelemetry "altune/go-api/internal/platform/auth/internal/adapters/telemetry"
	"altune/go-api/internal/platform/auth/internal/ports"
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/random"
	"context"
	"fmt"
)

type (
	SupabaseJWTVerifier = supabase.SupabaseJWTVerifier
	TokenVerifier       = ports.TokenVerifier

	authMetrics  = ports.AuthMetrics
	jwksSchedule = supabase.JWKSSchedule
	tokenRevoker = ports.TokenRevoker
)

var (
	DefaultFailureLimits = handler.DefaultFailureLimits
	DefaultJWKSSchedule  = supabase.DefaultJWKSSchedule
	MustMiddleware       = handler.MustMiddleware
	NewAuthMetrics       = authtelemetry.NewAuthMetrics
	NoopTokenRevoker     = ports.NoopTokenRevoker
	ReadSnapshot         = authtelemetry.ReadSnapshot
)

type Deps struct {
	JWKSURL    string
	ProjectURL string
	Audience   string
	Now        clock.Func
	Jitter     random.Unit
	Metrics    authMetrics
	Revoker    tokenRevoker
	Schedule   jwksSchedule
}

func New(ctx context.Context, d Deps) (*SupabaseJWTVerifier, error) {
	verifier, err := supabase.NewSupabaseJWTVerifier(ctx, d.JWKSURL, d.ProjectURL, d.Audience, d.Now, d.Jitter, d.Metrics, d.Revoker, d.Schedule)
	if err != nil {
		return nil, fmt.Errorf("auth: %w", err)
	}
	return verifier, nil
}
