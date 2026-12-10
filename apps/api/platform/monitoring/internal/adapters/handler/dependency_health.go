package handler

import (
	"altune/api/platform/monitoring/internal/domain"
	"context"
	"net/http"
	"time"
)

type (
	DepStatus        = domain.DepStatus
	DependencyDetail = domain.DependencyDetail
	DependencyHealth = domain.DependencyHealth
)

const (
	DepUp            = domain.DepUp
	DepNotConfigured = domain.DepNotConfigured
	DepDown          = domain.DepDown
)

const (
	defaultProbeTimeout = 5 * time.Second
	bytesPerMB          = 1024 * 1024
)

type HealthProbe func(ctx context.Context) DependencyHealth

func healthStatusCode(d DependencyHealth) int {
	if d.Healthy() {
		return http.StatusOK
	}
	return http.StatusServiceUnavailable
}
