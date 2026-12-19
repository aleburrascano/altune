package handler

import (
	"altune/api/platform/monitoring/internal/core"
	"context"
	"net/http"
	"time"
)

type (
	DepStatus        = core.DepStatus
	DependencyDetail = core.DependencyDetail
	DependencyHealth = core.DependencyHealth
)

const (
	DepUp            = core.DepUp
	DepNotConfigured = core.DepNotConfigured
	DepDown          = core.DepDown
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
