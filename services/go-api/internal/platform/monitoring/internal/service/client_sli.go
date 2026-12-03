package service

import (
	"altune/go-api/internal/platform/monitoring/internal/domain"
	"altune/go-api/internal/platform/monitoring/internal/ports"
	"context"
	"errors"
	"fmt"
	"time"
)

var ErrClientSLISourcesRequired = errors.New("client SLI: a health reader and an auth failure counter are required")

type ClientSLI struct {
	health ports.ClientHealthReader
	auth   ports.AuthFailureCounter
}

var _ ports.ClientSLIReader = (*ClientSLI)(nil)

func NewClientSLI(health ports.ClientHealthReader, auth ports.AuthFailureCounter) (*ClientSLI, error) {
	if health == nil || auth == nil {
		return nil, ErrClientSLISourcesRequired
	}
	return &ClientSLI{health: health, auth: auth}, nil
}

func (s *ClientSLI) ClientSLI(ctx context.Context, since, until time.Time) (domain.ClientSLICounts, error) {
	keys := []string{domain.HealthKeyPlayAttempt, domain.HealthKeyPlayOK, domain.HealthKeySignInOK}
	totals, err := s.health.HealthTotals(ctx, domain.ClientEventPlaybackHealth, keys, since, until)
	if err != nil {
		return domain.ClientSLICounts{}, fmt.Errorf("client SLI health totals: %w", err)
	}
	failed, err := s.auth.AuthFailureTotal(ctx, since, until)
	if err != nil {
		return domain.ClientSLICounts{}, fmt.Errorf("client SLI auth failures: %w", err)
	}
	return domain.ClientSLICounts{
		PlayAttempt: totals[domain.HealthKeyPlayAttempt],
		PlayOK:      totals[domain.HealthKeyPlayOK],
		SignInOK:    totals[domain.HealthKeySignInOK],
		AuthFailed:  failed,
	}, nil
}
